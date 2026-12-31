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

package v1alpha2

import (
	"bytes"
	"fmt"
	"reflect"
	"regexp"
	"sort"
	"strings"

	"github.com/fluent/fluent-operator/v3/apis/fluentbit/v1alpha2/plugins"
	"github.com/fluent/fluent-operator/v3/apis/fluentbit/v1alpha2/plugins/custom"
	"github.com/fluent/fluent-operator/v3/apis/fluentbit/v1alpha2/plugins/filter"
	"github.com/fluent/fluent-operator/v3/pkg/utils"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// EDIT THIS FILE!  THIS IS SCAFFOLDING FOR YOU TO OWN!
// NOTE: json tags are required.  Any new fields you add must have json tags for the fields to be serialized.

// FilterSpec defines the desired state of ClusterFilter
type FilterSpec struct {
	// A pattern to match against the tags of incoming records.
	// It's case-sensitive and support the star (*) character as a wildcard.
	Match string `json:"match,omitempty"`
	// A regular expression to match against the tags of incoming records.
	// Use this option if you want to use the full regex syntax.
	MatchRegex string `json:"matchRegex,omitempty"`
	// +kubebuilder:validation:Enum:=off;error;warning;info;debug;trace
	LogLevel string `json:"logLevel,omitempty"`
	// A set of filter plugins in order.
	FilterItems []FilterItem `json:"filters,omitempty"`
	// An ordinal to influence filter ordering. ClusterFilters are ordered within their group, the ones that run before the namespaced Filters and the ones that run after them
	Ordinal int32 `json:"ordinal,omitempty"`
	// AfterNamespaceFilters places a ClusterFilter after the namespaced Filters in the pipeline,
	// so it processes records after they have been through them. ClusterFilters run before the
	// namespaced Filters by default. Only applies to ClusterFilters, a namespaced Filter that sets it is rejected.
	AfterNamespaceFilters bool `json:"afterNamespaceFilters,omitempty"`
}

type FilterItem struct {
	// Grep defines Grep Filter configuration.
	Grep *filter.Grep `json:"grep,omitempty"`
	// RecordModifier defines Record Modifier Filter configuration.
	RecordModifier *filter.RecordModifier `json:"recordModifier,omitempty"`
	// Kubernetes defines Kubernetes Filter configuration.
	Kubernetes *filter.Kubernetes `json:"kubernetes,omitempty"`
	// Modify defines Modify Filter configuration.
	Modify *filter.Modify `json:"modify,omitempty"`
	// Nest defines Nest Filter configuration.
	Nest *filter.Nest `json:"nest,omitempty"`
	// Parser defines Parser Filter configuration.
	Parser *filter.Parser `json:"parser,omitempty"`
	// Lua defines Lua Filter configuration.
	Lua *filter.Lua `json:"lua,omitempty"`
	// Throttle defines a Throttle configuration.
	Throttle *filter.Throttle `json:"throttle,omitempty"`
	// RewriteTag defines a RewriteTag configuration.
	RewriteTag *filter.RewriteTag `json:"rewriteTag,omitempty"`
	// Aws defines a Aws configuration.
	AWS *filter.AWS `json:"aws,omitempty"`
	// Multiline defines a Multiline configuration.
	Multiline *filter.Multiline `json:"multiline,omitempty"`
	// LogToMetrics defines a Log to Metrics Filter configuration.
	LogToMetrics *filter.LogToMetrics `json:"logToMetrics,omitempty"`
	// Wasm defines a Wasm configuration.
	Wasm *filter.Wasm `json:"wasm,omitempty"`
	// Sysinfo defines a Sysinfo Filter configuration.
	Sysinfo *filter.Sysinfo `json:"sysinfo,omitempty"`
	// TypeConverter defines a Type Converter Filter configuration.
	TypeConverter *filter.TypeConverter `json:"typeConverter,omitempty"`
	// GeoIP2 defines a GeoIP2 Filter configuration.
	GeoIP2 *filter.GeoIP2 `json:"geoip2,omitempty"`
	// CustomPlugin defines a Custom plugin configuration.
	CustomPlugin *custom.CustomPlugin `json:"customPlugin,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:resource:shortName=cfbf,scope=Cluster
// +genclient
// +genclient:nonNamespaced

// ClusterFilter defines a cluster-level Filter configuration.
type ClusterFilter struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	// Specification of desired Filter configuration.
	Spec FilterSpec `json:"spec,omitempty"`
}

// +kubebuilder:object:root=true

// ClusterFilterList contains a list of ClusterFilter
type ClusterFilterList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []ClusterFilter `json:"items"`
}

// +kubebuilder:object:generate:=false

// FilterByOrdinalAndName implements sort.Interface for []ClusterFilter based on the Ordinal and Name field.
type FilterByOrdinalAndName []ClusterFilter

func (a FilterByOrdinalAndName) Len() int      { return len(a) }
func (a FilterByOrdinalAndName) Swap(i, j int) { a[i], a[j] = a[j], a[i] }
func (a FilterByOrdinalAndName) Less(i, j int) bool {
	if a[i].Spec.Ordinal < a[j].Spec.Ordinal {
		return true
	} else if a[i].Spec.Ordinal == a[j].Spec.Ordinal {
		return a[i].Name < a[j].Name
	} else {
		return false
	}
}

func (list ClusterFilterList) Load(sl plugins.SecretLoader) (string, error) {
	var buf bytes.Buffer

	sort.Sort(FilterByOrdinalAndName(list.Items))

	for _, item := range list.Items {
		merge := func(p plugins.Plugin) error {
			if p == nil || reflect.ValueOf(p).IsNil() {
				return nil
			}

			if err := validateNoNewlines(map[string]string{
				"log_level":   item.Spec.LogLevel,
				"match":       item.Spec.Match,
				"match_regex": item.Spec.MatchRegex,
			}); err != nil {
				return err
			}

			buf.WriteString("[Filter]\n")
			if p.Name() != "" {
				fmt.Fprintf(&buf, "    Name    %s\n", p.Name())
			}
			if item.Spec.LogLevel != "" {
				fmt.Fprintf(&buf, "    Log_Level    %s\n", item.Spec.LogLevel)
			}
			if item.Spec.Match != "" {
				fmt.Fprintf(&buf, "    Match    %s\n", item.Spec.Match)
			}
			if item.Spec.MatchRegex != "" {
				fmt.Fprintf(&buf, "    Match_Regex    %s\n", item.Spec.MatchRegex)
			}
			kvs, err := p.Params(sl)
			if err != nil {
				return err
			}
			str, err := kvs.String()
			if err != nil {
				return err
			}
			buf.WriteString(str)
			return nil
		}

		for _, elem := range item.Spec.FilterItems {
			for _, field := range reflect.ValueOf(elem).Fields() {
				p, _ := field.Interface().(plugins.Plugin)
				if err := merge(p); err != nil {
					return "", err
				}
			}
		}
	}

	return buf.String(), nil
}

// splitByNamespaceFilters splits the list into the ClusterFilters that run before the namespaced
// Filters and those that run after them (see FilterSpec.AfterNamespaceFilters).
func (list ClusterFilterList) splitByNamespaceFilters() (before, after ClusterFilterList) {
	for _, item := range list.Items {
		if item.Spec.AfterNamespaceFilters {
			after.Items = append(after.Items, matchNamespacedTags(item))
		} else {
			before.Items = append(before.Items, item)
		}
	}
	return before, after
}

// namespacedTagPrefix matches the "<md5(namespace)>." prefix that the namespace routing rewrite_tag
// filter adds to the tags of records that go through namespaced Filters.
const namespacedTagPrefix = `(?:[0-9a-f]{32}\.)?`

// matchNamespacedTags returns a copy of a ClusterFilter that runs after the namespaced Filters, with
// its match changed so that it also matches the re-tagged records. Without this a ClusterFilter
// matching kube.* would never see the records that went through namespaced Filters, because they are
// tagged <md5(namespace)>.kube.* by then.
func matchNamespacedTags(item ClusterFilter) ClusterFilter {
	out := *item.DeepCopy()
	switch {
	case out.Spec.MatchRegex != "":
		// An unanchored regex already matches the prefixed tag, only one anchored at the start needs it.
		if rest, ok := strings.CutPrefix(out.Spec.MatchRegex, "^"); ok {
			out.Spec.MatchRegex = "^" + namespacedTagPrefix + rest
		}
	case out.Spec.Match != "" && out.Spec.Match != "*":
		out.Spec.MatchRegex = "^" + namespacedTagPrefix + wildcardToRegex(out.Spec.Match) + "$"
		out.Spec.Match = ""
	}
	return out
}

// wildcardToRegex converts a Fluent Bit Match pattern, where "*" matches any sequence of characters,
// to the equivalent regular expression.
func wildcardToRegex(match string) string {
	return strings.ReplaceAll(regexp.QuoteMeta(match), `\*`, ".*")
}

func (list ClusterFilterList) LoadAsYaml(sl plugins.SecretLoader, depth int) (string, error) {
	if len(list.Items) == 0 {
		return "", nil
	}
	items, err := list.loadYamlItems(sl, depth)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%sfilters:\n", utils.YamlIndent(depth)) + items, nil
}

// loadYamlItems renders the filters as YAML list items, without the "filters:" header.
func (list ClusterFilterList) loadYamlItems(sl plugins.SecretLoader, depth int) (string, error) {
	var buf bytes.Buffer

	sort.Sort(FilterByOrdinalAndName(list.Items))
	padding := utils.YamlIndent(depth + 2)

	for _, item := range list.Items {
		merge := func(p plugins.Plugin) error {
			if p == nil || reflect.ValueOf(p).IsNil() {
				return nil
			}

			if err := validateYamlNoNewlines(map[string]string{
				"log_level":   item.Spec.LogLevel,
				"match":       item.Spec.Match,
				"match_regex": item.Spec.MatchRegex,
			}); err != nil {
				return err
			}

			if p.Name() != "" {
				fmt.Fprintf(&buf, "%s- name: %s\n", utils.YamlIndent(depth+1), p.Name())
			}
			if item.Spec.LogLevel != "" {
				fmt.Fprintf(&buf, "%slog_level: %s\n", padding, item.Spec.LogLevel)
			}
			if item.Spec.Match != "" {
				fmt.Fprintf(&buf, "%smatch: \"%s\"\n", padding, item.Spec.Match)
			}
			if item.Spec.MatchRegex != "" {
				fmt.Fprintf(&buf, "%smatch_regex: %s\n", padding, item.Spec.MatchRegex)
			}
			kvs, err := p.Params(sl)
			if err != nil {
				return err
			}
			str, err := kvs.YamlString(depth + 2)
			if err != nil {
				return err
			}
			buf.WriteString(str)
			return nil
		}

		for _, elem := range item.Spec.FilterItems {
			for _, field := range reflect.ValueOf(elem).Fields() {
				p, _ := field.Interface().(plugins.Plugin)
				if err := merge(p); err != nil {
					return "", err
				}
			}
		}
	}

	return buf.String(), nil
}
