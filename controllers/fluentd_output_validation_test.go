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

package controllers

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	fluentdv1alpha1 "github.com/fluent/fluent-operator/v3/apis/fluentd/v1alpha1"
	"github.com/fluent/fluent-operator/v3/apis/fluentd/v1alpha1/plugins/output"
)

// elasticsearch_dynamic evaluates its placeholders as Ruby inside the shared Fluentd
// pod, so the CRD only accepts it in a cluster-scoped ClusterOutput.
var _ = Describe("Fluentd elasticsearchDynamic output validation", func() {
	dynamicOutputs := func() []output.Output {
		prefix := "logs-${tag_parts[1]}"
		return []output.Output{{
			ElasticsearchDynamic: &output.Elasticsearch{LogstashPrefix: &prefix},
		}}
	}

	It("rejects elasticsearchDynamic in a namespaced Output", func(ctx SpecContext) {
		o := &fluentdv1alpha1.Output{
			ObjectMeta: metav1.ObjectMeta{Name: "es-dynamic", Namespace: "default"},
			Spec:       fluentdv1alpha1.OutputSpec{Outputs: dynamicOutputs()},
		}
		err := k8sClient.Create(ctx, o)
		Expect(apierrors.IsInvalid(err)).To(BeTrue(), "expected an Invalid error, got %v", err)
		Expect(err.Error()).To(ContainSubstring("elasticsearchDynamic is only allowed in a ClusterOutput"))
	})

	It("accepts a namespaced Output without elasticsearchDynamic", func(ctx SpecContext) {
		prefix := "logs"
		o := &fluentdv1alpha1.Output{
			ObjectMeta: metav1.ObjectMeta{Name: "es-plain", Namespace: "default"},
			Spec: fluentdv1alpha1.OutputSpec{Outputs: []output.Output{{
				Elasticsearch: &output.Elasticsearch{LogstashPrefix: &prefix},
			}}},
		}
		Expect(k8sClient.Create(ctx, o)).To(Succeed())
		DeferCleanup(func(ctx SpecContext) {
			Expect(k8sClient.Delete(ctx, o)).To(Succeed())
		})
	})

	It("accepts elasticsearchDynamic in a ClusterOutput", func(ctx SpecContext) {
		o := &fluentdv1alpha1.ClusterOutput{
			ObjectMeta: metav1.ObjectMeta{Name: "es-dynamic"},
			Spec:       fluentdv1alpha1.ClusterOutputSpec{Outputs: dynamicOutputs()},
		}
		Expect(k8sClient.Create(ctx, o)).To(Succeed())
		DeferCleanup(func(ctx SpecContext) {
			Expect(k8sClient.Delete(ctx, o)).To(Succeed())
		})
	})
})
