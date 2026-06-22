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
	"encoding/json"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	apimeta "k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/rest"
	"sigs.k8s.io/controller-runtime/pkg/client/apiutil"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	templatesv1alpha1 "github.com/infinity-blackhole/komposition/api/v1alpha1"
	"github.com/infinity-blackhole/komposition/internal/engine"
)

var _ = Describe("CompositionTemplate Controller", func() {
	Context("When reconciling a resource", func() {
		const resourceName = "test-resource"
		const namespace = "default"

		ctx := context.Background()

		typeNamespacedName := types.NamespacedName{
			Name:      resourceName,
			Namespace: namespace,
		}

		BeforeEach(func() {
			By("creating the test namespace")
			err := k8sClient.Create(ctx, &corev1.Namespace{
				ObjectMeta: metav1.ObjectMeta{Name: namespace},
			})
			if err != nil && !errors.IsAlreadyExists(err) {
				Expect(err).NotTo(HaveOccurred())
			}

			By("creating the custom resource for the Kind CompositionTemplate")
			compositionTemplate := &templatesv1alpha1.CompositionTemplate{}
			err = k8sClient.Get(ctx, typeNamespacedName, compositionTemplate)
			if err != nil && errors.IsNotFound(err) {
				resource := &templatesv1alpha1.CompositionTemplate{
					ObjectMeta: metav1.ObjectMeta{
						Name:      resourceName,
						Namespace: namespace,
					},
					Spec: templatesv1alpha1.CompositionTemplateSpec{
						CRD: templatesv1alpha1.CompositionTemplateCRD{
							Spec: templatesv1alpha1.CompositionTemplateCRDSpec{
								Names: templatesv1alpha1.CompositionTemplateCRDNames{
									Kind: "AppSettings",
								},
								Validation: &templatesv1alpha1.CompositionTemplateValidation{
									OpenAPIV3Schema: jsonValue(map[string]interface{}{
										"type": "object",
										"properties": map[string]interface{}{
											"message": map[string]interface{}{
												"type": "string",
											},
										},
									}),
								},
							},
						},
						Resources: []templatesv1alpha1.CompositionTemplateResource{
							{
								Engine: "GoTemplate",
								Source: templatesv1alpha1.CompositionTemplateSource{
									Version: "v1",
									Template: `apiVersion: v1
kind: ConfigMap
metadata:
  name: "{{ .Name }}-settings"
data:
  template-kind: "{{ .TemplateKind }}"
`,
								},
							},
						},
					},
				}
				Expect(k8sClient.Create(ctx, resource)).To(Succeed())
			}
		})

		AfterEach(func() {
			By("cleaning up resources")
			configMap := &corev1.ConfigMap{}
			err := k8sClient.Get(ctx, types.NamespacedName{
				Name:      resourceName + "-settings",
				Namespace: namespace,
			}, configMap)
			if err == nil {
				Expect(k8sClient.Delete(ctx, configMap)).To(Succeed())
			}

			resource := &templatesv1alpha1.CompositionTemplate{}
			err = k8sClient.Get(ctx, typeNamespacedName, resource)
			if err == nil {
				Expect(k8sClient.Delete(ctx, resource)).To(Succeed())
			}
		})

		It("should render and apply the configured resources", func() {
			By("Reconciling the created resource")
			httpClient, err := rest.HTTPClientFor(cfg)
			Expect(err).NotTo(HaveOccurred())
			restMapper, err := apiutil.NewDynamicRESTMapper(cfg, httpClient)
			Expect(err).NotTo(HaveOccurred())

			controllerReconciler := &CompositionTemplateReconciler{
				Client:     k8sClient,
				Scheme:     k8sClient.Scheme(),
				RESTMapper: restMapper,
				Engines: engine.NewRegistry(
					engine.GoTemplate{},
					engine.CUE{},
					engine.Jsonnet{},
				),
			}

			_, err = controllerReconciler.Reconcile(ctx, reconcile.Request{
				NamespacedName: typeNamespacedName,
			})
			Expect(err).NotTo(HaveOccurred())

			By("checking the rendered ConfigMap")
			configMap := &corev1.ConfigMap{}
			Expect(k8sClient.Get(ctx, types.NamespacedName{
				Name:      resourceName + "-settings",
				Namespace: namespace,
			}, configMap)).To(Succeed())
			Expect(configMap.Data).To(HaveKeyWithValue("template-kind", "AppSettings"))
			Expect(configMap.OwnerReferences).To(HaveLen(1))
			Expect(configMap.OwnerReferences[0].Name).To(Equal(resourceName))

			By("checking CompositionTemplate status")
			compositionTemplate := &templatesv1alpha1.CompositionTemplate{}
			Expect(k8sClient.Get(ctx, typeNamespacedName, compositionTemplate)).To(Succeed())
			condition := apimeta.FindStatusCondition(compositionTemplate.Status.Conditions, "Ready")
			Expect(condition).NotTo(BeNil())
			Expect(condition.Status).To(Equal(metav1.ConditionTrue))
			Expect(condition.Reason).To(Equal("ResourcesApplied"))
			Expect(
				compositionTemplate.Status.ObservedGeneration,
			).To(Equal(compositionTemplate.Generation))
			Expect(compositionTemplate.Status.Resources).To(HaveLen(1))
			applied := compositionTemplate.Status.Resources[0]
			Expect(applied.Template).To(Equal("resources[0]"))
			Expect(applied.APIVersion).To(Equal("v1"))
			Expect(applied.Kind).To(Equal("ConfigMap"))
			Expect(applied.Namespace).To(Equal(namespace))
			Expect(applied.Name).To(Equal(resourceName + "-settings"))
			Expect(applied.ResourceApplied.Condition).To(Equal(templatesv1alpha1.ResourceConditionReady))
			Expect(applied.ResourceApplied.LastAppliedHash).To(Equal("9eef0af4"))
			Expect(applied.ResourceApplied.LastAppliedTime.Time).To(BeTemporally("~", time.Now(), time.Second))
		})
	})
})

func jsonValue(value interface{}) runtime.RawExtension {
	raw, err := json.Marshal(value)
	Expect(err).NotTo(HaveOccurred())
	return runtime.RawExtension{Raw: raw}
}
