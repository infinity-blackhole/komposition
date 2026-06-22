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
	"testing"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	templatesv1alpha1 "github.com/infinity-blackhole/komposition/api/v1alpha1"
)

// Unit tests (no envtest required).

func TestUpdateSetCondition_Success(t *testing.T) {
	conditions := []metav1.Condition{}
	result := updateSetCondition(conditions, 1, nil)

	if len(result) != 1 {
		t.Fatalf("expected 1 condition, got %d", len(result))
	}
	if result[0].Type != "Ready" {
		t.Errorf("expected type Ready, got %q", result[0].Type)
	}
	if result[0].Status != metav1.ConditionTrue {
		t.Errorf("expected status True, got %v", result[0].Status)
	}
	if result[0].Reason != "TemplatesCreated" {
		t.Errorf("expected reason TemplatesCreated, got %q", result[0].Reason)
	}
	if result[0].ObservedGeneration != 1 {
		t.Errorf("expected observed generation 1, got %d", result[0].ObservedGeneration)
	}
	if result[0].LastTransitionTime.IsZero() {
		t.Error("expected LastTransitionTime to be set")
	}
}

func TestUpdateSetCondition_Error(t *testing.T) {
	conditions := []metav1.Condition{}
	result := updateSetCondition(conditions, 2, &testError{msg: "test failure"})

	if len(result) != 1 {
		t.Fatalf("expected 1 condition, got %d", len(result))
	}
	if result[0].Status != metav1.ConditionFalse {
		t.Errorf("expected status False, got %v", result[0].Status)
	}
	if result[0].Reason != "ReconcileFailed" {
		t.Errorf("expected reason ReconcileFailed, got %q", result[0].Reason)
	}
	if result[0].Message != "test failure" {
		t.Errorf("expected message 'test failure', got %q", result[0].Message)
	}
	if result[0].LastTransitionTime.IsZero() {
		t.Error("expected LastTransitionTime to be set")
	}
}

func TestUpdateSetCondition_UpdatesExisting(t *testing.T) {
	existing := metav1.Condition{
		Type:               "Ready",
		Status:             metav1.ConditionFalse,
		ObservedGeneration: 1,
		Reason:             "ReconcileFailed",
		Message:            "old error",
	}
	conditions := []metav1.Condition{existing}

	result := updateSetCondition(conditions, 3, nil)

	if len(result) != 1 {
		t.Fatalf("expected 1 condition, got %d", len(result))
	}
	if result[0].Status != metav1.ConditionTrue {
		t.Errorf("expected status True after update, got %v", result[0].Status)
	}
	if result[0].ObservedGeneration != 3 {
		t.Errorf("expected observed generation 3, got %d", result[0].ObservedGeneration)
	}
}

func TestSetCondition_ReplacesByType(t *testing.T) {
	conditions := []metav1.Condition{
		{Type: "Ready", Status: metav1.ConditionFalse},
		{Type: "Other", Status: metav1.ConditionTrue},
	}

	result := setCondition(conditions, metav1.Condition{Type: "Ready", Status: metav1.ConditionTrue})

	if len(result) != 2 {
		t.Fatalf("expected 2 conditions, got %d", len(result))
	}
	for _, c := range result {
		if c.Type == "Ready" && c.Status != metav1.ConditionTrue {
			t.Errorf("expected Ready to be True, got %v", c.Status)
		}
		if c.Type == "Other" && c.Status != metav1.ConditionTrue {
			t.Errorf("expected Other to remain True, got %v", c.Status)
		}
	}
}

func TestSetCondition_AppendsNew(t *testing.T) {
	conditions := []metav1.Condition{
		{Type: "Ready", Status: metav1.ConditionTrue},
	}

	result := setCondition(conditions, metav1.Condition{Type: "New", Status: metav1.ConditionFalse})

	if len(result) != 2 {
		t.Fatalf("expected 2 conditions, got %d", len(result))
	}
}

func TestCompositionSetTemplateConditionConstants(t *testing.T) {
	if templatesv1alpha1.CompositionSetTemplateConditionReady != "Ready" {
		t.Errorf("expected Ready constant to be 'Ready', got %q", templatesv1alpha1.CompositionSetTemplateConditionReady)
	}
	if templatesv1alpha1.CompositionSetTemplateConditionError != "Error" {
		t.Errorf("expected Error constant to be 'Error', got %q", templatesv1alpha1.CompositionSetTemplateConditionError)
	}
}

type testError struct {
	msg string
}

func (e *testError) Error() string {
	return e.msg
}

// Integration tests (require envtest).

var _ = Describe("CompositionSet Controller", func() {
	Context("When reconciling a CompositionSet", func() {
		const setName = "test-set"
		const namespace = "default"

		ctx := context.Background()

		typeNamespacedName := types.NamespacedName{
			Name:      setName,
			Namespace: namespace,
		}

		BeforeEach(func() {
			By("creating the CompositionSet")
			compositionSet := &templatesv1alpha1.CompositionSet{}
			err := k8sClient.Get(ctx, typeNamespacedName, compositionSet)
			if err != nil {
				resource := &templatesv1alpha1.CompositionSet{
					ObjectMeta: metav1.ObjectMeta{
						Name:      setName,
						Namespace: namespace,
					},
					Spec: templatesv1alpha1.CompositionSetSpec{
						Templates: []templatesv1alpha1.CompositionSetTemplateEntry{
							{
								Name: "web-app",
								CompositionTemplateSpec: templatesv1alpha1.CompositionTemplateSpec{
									CRD: templatesv1alpha1.CompositionTemplateCRD{
										Spec: templatesv1alpha1.CompositionTemplateCRDSpec{
											Names: templatesv1alpha1.CompositionTemplateCRDNames{
												Kind: "WebApp",
											},
										},
									},
									Resources: []templatesv1alpha1.CompositionTemplateResource{
										{
											Engine: "GoTemplate",
											Source: templatesv1alpha1.CompositionTemplateSource{
												Template: `apiVersion: v1
kind: ConfigMap
metadata:
  name: "{{ .Name }}-config"
  namespace: "{{ .Namespace }}"
data:
  kind: "{{ .TemplateKind }}"
`,
											},
										},
									},
								},
							},
						},
					},
				}
				Expect(k8sClient.Create(ctx, resource)).To(Succeed())
			}
		})

		AfterEach(func() {
			By("cleaning up the CompositionSet and child templates")
			set := &templatesv1alpha1.CompositionSet{}
			err := k8sClient.Get(ctx, typeNamespacedName, set)
			if err == nil {
				Expect(k8sClient.Delete(ctx, set)).To(Succeed())
			}
		})

		It("should create child CompositionTemplates", func() {
			By("reconciling the CompositionSet")
			controllerReconciler := &CompositionSetReconciler{
				Client: k8sClient,
				Scheme: k8sClient.Scheme(),
			}

			_, err := controllerReconciler.Reconcile(ctx, reconcile.Request{
				NamespacedName: typeNamespacedName,
			})
			Expect(err).NotTo(HaveOccurred())

			By("checking the child CompositionTemplate was created")
			childTemplate := &templatesv1alpha1.CompositionTemplate{}
			childName := types.NamespacedName{
				Name:      setName + "-web-app",
				Namespace: namespace,
			}
			Eventually(func() error {
				return k8sClient.Get(ctx, childName, childTemplate)
			}, time.Second*10, time.Millisecond*250).Should(Succeed())

			By("verifying the child template spec matches")
			Expect(childTemplate.Spec.CRD.Spec.Names.Kind).To(Equal("WebApp"))
			Expect(childTemplate.Spec.Resources).To(HaveLen(1))
			Expect(childTemplate.Spec.Resources[0].Engine).To(Equal("GoTemplate"))

			By("verifying the CompositionSet status")
			compositionSet := &templatesv1alpha1.CompositionSet{}
			Expect(k8sClient.Get(ctx, typeNamespacedName, compositionSet)).To(Succeed())
			Expect(compositionSet.Status.Templates).To(HaveLen(1))
			Expect(compositionSet.Status.Templates[0].Name).To(Equal(setName + "-web-app"))
			Expect(compositionSet.Status.Templates[0].Condition).To(Equal(templatesv1alpha1.CompositionSetTemplateConditionReady))
		})

		It("should set Ready condition with LastTransitionTime", func() {
			By("reconciling the CompositionSet")
			controllerReconciler := &CompositionSetReconciler{
				Client: k8sClient,
				Scheme: k8sClient.Scheme(),
			}

			_, err := controllerReconciler.Reconcile(ctx, reconcile.Request{
				NamespacedName: typeNamespacedName,
			})
			Expect(err).NotTo(HaveOccurred())

			By("checking the status condition has LastTransitionTime")
			compositionSet := &templatesv1alpha1.CompositionSet{}
			Expect(k8sClient.Get(ctx, typeNamespacedName, compositionSet)).To(Succeed())
			Expect(compositionSet.Status.Conditions).To(HaveLen(1))
			Expect(compositionSet.Status.Conditions[0].Type).To(Equal("Ready"))
			Expect(compositionSet.Status.Conditions[0].Status).To(Equal(metav1.ConditionTrue))
			Expect(compositionSet.Status.Conditions[0].LastTransitionTime).NotTo(BeZero())
		})

		It("should handle multiple templates", func() {
			By("updating the CompositionSet with multiple templates")
			compositionSet := &templatesv1alpha1.CompositionSet{}
			Expect(k8sClient.Get(ctx, typeNamespacedName, compositionSet)).To(Succeed())

			compositionSet.Spec.Templates = append(compositionSet.Spec.Templates,
				templatesv1alpha1.CompositionSetTemplateEntry{
					Name: "api-service",
					CompositionTemplateSpec: templatesv1alpha1.CompositionTemplateSpec{
						CRD: templatesv1alpha1.CompositionTemplateCRD{
							Spec: templatesv1alpha1.CompositionTemplateCRDSpec{
								Names: templatesv1alpha1.CompositionTemplateCRDNames{
									Kind: "ApiService",
								},
							},
						},
						Resources: []templatesv1alpha1.CompositionTemplateResource{
							{
								Engine: "GoTemplate",
								Source: templatesv1alpha1.CompositionTemplateSource{
									Template: `apiVersion: v1
kind: Service
metadata:
  name: "{{ .Name }}-svc"
  namespace: "{{ .Namespace }}"
spec:
  selector:
    app: "{{ .Name }}"
  ports:
  - port: 80
    targetPort: 8080
`,
								},
							},
						},
					},
				},
			)
			Expect(k8sClient.Update(ctx, compositionSet)).To(Succeed())

			By("reconciling the updated CompositionSet")
			controllerReconciler := &CompositionSetReconciler{
				Client: k8sClient,
				Scheme: k8sClient.Scheme(),
			}

			_, err := controllerReconciler.Reconcile(ctx, reconcile.Request{
				NamespacedName: typeNamespacedName,
			})
			Expect(err).NotTo(HaveOccurred())

			By("verifying both child templates exist")
			webApp := &templatesv1alpha1.CompositionTemplate{}
			Eventually(func() error {
				return k8sClient.Get(ctx, types.NamespacedName{
					Name:      setName + "-web-app",
					Namespace: namespace,
				}, webApp)
			}, time.Second*10, time.Millisecond*250).Should(Succeed())

			apiService := &templatesv1alpha1.CompositionTemplate{}
			Eventually(func() error {
				return k8sClient.Get(ctx, types.NamespacedName{
					Name:      setName + "-api-service",
					Namespace: namespace,
				}, apiService)
			}, time.Second*10, time.Millisecond*250).Should(Succeed())

			By("verifying the CompositionSet status tracks both templates")
			Expect(k8sClient.Get(ctx, typeNamespacedName, compositionSet)).To(Succeed())
			Expect(compositionSet.Status.Templates).To(HaveLen(2))
		})

		It("should handle deletion gracefully", func() {
			By("reconciling the CompositionSet first")
			controllerReconciler := &CompositionSetReconciler{
				Client: k8sClient,
				Scheme: k8sClient.Scheme(),
			}

			_, err := controllerReconciler.Reconcile(ctx, reconcile.Request{
				NamespacedName: typeNamespacedName,
			})
			Expect(err).NotTo(HaveOccurred())

			By("deleting the CompositionSet")
			compositionSet := &templatesv1alpha1.CompositionSet{}
			Expect(k8sClient.Get(ctx, typeNamespacedName, compositionSet)).To(Succeed())
			Expect(k8sClient.Delete(ctx, compositionSet)).To(Succeed())

			By("reconciling during deletion")
			_, err = controllerReconciler.Reconcile(ctx, reconcile.Request{
				NamespacedName: typeNamespacedName,
			})
			Expect(err).NotTo(HaveOccurred())
		})
	})
})
