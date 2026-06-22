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
	"hash/fnv"
	"io"
	"strings"
	"time"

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
	"github.com/infinity-blackhole/komposition/internal/metrics"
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

	startTime := time.Now()

	if err := r.ensureTemplateCRD(ctx, compositionTemplate); err != nil {
		logger.Error(err, "failed to ensure template-facing CRD",
			"template", compositionTemplate.Name,
			"namespace", compositionTemplate.Namespace,
		)
		metrics.ReconcileErrors.WithLabelValues("crd", compositionTemplate.Name).Inc()
		metrics.ReconcileDuration.WithLabelValues("error").Observe(time.Since(startTime).Seconds())
		metrics.ReconcileTotal.WithLabelValues("error", compositionTemplate.Name, compositionTemplate.Namespace).Inc()
		return ctrl.Result{}, r.updateStatus(ctx, compositionTemplate, nil, err)
	}

	resources, err := r.renderResources(compositionTemplate)
	if err != nil {
		logger.Error(err, "failed to render composition template",
			"template", compositionTemplate.Name,
			"namespace", compositionTemplate.Namespace,
		)
		metrics.ReconcileErrors.WithLabelValues("render", compositionTemplate.Name).Inc()
		metrics.ReconcileDuration.WithLabelValues("error").Observe(time.Since(startTime).Seconds())
		metrics.ReconcileTotal.WithLabelValues("error", compositionTemplate.Name, compositionTemplate.Namespace).Inc()
		return ctrl.Result{}, r.updateStatus(ctx, compositionTemplate, nil, err)
	}

	apperResources, err := r.applyResources(ctx, compositionTemplate, resources)
	if err != nil {
		logger.Error(err, "failed to apply rendered resources",
			"template", compositionTemplate.Name,
			"namespace", compositionTemplate.Namespace,
		)
		metrics.ReconcileErrors.WithLabelValues("apply", compositionTemplate.Name).Inc()
		metrics.ReconcileDuration.WithLabelValues("error").Observe(time.Since(startTime).Seconds())
		metrics.ReconcileTotal.WithLabelValues("error", compositionTemplate.Name, compositionTemplate.Namespace).Inc()
		return ctrl.Result{}, r.updateStatus(ctx, compositionTemplate, nil, err)
	}

	duration := time.Since(startTime).Seconds()
	metrics.ReconcileDuration.WithLabelValues("success").Observe(duration)
	metrics.ReconcileTotal.WithLabelValues("success", compositionTemplate.Name, compositionTemplate.Namespace).Inc()
	metrics.ResourcesAppliedTotal.WithLabelValues(compositionTemplate.Name, compositionTemplate.Namespace).Observe(float64(len(apperResources)))

	// Garbage collect orphaned resources (previously applied but no longer in the template).
	if err := r.garbageCollectOrphans(ctx, compositionTemplate, apperResources); err != nil {
		logger.Error(err, "failed to garbage collect orphaned resources")
	}

	if err := r.updateStatus(ctx, compositionTemplate, apperResources, nil); err != nil {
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

		// Owner references cannot cross namespaces. Only set the owner reference
		// when the resource is in the same namespace as the CompositionTemplate.
		if object.GetNamespace() == compositionTemplate.Namespace {
			if err := ctrl.SetControllerReference(compositionTemplate, object, r.Scheme); err != nil {
				return templatesv1alpha1.AppliedResource{}, fmt.Errorf(
					"set owner reference on %s %q: %w",
					object.GroupVersionKind().String(),
					object.GetName(),
					err,
				)
			}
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
		UID:        string(object.GetUID()),
		ResourceApplied: templatesv1alpha1.ResourceApplied{
			Condition:       templatesv1alpha1.ResourceConditionReady,
			LastAppliedTime: metav1.Now(),
			LastAppliedHash: hashString(resource.templateName),
		},
	}, nil
}

func hashString(s string) string {
	h := fnv.New32a()
	h.Write([]byte(s))
	return fmt.Sprintf("%08x", h.Sum32())
}

func (r *CompositionTemplateReconciler) applyResources(
	ctx context.Context,
	compositionTemplate *templatesv1alpha1.CompositionTemplate,
	resources []renderedResource,
) ([]templatesv1alpha1.AppliedResource, error) {
	applied := make([]templatesv1alpha1.AppliedResource, 0, len(resources))
	for _, resource := range resources {
		appliedResource, err := r.applyResource(ctx, compositionTemplate, resource)
		if err != nil {
			log.FromContext(ctx).Error(err, "failed to apply rendered resource",
				"apiVersion", resource.object.GetAPIVersion(),
				"kind", resource.object.GetKind(),
				"namespace", resource.object.GetNamespace(),
				"name", resource.object.GetName())
			return nil, fmt.Errorf("apply resource %s %q: %w",
				resource.object.GroupVersionKind().String(),
				resource.object.GetName(), err)
		}
		applied = append(applied, appliedResource)
	}
	return applied, nil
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

// garbageCollectOrphans deletes resources that were previously applied but
// are no longer in the current rendered resource set.
func (r *CompositionTemplateReconciler) garbageCollectOrphans(
	ctx context.Context,
	compositionTemplate *templatesv1alpha1.CompositionTemplate,
	currentResources []templatesv1alpha1.AppliedResource,
) error {
	// Build a set of currently applied resource keys (apiVersion/kind/namespace/name).
	currentSet := make(map[string]struct{}, len(currentResources))
	for _, res := range currentResources {
		key := fmt.Sprintf("%s/%s/%s/%s", res.APIVersion, res.Kind, res.Namespace, res.Name)
		currentSet[key] = struct{}{}
	}

	// Check previously applied resources from the status.
	for _, prev := range compositionTemplate.Status.Resources {
		key := fmt.Sprintf("%s/%s/%s/%s", prev.APIVersion, prev.Kind, prev.Namespace, prev.Name)
		if _, ok := currentSet[key]; ok {
			continue
		}

		// This resource was previously applied but is no longer in the template.
		gvk := schema.GroupVersionKind{
			Group:   prev.APIVersion,
			Version: prev.APIVersion,
			Kind:    prev.Kind,
		}
		// Parse group and version from apiVersion string.
		if idx := strings.Index(prev.APIVersion, "/"); idx != -1 {
			gvk.Group = prev.APIVersion[:idx]
			gvk.Version = prev.APIVersion[idx+1:]
		} else {
			gvk.Group = ""
			gvk.Version = prev.APIVersion
		}

		obj := &unstructured.Unstructured{}
		obj.SetGroupVersionKind(gvk)
		obj.SetName(prev.Name)
		if prev.Namespace != "" {
			obj.SetNamespace(prev.Namespace)
		}

		if err := r.Delete(ctx, obj); err != nil {
			if client.IgnoreNotFound(err) != nil {
				log.FromContext(ctx).Error(err, "failed to delete orphaned resource",
					"apiVersion", prev.APIVersion,
					"kind", prev.Kind,
					"namespace", prev.Namespace,
					"name", prev.Name)
				metrics.ReconcileErrors.WithLabelValues("gc_delete", compositionTemplate.Name).Inc()
			}
		} else {
			log.FromContext(ctx).Info("deleted orphaned resource",
				"apiVersion", prev.APIVersion,
				"kind", prev.Kind,
				"namespace", prev.Namespace,
				"name", prev.Name)
		}
	}

	return nil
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
