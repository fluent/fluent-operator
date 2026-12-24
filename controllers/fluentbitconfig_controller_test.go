/*
Copyright 2021.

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
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/fluent/fluent-operator/v3/apis/fluentbit/v1alpha2/plugins/input"
	corev1 "k8s.io/api/core/v1"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/yaml"

	fluentbitv1alpha2 "github.com/fluent/fluent-operator/v3/apis/fluentbit/v1alpha2"
)

// TestGenerateRewriteTagConfigYaml reproduces
// https://github.com/fluent/fluent-operator/issues/1689: when
// spec.configFileFormat is "yaml", the auto-generated rewrite_tag filter for
// namespaced FluentBitConfig resources must be rendered as YAML, not as a
// classic TOML snippet spliced into the YAML document.
func TestGenerateRewriteTagConfigYaml(t *testing.T) {
	r := &FluentBitConfigReconciler{}
	cfg := fluentbitv1alpha2.FluentBitConfig{
		Namespace: "foobar",
	}
	inputs := fluentbitv1alpha2.ClusterInputList{
		Items: []fluentbitv1alpha2.ClusterInput{
			{
				Spec: fluentbitv1alpha2.InputSpec{
					Tail: &input.Tail{
						Tag:  "kube.*",
						Path: "/var/log/containers/*.log",
					},
				},
			},
		},
	}

	yamlFormat := configFileFormatYaml
	out, err := r.generateRewriteTagConfig(cfg, inputs, &yamlFormat, nil)
	if err != nil {
		t.Fatalf("generateRewriteTagConfig returned error: %v", err)
	}

	if strings.Contains(out, "[Filter]") {
		t.Fatalf("expected YAML output, got classic TOML snippet:\n%s", out)
	}

	// The generated snippet is a headerless "filters:" list item, meant to
	// be merged into the single "pipeline.filters" section alongside
	// cluster/namespaced filters by RenderMainConfigInYaml. It must not
	// carry its own "filters:" header, or the merged config would end up
	// with a duplicate, invalid "filters:" key (see
	// https://github.com/fluent/fluent-operator/pull/2019#pullrequestreview-4856326368).
	if strings.Contains(out, "filters:") {
		t.Fatalf("expected a headerless filter list item, got a \"filters:\" header:\n%s", out)
	}

	// Wrapping it in a "filters:" key must still parse as valid YAML and
	// contain the rewrite_tag entry.
	wrapped := "filters:\n" + out
	var parsed map[string]any
	if err := yaml.Unmarshal([]byte(wrapped), &parsed); err != nil {
		t.Fatalf("generated rewrite_tag config is not valid YAML: %v\n%s", err, wrapped)
	}
	if _, ok := parsed["filters"]; !ok {
		t.Fatalf("expected a top-level \"filters\" key once wrapped, got:\n%s", wrapped)
	}

	if !strings.Contains(out, "name: rewrite_tag") {
		t.Fatalf("expected a rewrite_tag filter entry, got:\n%s", out)
	}

	if !strings.Contains(out, "alias: namespace-routing-foobar") {
		t.Fatalf("expected alias for namespace foobar, got:\n%s", out)
	}

	// classic (default) format must remain unchanged (TOML).
	classicOut, err := r.generateRewriteTagConfig(cfg, inputs, nil, nil)
	if err != nil {
		t.Fatalf("generateRewriteTagConfig returned error: %v", err)
	}
	if !strings.Contains(classicOut, "[Filter]") || !strings.Contains(classicOut, "Name    rewrite_tag") {
		t.Fatalf("expected classic TOML output, got:\n%s", classicOut)
	}
}

// TestGenerateRewriteTagConfigAliasClassic verifies that the auto-generated
// rewrite_tag filter includes a meaningful Alias derived from the
// FluentBitConfig namespace in classic (INI) output format.
// YAML-format alias coverage lives in TestGenerateRewriteTagConfigYaml.
func TestGenerateRewriteTagConfigAliasClassic(t *testing.T) {
	r := &FluentBitConfigReconciler{}
	cfg := fluentbitv1alpha2.FluentBitConfig{
		Namespace: "my-app",
	}
	inputs := fluentbitv1alpha2.ClusterInputList{
		Items: []fluentbitv1alpha2.ClusterInput{
			{
				Spec: fluentbitv1alpha2.InputSpec{
					Tail: &input.Tail{
						Tag:  "kube.*",
						Path: "/var/log/containers/*.log",
					},
				},
			},
		},
	}

	classicOut, err := r.generateRewriteTagConfig(cfg, inputs, nil, nil)
	if err != nil {
		t.Fatalf("generateRewriteTagConfig (classic) returned error: %v", err)
	}
	if !strings.Contains(classicOut, "Alias    namespace-routing-my-app") {
		t.Fatalf("expected Alias in classic output, got:\n%s", classicOut)
	}
}

// TestGenerateRewriteTagConfigRuleKey verifies that service.emitterRuleKey, from
// the FluentBitConfig or else the ClusterFluentBitConfig, replaces the record
// accessor the namespace routing rule matches against.
func TestGenerateRewriteTagConfigRuleKey(t *testing.T) {
	r := &FluentBitConfigReconciler{}
	inputs := fluentbitv1alpha2.ClusterInputList{
		Items: []fluentbitv1alpha2.ClusterInput{
			{
				Spec: fluentbitv1alpha2.InputSpec{
					Tail: &input.Tail{
						Tag:  "kube.*",
						Path: "/var/log/containers/*.log",
					},
				},
			},
		},
	}

	for _, tc := range []struct {
		name           string
		service        *fluentbitv1alpha2.Service
		clusterService *fluentbitv1alpha2.Service
		wantKey        string
	}{
		{name: "default", wantKey: "$kubernetes['namespace_name']"},
		{name: "service without a key", service: &fluentbitv1alpha2.Service{}, wantKey: "$kubernetes['namespace_name']"},
		{
			name:    "flattened key",
			service: &fluentbitv1alpha2.Service{EmitterRuleKey: "$kubernetes_namespace_name"},
			wantKey: "$kubernetes_namespace_name",
		},
		{
			name:    "key without the leading $",
			service: &fluentbitv1alpha2.Service{EmitterRuleKey: "kubernetes_namespace_name"},
			wantKey: "$kubernetes_namespace_name",
		},
		{
			name:           "falls back to the cluster config",
			service:        &fluentbitv1alpha2.Service{},
			clusterService: &fluentbitv1alpha2.Service{EmitterRuleKey: "$kubernetes_namespace_name"},
			wantKey:        "$kubernetes_namespace_name",
		},
		{
			name:           "namespaced config wins over the cluster config",
			service:        &fluentbitv1alpha2.Service{EmitterRuleKey: "$k8s_ns"},
			clusterService: &fluentbitv1alpha2.Service{EmitterRuleKey: "$kubernetes_namespace_name"},
			wantKey:        "$k8s_ns",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := fluentbitv1alpha2.FluentBitConfig{
				Namespace: "test",
				Spec:      fluentbitv1alpha2.NamespacedFluentBitCfgSpec{Service: tc.service},
			}
			out, err := r.generateRewriteTagConfig(cfg, inputs, nil, tc.clusterService)
			if err != nil {
				t.Fatalf("generateRewriteTagConfig returned error: %v", err)
			}
			want := "Rule    " + tc.wantKey + " ^(test)$ 098f6bcd4621d373cade4e832627b4f6.$TAG false"
			if !strings.Contains(out, want) {
				t.Fatalf("expected %q, got:\n%s", want, out)
			}
		})
	}
}

// TestNamespaceRoutingInEveryFluentBitConfig verifies that each rendered config gets the generated
// rewrite_tag filter, once per namespace, however many FluentBits select that namespace.
func TestNamespaceRoutingInEveryFluentBitConfig(t *testing.T) {
	const operatorNamespace = "fluent"
	t.Setenv("NAMESPACE", operatorNamespace)

	for _, tc := range []struct {
		name    string
		configs []string // the ClusterFluentBitConfig of each FluentBit
	}{
		{name: "two FluentBits with their own config", configs: []string{"config-a", "config-b"}},
		{name: "two FluentBits sharing a config", configs: []string{"config-a", "config-a"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			objs := []client.Object{
				&fluentbitv1alpha2.ClusterInput{
					Name: "tail",
					Spec: fluentbitv1alpha2.InputSpec{
						Tail: &input.Tail{Tag: "kube.*", Path: "/var/log/containers/*.log"},
					},
				},
				// Two FluentBitConfigs in one namespace still need only one filter.
				&fluentbitv1alpha2.FluentBitConfig{Name: "tenant-1", Namespace: "tenant"},
				&fluentbitv1alpha2.FluentBitConfig{Name: "tenant-2", Namespace: "tenant"},
			}
			for i, config := range tc.configs {
				objs = append(objs, &fluentbitv1alpha2.FluentBit{
					Name: fmt.Sprintf("fluent-bit-%d", i), Namespace: operatorNamespace,
					Spec: fluentbitv1alpha2.FluentBitSpec{FluentBitConfigName: config},
				})
			}
			for _, config := range slices.Compact(slices.Clone(tc.configs)) {
				objs = append(objs, &fluentbitv1alpha2.ClusterFluentBitConfig{Name: config})
			}

			s := newConfigTestScheme(t)
			cli := fake.NewClientBuilder().WithScheme(s).WithObjects(objs...).Build()
			r := &FluentBitConfigReconciler{Client: cli, Log: logf.Log, Scheme: s}
			if _, err := r.Reconcile(context.Background(), ctrl.Request{}); err != nil {
				t.Fatalf("Reconcile returned error: %v", err)
			}

			for _, config := range tc.configs {
				var sec corev1.Secret
				key := client.ObjectKey{Namespace: operatorNamespace, Name: config}
				if err := cli.Get(context.Background(), key, &sec); err != nil {
					t.Fatalf("expected the rendered configuration Secret %s, got: %v", key, err)
				}
				mainCfg := string(sec.Data["fluent-bit.conf"])
				if n := strings.Count(mainCfg, "Alias    namespace-routing-tenant"); n != 1 {
					t.Errorf("expected 1 rewrite_tag filter for the namespace in %s, got %d:\n%s", config, n, mainCfg)
				}
			}
		})
	}
}
