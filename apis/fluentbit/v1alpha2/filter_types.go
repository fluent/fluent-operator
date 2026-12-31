/*
Copyright 2023.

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
	"sort"

	"github.com/fluent/fluent-operator/v3/apis/fluentbit/v1alpha2/plugins"
	"github.com/fluent/fluent-operator/v3/pkg/utils"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// EDIT THIS FILE!  THIS IS SCAFFOLDING FOR YOU TO OWN!
// NOTE: json tags are required.  Any new fields you add must have json tags for the fields to be serialized.

// +kubebuilder:object:root=true
// +kubebuilder:resource:shortName=fbf
// +genclient

// Filter is the Schema for namespace level filter API
type Filter struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	// +kubebuilder:validation:XValidation:rule="!has(self.afterNamespaceFilters) || !self.afterNamespaceFilters",message="afterNamespaceFilters only applies to ClusterFilters"
	Spec FilterSpec `json:"spec,omitempty"`
}

// +kubebuilder:object:root=true

// FilterList contains a list of Filters
type FilterList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []Filter `json:"items"`
}

type NSFilterByOrdinalAndName []Filter

func (a NSFilterByOrdinalAndName) Len() int      { return len(a) }
func (a NSFilterByOrdinalAndName) Swap(i, j int) { a[i], a[j] = a[j], a[i] }
func (a NSFilterByOrdinalAndName) Less(i, j int) bool {
	if a[i].Spec.Ordinal < a[j].Spec.Ordinal {
		return true
	} else if a[i].Spec.Ordinal == a[j].Spec.Ordinal {
		return a[i].Name < a[j].Name
	} else {
		return false
	}
}

func (list FilterList) Load(sl plugins.SecretLoader) (string, error) {
	var buf bytes.Buffer

	sort.Sort(NSFilterByOrdinalAndName(list.Items))

	for _, item := range list.Items {
		merge := func(p plugins.Plugin) error {
			if p == nil || reflect.ValueOf(p).IsNil() {
				return nil
			}

			if err := validateNoNewlines(map[string]string{
				"match":       item.Spec.Match,
				"match_regex": item.Spec.MatchRegex,
			}); err != nil {
				return err
			}

			buf.WriteString("[Filter]\n")
			if p.Name() != "" {
				fmt.Fprintf(&buf, "    Name    %s\n", p.Name())
			}
			if item.Spec.Match != "" {
				fmt.Fprintf(&buf, "    Match    %s\n", utils.GenerateNamespacedMatchExpr(item.Namespace, item.Spec.Match))
			}
			if item.Spec.MatchRegex != "" {
				fmt.Fprintf(&buf, "    Match_Regex    %s\n", utils.GenerateNamespacedMatchRegExpr(item.Namespace, item.Spec.MatchRegex))
			}

			var iface any = p
			if f, ok := iface.(plugins.Namespaceable); ok {
				f.MakeNamespaced(item.Namespace)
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
			// Namespacing edits the config in place, so work on a copy.
			elem.CustomPlugin = elem.CustomPlugin.DeepCopy()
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

func (list FilterList) LoadAsYaml(sl plugins.SecretLoader, depth int) (string, error) {
	var buf bytes.Buffer

	sort.Sort(NSFilterByOrdinalAndName(list.Items))
	padding := utils.YamlIndent(depth + 2)
	for _, item := range list.Items {
		merge := func(p plugins.Plugin) error {
			if p == nil || reflect.ValueOf(p).IsNil() || isUnnamedCustomPlugin(p) {
				return nil
			}

			if err := validateYamlNoNewlines(map[string]string{
				"match":       item.Spec.Match,
				"match_regex": item.Spec.MatchRegex,
			}); err != nil {
				return err
			}

			start := buf.Len()
			if p.Name() != "" {
				fmt.Fprintf(&buf, "%s- name: %s\n", utils.YamlIndent(depth+1), p.Name())
			}
			if item.Spec.Match != "" {
				fmt.Fprintf(&buf, "%smatch: \"%s\"\n", padding, utils.GenerateNamespacedMatchExpr(item.Namespace, item.Spec.Match))
			}
			if item.Spec.MatchRegex != "" {
				fmt.Fprintf(&buf, "%smatch_regex: %s\n", padding, utils.GenerateNamespacedMatchRegExprForYaml(item.Namespace, item.Spec.MatchRegex))
			}

			var iface any = p
			if f, ok := iface.(plugins.Namespaceable); ok {
				f.MakeNamespaced(item.Namespace)
			}

			kvs, err := p.Params(sl)
			if err != nil {
				return err
			}
			str, err := kvs.YamlString(depth + 2)
			if err != nil {
				return err
			}
			fields := string(buf.Bytes()[start:])
			buf.Truncate(start)
			buf.WriteString(joinPluginItem(p, fields, str))
			return nil
		}

		for _, elem := range item.Spec.FilterItems {
			// Namespacing edits the config in place, so work on a copy.
			elem.CustomPlugin = elem.CustomPlugin.DeepCopy()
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
