/*
Copyright 2026.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package controller

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"

	apimeta "k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/util/yaml"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/log"

	templatesv1alpha1 "github.com/infinity-blackhole/komposition/api/v1alpha1"
	"github.com/infinity-blackhole/komposition/internal/engine"
)

// CompositionTemplateReconciler reconciles a CompositionTemplate object
type CompositionTemplateReconciler struct {
	client.Client
	Scheme     *runtime.Scheme
	RESTMapper apimeta.RESTMapper
	Engines    *engine.Registry
}

// +kubebuilder:rbac:groups=templates.komposition.io,resources=compositiontemplates,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=templates.komposition.io,resources=compositiontemplates/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=templates.komposition.io,resources=compositiontemplates/finalizers,verbs=update
// +kubebuilder:rbac:groups=*,resources=*,verbs=get;list;watch;create;update;patch;delete

func (r *CompositionTemplateReconciler) Reconcile(
	ctx context.Context,
	req ctrl.Request,
) (ctrl.Result, error) {
	logger := log.FromContext(ctx)

	compositionTemplate := &templatesv1alpha1.CompositionTemplate{}
	if err := r.Get(ctx, req.NamespacedName, compositionTemplate); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	if !compositionTemplate.DeletionTimestamp.IsZero() {
		return ctrl.Result{}, nil
	}

	if err := r.ensureTemplateCRD(ctx, compositionTemplate); err != nil {
		logger.Error(err, "failed to ensure template-facing CRD")
		return ctrl.Result{}, r.updateStatus(ctx, compositionTemplate, nil, err)
	}

	resources, err := r.renderResources(compositionTemplate)
	if err != nil {
		logger.Error(err, "failed to render composition template")
		return ctrl.Result{}, r.updateStatus(ctx, compositionTemplate, nil, err)
	}

	applied := make([]templatesv1alpha1.AppliedResource, 0, len(resources))
	for _, resource := range resources {
		appliedResource, err := r.applyResource(ctx, compositionTemplate, resource)
		if err != nil {
			logger.Error(err, "failed to apply rendered resource",
				"apiVersion", resource.object.GetAPIVersion(),
				"kind", resource.object.GetKind(),
				"namespace", resource.object.GetNamespace(),
				"name", resource.object.GetName())
			return ctrl.Result{}, r.updateStatus(ctx, compositionTemplate, applied, err)
		}
		applied = append(applied, appliedResource)
	}

	if err := r.updateStatus(ctx, compositionTemplate, applied, nil); err != nil {
		return ctrl.Result{}, err
	}

	return ctrl.Result{}, nil
}

// SetupWithManager sets up the controller with the Manager.
func (r *CompositionTemplateReconciler) SetupWithManager(mgr ctrl.Manager) error {
	r.RESTMapper = mgr.GetRESTMapper()

	if r.Engines == nil {
		r.Engines = engine.NewRegistry(
			engine.GoTemplate{},
			engine.CUE{},
			engine.Jsonnet{},
		)
	}

	return ctrl.NewControllerManagedBy(mgr).
		For(&templatesv1alpha1.CompositionTemplate{}).
		Named("compositiontemplate").
		Complete(r)
}

type templateData struct {
	Name         string
	Namespace    string
	Labels       map[string]string
	Annotations  map[string]string
	TemplateKind string
}

type renderedResource struct {
	templateName string
	object       *unstructured.Unstructured
}

func (r *CompositionTemplateReconciler) renderResources(
	compositionTemplate *templatesv1alpha1.CompositionTemplate,
) ([]renderedResource, error) {
	if compositionTemplate.Spec.CRD.Spec.Names.Kind == "" {
		return nil, fmt.Errorf("spec.crd.spec.names.kind must not be empty")
	}

	if len(compositionTemplate.Spec.Resources) == 0 {
		return nil, fmt.Errorf("spec.resources must contain at least one template")
	}

	data := engine.TemplateData{
		Name:         compositionTemplate.Name,
		Namespace:    compositionTemplate.Namespace,
		Labels:       compositionTemplate.Labels,
		Annotations:  compositionTemplate.Annotations,
		TemplateKind: compositionTemplate.Spec.CRD.Spec.Names.Kind,
	}

	var resources []renderedResource
	for resourceIndex, resourceTemplate := range compositionTemplate.Spec.Resources {
		templateName := templateEntryName(resourceIndex)

		eng, err := r.Engines.Get(resourceTemplate.Engine)
		if err != nil {
			return nil, fmt.Errorf("spec.resources[%d]: %w", resourceIndex, err)
		}

		rendered, err := eng.Render(resourceTemplate.Source.Template, data)
		if err != nil {
			return nil, fmt.Errorf("render resource template %q: %w", templateName, err)
		}

		objects, err := decodeObjects(rendered)
		if err != nil {
			return nil, fmt.Errorf("decode resource template %q: %w", templateName, err)
		}

		for _, object := range objects {
			if object.GetAPIVersion() == "" || object.GetKind() == "" {
				return nil, fmt.Errorf(
					"resource template %q rendered an object without apiVersion or kind",
					templateName,
				)
			}
			if object.GetName() == "" {
				return nil, fmt.Errorf("resource template %q rendered %s without metadata.name",
					templateName, object.GroupVersionKind().String())
			}

			resources = append(resources, renderedResource{
				templateName: templateName,
				object:       object,
			})
		}
	}

	if len(resources) == 0 {
		return nil, fmt.Errorf("spec.resources rendered no Kubernetes objects")
	}

	return resources, nil
}

func templateEntryName(index int) string {
	return fmt.Sprintf("resources[%d]", index)
}

func decodeObjects(rendered string) ([]*unstructured.Unstructured, error) {
	decoder := yaml.NewYAMLOrJSONDecoder(strings.NewReader(rendered), 4096)
	var objects []*unstructured.Unstructured

	for {
		object := &unstructured.Unstructured{}
		if err := decoder.Decode(object); err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return nil, err
		}

		if len(object.Object) == 0 {
			continue
		}
		objects = append(objects, object)
	}

	return objects, nil
}

func (r *CompositionTemplateReconciler) applyResource(
	ctx context.Context,
	compositionTemplate *templatesv1alpha1.CompositionTemplate,
	resource renderedResource,
) (templatesv1alpha1.AppliedResource, error) {
	object := resource.object

	namespaced, err := r.isNamespaced(object.GroupVersionKind())
	if err != nil {
		return templatesv1alpha1.AppliedResource{}, err
	}

	if namespaced {
		if object.GetNamespace() == "" {
			object.SetNamespace(compositionTemplate.Namespace)
		}
		if object.GetNamespace() != compositionTemplate.Namespace {
			return templatesv1alpha1.AppliedResource{}, fmt.Errorf(
				"rendered %s %q targets namespace %q, but CompositionTemplate is in namespace %q",
				object.GroupVersionKind().String(),
				object.GetName(),
				object.GetNamespace(),
				compositionTemplate.Namespace,
			)
		}

		if err := ctrl.SetControllerReference(compositionTemplate, object, r.Scheme); err != nil {
			return templatesv1alpha1.AppliedResource{}, fmt.Errorf(
				"set owner reference on %s %q: %w",
				object.GroupVersionKind().String(),
				object.GetName(),
				err,
			)
		}
	} else if object.GetNamespace() != "" {
		return templatesv1alpha1.AppliedResource{}, fmt.Errorf(
			"cluster-scoped %s %q must not set metadata.namespace",
			object.GroupVersionKind().String(),
			object.GetName(),
		)
	}

	if err := r.Patch(
		ctx,
		object,
		client.Apply,
		client.FieldOwner("komposition-controller"),
		client.ForceOwnership,
	); err != nil {
		return templatesv1alpha1.AppliedResource{}, err
	}

	return templatesv1alpha1.AppliedResource{
		Template:   resource.templateName,
		APIVersion: object.GetAPIVersion(),
		Kind:       object.GetKind(),
		Namespace:  object.GetNamespace(),
		Name:       object.GetName(),
	}, nil
}

func (r *CompositionTemplateReconciler) isNamespaced(gvk schema.GroupVersionKind) (bool, error) {
	if r.RESTMapper == nil {
		return true, nil
	}

	mapping, err := r.RESTMapper.RESTMapping(gvk.GroupKind(), gvk.Version)
	if err != nil {
		return false, fmt.Errorf("find REST mapping for %s: %w", gvk.String(), err)
	}

	return mapping.Scope.Name() == apimeta.RESTScopeNameNamespace, nil
}

func (r *CompositionTemplateReconciler) updateStatus(
	ctx context.Context,
	compositionTemplate *templatesv1alpha1.CompositionTemplate,
	resources []templatesv1alpha1.AppliedResource,
	reconcileErr error,
) error {
	compositionTemplate.Status.ObservedGeneration = compositionTemplate.Generation
	compositionTemplate.Status.Resources = resources

	condition := metav1Condition(compositionTemplate.Generation, reconcileErr)
	apimeta.SetStatusCondition(&compositionTemplate.Status.Conditions, condition)

	if err := r.Status().Update(ctx, compositionTemplate); err != nil {
		if reconcileErr != nil {
			return fmt.Errorf("%w; additionally failed to update status: %v", reconcileErr, err)
		}
		return err
	}

	return reconcileErr
}

func metav1Condition(observedGeneration int64, reconcileErr error) metav1.Condition {
	if reconcileErr == nil {
		return metav1.Condition{
			Type:               "Ready",
			Status:             metav1.ConditionTrue,
			ObservedGeneration: observedGeneration,
			Reason:             "ResourcesApplied",
			Message:            "All rendered resources have been applied.",
		}
	}

	return metav1.Condition{
		Type:               "Ready",
		Status:             metav1.ConditionFalse,
		ObservedGeneration: observedGeneration,
		Reason:             "ReconcileFailed",
		Message:            reconcileErr.Error(),
	}
}
