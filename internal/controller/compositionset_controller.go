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
	"fmt"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/log"

	templatesv1alpha1 "github.com/infinity-blackhole/komposition/api/v1alpha1"
)

// CompositionSetReconciler reconciles a CompositionSet object.
type CompositionSetReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

// +kubebuilder:rbac:groups=templates.komposition.io,resources=compositionsets,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=templates.komposition.io,resources=compositionsets/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=templates.komposition.io,resources=compositionsets/finalizers,verbs=update
// +kubebuilder:rbac:groups=templates.komposition.io,resources=compositiontemplates,verbs=get;list;watch;create;update;patch;delete

func (r *CompositionSetReconciler) Reconcile(
	ctx context.Context,
	req ctrl.Request,
) (ctrl.Result, error) {
	logger := log.FromContext(ctx)

	compositionSet := &templatesv1alpha1.CompositionSet{}
	if err := r.Get(ctx, req.NamespacedName, compositionSet); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	if !compositionSet.DeletionTimestamp.IsZero() {
		return ctrl.Result{}, nil
	}

	var applyErr error
	var createdTemplates []templatesv1alpha1.CompositionSetTemplateStatus

	for _, templateRef := range compositionSet.Spec.Templates {
		templateName := fmt.Sprintf("%s-%s", compositionSet.Name, templateRef.Name)

		existing := &templatesv1alpha1.CompositionTemplate{}
		err := r.Get(ctx, types.NamespacedName{
			Name:      templateName,
			Namespace: compositionSet.Namespace,
		}, existing)

		if err == nil {
			// Template already exists — verify it's owned by this set.
			logger.Info("CompositionTemplate already exists",
				"template", templateName,
				"compositionSet", compositionSet.Name,
			)
			createdTemplates = append(createdTemplates, templatesv1alpha1.CompositionSetTemplateStatus{
				Name:      templateName,
				UID:       string(existing.UID),
				Condition: templatesv1alpha1.CompositionTemplateConditionReady,
			})
			continue
		}

		// Create a new CompositionTemplate for this entry.
		parameters := templateRef.Parameters
		if parameters == nil {
			parameters = compositionSet.Spec.Parameters
		}

		ct := &templatesv1alpha1.CompositionTemplate{
			ObjectMeta: metav1.ObjectMeta{
				Name:      templateName,
				Namespace: compositionSet.Namespace,
				Labels: map[string]string{
					"komposition.io/compositionset": compositionSet.Name,
				},
			},
			Spec: templatesv1alpha1.CompositionTemplateSpec{
				Resources: []templatesv1alpha1.CompositionTemplateResource{
					{
						Engine: "gotemplate",
						Source: templatesv1alpha1.CompositionTemplateSource{
							Template: placeholderTemplate(templateName),
						},
					},
				},
			},
		}

		if err := ctrl.SetControllerReference(compositionSet, ct, r.Scheme); err != nil {
			applyErr = fmt.Errorf("set owner reference on template %q: %w", templateName, err)
			createdTemplates = append(createdTemplates, templatesv1alpha1.CompositionSetTemplateStatus{
				Name:      templateName,
				Condition: templatesv1alpha1.CompositionTemplateConditionError,
			})
			break
		}

		if err := r.Create(ctx, ct); err != nil {
			applyErr = fmt.Errorf("create template %q: %w", templateName, err)
			createdTemplates = append(createdTemplates, templatesv1alpha1.CompositionSetTemplateStatus{
				Name:      templateName,
				Condition: templatesv1alpha1.CompositionTemplateConditionError,
			})
			break
		}

		logger.Info("created CompositionTemplate",
			"template", templateName,
			"compositionSet", compositionSet.Name,
		)
		createdTemplates = append(createdTemplates, templatesv1alpha1.CompositionSetTemplateStatus{
			Name:      templateName,
			UID:       string(ct.UID),
			Condition: templatesv1alpha1.CompositionTemplateConditionReady,
		})
	}

	compositionSet.Status.ObservedGeneration = compositionSet.Generation
	compositionSet.Status.Templates = createdTemplates

	if applyErr != nil {
		compositionSet.Status.Conditions = updateSetCondition(
			compositionSet.Status.Conditions,
			compositionSet.Generation,
			applyErr,
		)
	} else {
		compositionSet.Status.Conditions = updateSetCondition(
			compositionSet.Status.Conditions,
			compositionSet.Generation,
			nil,
		)
	}

	if err := r.Status().Update(ctx, compositionSet); err != nil {
		if applyErr != nil {
			return ctrl.Result{}, fmt.Errorf("%w; additionally failed to update status: %v", applyErr, err)
		}
		return ctrl.Result{}, err
	}

	return ctrl.Result{}, applyErr
}

// SetupWithManager sets up the controller with the Manager.
func (r *CompositionSetReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&templatesv1alpha1.CompositionSet{}).
		Owns(&templatesv1alpha1.CompositionTemplate{}).
		Named("compositionset").
		Complete(r)
}

func placeholderTemplate(name string) string {
	return fmt.Sprintf(`# Generated by CompositionSet
# Replace this with your template content.
# Parameters are available as .Name, .Namespace, .Labels, .Annotations, .TemplateKind
apiVersion: v1
kind: ConfigMap
metadata:
  name: %s-generated
  labels:
    generated-by: komposition
data:
  placeholder: "true"
`, name)
}

func updateSetCondition(
	conditions []metav1.Condition,
	observedGeneration int64,
	err error,
) []metav1.Condition {
	if err == nil {
		return setCondition(conditions, metav1.Condition{
			Type:               "Ready",
			Status:             metav1.ConditionTrue,
			ObservedGeneration: observedGeneration,
			Reason:             "TemplatesCreated",
			Message:            "All CompositionTemplate resources created successfully.",
		})
	}

	return setCondition(conditions, metav1.Condition{
		Type:               "Ready",
		Status:             metav1.ConditionFalse,
		ObservedGeneration: observedGeneration,
		Reason:             "ReconcileFailed",
		Message:            err.Error(),
	})
}

func setCondition(
	conditions []metav1.Condition,
	condition metav1.Condition,
) []metav1.Condition {
	for i, c := range conditions {
		if c.Type == condition.Type {
			conditions[i] = condition
			return conditions
		}
	}
	return append(conditions, condition)
}
