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

package webhook

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/cel-go/cel"
	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	templatesv1alpha1 "github.com/infinity-blackhole/komposition/api/v1alpha1"
	"github.com/infinity-blackhole/komposition/internal/engine"
)

// CompositionTemplateWebhook validates CompositionTemplate resources.
type CompositionTemplateWebhook struct {
	Client  client.Client
	Scheme  *runtime.Scheme
	Engines *engine.Registry
}

// +kubebuilder:webhook:path=/validate-templates-komposition-io-v1alpha1-compositiontemplate,mutating=false,failurePolicy=fail,groups=templates.komposition.io,resources=compositiontemplates,verbs=create;update,versions=v1alpha1,name=vcompositiontemplate.kb.io,admissionReviewVersions=v1,sideEffects=None

var _ admission.Handler = &CompositionTemplateWebhook{}

// Handle implements admission.Handler.
func (w *CompositionTemplateWebhook) Handle(
	ctx context.Context,
	req admission.Request,
) admission.Response {
	ct := &templatesv1alpha1.CompositionTemplate{}
	if err := w.Scheme.Convert(req.Object, ct, nil); err != nil {
		return admission.Errored(400, fmt.Errorf("decode request object: %w", err))
	}

	if errs := w.validate(ct); len(errs) > 0 {
		return admission.Denied(strings.Join(errs, "; "))
	}

	return admission.Allowed("")
}

func (w *CompositionTemplateWebhook) validate(ct *templatesv1alpha1.CompositionTemplate) []string {
	var errs []string

	// Validate CRD kind.
	kind := ct.Spec.CRD.Spec.Names.Kind
	if kind == "" {
		errs = append(errs, "spec.crd.spec.names.kind must not be empty")
	} else {
		if len(kind) > 63 {
			errs = append(errs, "spec.crd.spec.names.kind must be 63 characters or fewer")
		}
		for _, c := range kind {
			if !((c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9')) {
				errs = append(errs, "spec.crd.spec.names.kind must contain only alphanumeric characters")
				break
			}
		}
	}

	// Validate resources.
	if len(ct.Spec.Resources) == 0 {
		errs = append(errs, "spec.resources must contain at least one entry")
	}

	// Validate each resource.
	availableEngines := w.availableEngines()
	for i, res := range ct.Spec.Resources {
		if res.Engine == "" {
			errs = append(errs, fmt.Sprintf("spec.resources[%d].engine must not be empty", i))
			continue
		}
		if _, err := w.Engines.Get(res.Engine); err != nil {
			errs = append(errs, fmt.Sprintf(
				"spec.resources[%d].engine %q is not supported; available: %v",
				i, res.Engine, availableEngines,
			))
		}
		if res.Source.Template == "" {
			errs = append(errs, fmt.Sprintf("spec.resources[%d].source.template must not be empty", i))
		}
	}

	// Validate validation schema size.
	if ct.Spec.CRD.Spec.Validation != nil && ct.Spec.CRD.Spec.Validation.OpenAPIV3Schema.Raw != nil {
		if len(ct.Spec.CRD.Spec.Validation.OpenAPIV3Schema.Raw) > 1024*1024 {
			errs = append(errs, "spec.crd.spec.validation.openAPIV3Schema must not exceed 1MB")
		}
	}

	// Validate CRD name doesn't conflict with Kubernetes built-in kinds.
	if kind != "" {
		builtInKinds := map[string]bool{
			"Pod": true, "Service": true, "ConfigMap": true, "Secret": true,
			"Namespace": true, "Node": true, "PersistentVolume": true,
			"PersistentVolumeClaim": true, "Deployment": true, "StatefulSet": true,
			"DaemonSet": true, "Job": true, "CronJob": true, "Ingress": true,
		}
		if builtInKinds[kind] {
			errs = append(errs, fmt.Sprintf("spec.crd.spec.names.kind %q conflicts with a Kubernetes built-in kind", kind))
		}
	}

	// Validate CEL expressions compile and have correct structure.
	if ct.Spec.CRD.Spec.Validation != nil {
		if celErrs := w.validateCEL(ct.Spec.CRD.Spec.Validation.CEL); len(celErrs) > 0 {
			errs = append(errs, celErrs...)
		}
	}

	return errs
}

func (w *CompositionTemplateWebhook) validateCEL(celRules []templatesv1alpha1.CompositionTemplateCEL) []string {
	var errs []string

	env, err := cel.NewEnv(
		cel.Variable("params", cel.DynType),
	)
	if err != nil {
		return []string{"failed to create CEL environment: " + err.Error()}
	}

	for i, rule := range celRules {
		if rule.Expression == "" {
			errs = append(errs, fmt.Sprintf("spec.crd.spec.validation.cel[%d].expression must not be empty", i))
			continue
		}

		ast, issues := env.Compile(rule.Expression)
		if issues != nil && issues.Err() != nil {
			errs = append(errs, fmt.Sprintf(
				"spec.crd.spec.validation.cel[%d].expression: invalid CEL: %v",
				i, issues.Err(),
			))
			continue
		}

		// Verify the expression returns a bool.
		if ast.OutputType() != cel.BoolType {
			errs = append(errs, fmt.Sprintf(
				"spec.crd.spec.validation.cel[%d].expression: must return bool, got %v",
				i, ast.OutputType(),
			))
			continue
		}

		program, err := env.Program(ast)
		if err != nil {
			errs = append(errs, fmt.Sprintf(
				"spec.crd.spec.validation.cel[%d].expression: failed to create program: %v",
				i, err,
			))
			continue
		}

		// Evaluate with empty params to catch any immediate errors.
		_, _, err = program.Eval(map[string]any{
			"params": map[string]any{},
		})
		if err != nil && !strings.Contains(err.Error(), "no such key") {
			errs = append(errs, fmt.Sprintf(
				"spec.crd.spec.validation.cel[%d].expression: evaluation error: %v",
				i, err,
			))
		}
	}

	return errs
}

func (w *CompositionTemplateWebhook) availableEngines() []string {
	return []string{"GoTemplate", "CUE", "Jsonnet"}
}

// ValidateCreate implements admission.CustomValidator.
func (w *CompositionTemplateWebhook) ValidateCreate(
	ctx context.Context,
	req admission.Request,
) admission.Response {
	return w.Handle(ctx, req)
}

// ValidateUpdate implements admission.CustomValidator.
func (w *CompositionTemplateWebhook) ValidateUpdate(
	ctx context.Context,
	req admission.Request,
) admission.Response {
	ct := &templatesv1alpha1.CompositionTemplate{}
	if err := w.Scheme.Convert(req.Object, ct, nil); err != nil {
		return admission.Errored(400, fmt.Errorf("decode request object: %w", err))
	}
	old := &templatesv1alpha1.CompositionTemplate{}
	if err := w.Scheme.Convert(req.OldObject, old, nil); err != nil {
		return admission.Errored(400, fmt.Errorf("decode old object: %w", err))
	}

	if errs := w.validate(ct); len(errs) > 0 {
		return admission.Denied(strings.Join(errs, "; "))
	}

	// Prevent changing the template-facing kind.
	if old.Spec.CRD.Spec.Names.Kind != "" && ct.Spec.CRD.Spec.Names.Kind != old.Spec.CRD.Spec.Names.Kind {
		return admission.Denied("spec.crd.spec.names.kind is immutable once set")
	}

	return admission.Allowed("")
}

// SetupWithManager registers the webhook with the manager.
func (w *CompositionTemplateWebhook) SetupWithManager(mgr ctrl.Manager) error {
	mgr.GetWebhookServer().Register(
		"/validate-templates-komposition-io-v1alpha1-compositiontemplate",
		&admission.Webhook{Handler: w},
	)
	return nil
}

// ValidateDelete implements admission.CustomValidator.
func (w *CompositionTemplateWebhook) ValidateDelete(
	ctx context.Context,
	req admission.Request,
) admission.Response {
	// Allow deletion — the controller handles cleanup.
	return admission.Allowed("")
}
