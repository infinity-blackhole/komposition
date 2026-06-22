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

package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"sigs.k8s.io/controller-runtime/pkg/metrics"
)

var (
	// ReconcileTotal counts the number of reconcile operations, partitioned
	// by result (success/error) and composition template name.
	ReconcileTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "komposition_reconcile_total",
			Help: "Total number of reconcile operations, partitioned by result and template name.",
		},
		[]string{"result", "template_name", "namespace"},
	)

	// ReconcileDuration records how long each reconcile takes.
	ReconcileDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "komposition_reconcile_duration_seconds",
			Help:    "Duration of reconcile operations in seconds.",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"result"},
	)

	// ReconcileErrors counts reconcile errors by type of error.
	ReconcileErrors = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "komposition_reconcile_errors_total",
			Help: "Total number of reconcile errors, partitioned by error type.",
		},
		[]string{"error_type", "template_name"},
	)

	// ResourcesAppliedTotal counts the number of resources applied
	// per reconcile operation.
	ResourcesAppliedTotal = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "komposition_resources_applied_total",
			Help:    "Number of resources applied per reconcile operation.",
			Buckets: []float64{1, 2, 5, 10, 25, 50, 100},
		},
		[]string{"template_name", "namespace"},
	)

	// TotalTemplates tracks the number of CompositionTemplates in the cluster.
	TotalTemplates = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "komposition_templates_managed_total",
			Help: "Total number of CompositionTemplates managed per namespace.",
		},
		[]string{"namespace"},
	)
)

func init() {
	metrics.Registry.MustRegister(
		ReconcileTotal,
		ReconcileDuration,
		ReconcileErrors,
		ResourcesAppliedTotal,
		TotalTemplates,
	)
}
