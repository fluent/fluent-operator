package v1alpha2

import (
	"crypto/md5"
	"fmt"
	"testing"

	"github.com/fluent/fluent-operator/v3/apis/fluentbit/v1alpha2/plugins"
	"github.com/fluent/fluent-operator/v3/apis/fluentbit/v1alpha2/plugins/custom"
	"github.com/fluent/fluent-operator/v3/apis/fluentbit/v1alpha2/plugins/input"
	"github.com/fluent/fluent-operator/v3/apis/fluentbit/v1alpha2/plugins/output"
	. "github.com/onsi/gomega"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/yaml"
)

func namespacedCustomPlugin(plugin *custom.CustomPlugin, match, alias string) (OutputList, FilterList) {
	meta := metav1.ObjectMeta{Name: "b", Namespace: "team-a"}
	first := metav1.ObjectMeta{Name: "a", Namespace: "team-a"}
	return OutputList{Items: []Output{
		{ObjectMeta: first, Spec: OutputSpec{Match: "first", Stdout: &output.Stdout{}}},
		{ObjectMeta: meta, Spec: OutputSpec{Match: match, Alias: alias, CustomPlugin: plugin}},
	}}, FilterList{Items: []Filter{
		{ObjectMeta: meta, Spec: FilterSpec{Match: match, FilterItems: []FilterItem{{CustomPlugin: plugin}}}},
	}}
}

// Every custom plugin starts its own list item, so it cannot change the plugin before it.
func TestNamespacedCustomPluginYamlItem(t *testing.T) {
	hash := fmt.Sprintf("%x", md5.Sum([]byte("team-a")))
	first := "    - name: stdout\n      match: \"" + hash + ".first\"\n"
	sl := plugins.SecretLoader{}

	for name, tc := range map[string]struct {
		plugin custom.CustomPlugin
		want   string // empty if the plugin is left out
	}{
		"name": {custom.CustomPlugin{YamlConfig: &plugins.Config{Data: map[string]any{"name": "null", "host": "h"}}},
			"    - name: \"null\"\n      match: \"" + hash + ".x\"\n%s      host: h\n"},
		"Name": {custom.CustomPlugin{YamlConfig: &plugins.Config{Data: map[string]any{"Name": "http", "host": "h"}}},
			"    - name: http\n      match: \"" + hash + ".x\"\n%s      host: h\n"},
		"no name":      {custom.CustomPlugin{YamlConfig: &plugins.Config{Data: map[string]any{"host": "h"}}}, ""},
		"empty name":   {custom.CustomPlugin{YamlConfig: &plugins.Config{Data: map[string]any{"name": " ", "host": "h"}}}, ""},
		"list name":    {custom.CustomPlugin{YamlConfig: &plugins.Config{Data: map[string]any{"name": []any{"a"}}}}, ""},
		"merged name":  {custom.CustomPlugin{YamlConfig: &plugins.Config{Data: map[string]any{"<<": map[string]any{"name": "a"}}}}, ""},
		"no body":      {custom.CustomPlugin{}, ""},
		"classic body": {custom.CustomPlugin{Config: "Name stdout"}, ""},
	} {
		t.Run(name, func(t *testing.T) {
			g := NewWithT(t)
			outputs, filters := namespacedCustomPlugin(&tc.plugin, "x", "z")
			wantOut, wantFilter := "", ""
			if tc.want != "" {
				wantOut, wantFilter = fmt.Sprintf(tc.want, "      alias: z\n"), fmt.Sprintf(tc.want, "")
			}
			for range 2 {
				got, err := outputs.LoadAsYaml(sl, 1)
				g.Expect(err).NotTo(HaveOccurred())
				g.Expect(got).To(Equal(first + wantOut))
				got, err = filters.LoadAsYaml(sl, 1)
				g.Expect(err).NotTo(HaveOccurred())
				g.Expect(got).To(Equal(wantFilter))
			}
			g.Expect(outputs.Items[1].HasUnnamedCustomPlugin()).To(Equal(tc.want == ""))
			g.Expect(filters.Items[0].HasUnnamedCustomPlugin()).To(Equal(tc.want == ""))
			g.Expect(outputs.Items[0].HasUnnamedCustomPlugin()).To(BeFalse())
		})
	}
}

func TestNamespacedPluginsRejectNUL(t *testing.T) {
	sl := plugins.SecretLoader{}
	for name, plugin := range map[string]*custom.CustomPlugin{
		"classic value": {Config: "Name stdout\nWorkers 1\x00"},
		"classic match": {Config: "Name stdout\nmatch a\x00\n|.*"},
	} {
		t.Run(name, func(t *testing.T) {
			g := NewWithT(t)
			outputs, filters := namespacedCustomPlugin(plugin, "x", "z")
			_, err := outputs.Load(sl)
			g.Expect(err).To(HaveOccurred())
			_, err = filters.Load(sl)
			g.Expect(err).To(HaveOccurred())
		})
	}
	for name, data := range map[string]map[string]any{
		"yaml key":     {"name": "stdout", "match\x00x": "*"},
		"yaml value":   {"name": "stdout", "host": "a\x00"},
		"yaml in list": {"name": "stdout", "x": []any{map[string]any{"y": "a\x00"}}},
	} {
		t.Run(name, func(t *testing.T) {
			g := NewWithT(t)
			outputs, filters := namespacedCustomPlugin(
				&custom.CustomPlugin{YamlConfig: &plugins.Config{Data: data}}, "x", "z")
			_, err := outputs.LoadAsYaml(sl, 1)
			g.Expect(err).To(HaveOccurred())
			_, err = filters.LoadAsYaml(sl, 1)
			g.Expect(err).To(HaveOccurred())
		})
	}
	t.Run("alias", func(t *testing.T) {
		g := NewWithT(t)
		outputs, _ := namespacedCustomPlugin(nil, "", "")
		outputs.Items[0].Spec.Alias = "a\x00"
		_, err := outputs.Load(sl)
		g.Expect(err).To(HaveOccurred())
	})
}

// Leaving out the only namespaced plugin must not leave an empty section behind.
func TestUnnamedCustomPluginLeavesNoEmptySection(t *testing.T) {
	g := NewWithT(t)
	outputs, filters := namespacedCustomPlugin(
		&custom.CustomPlugin{YamlConfig: &plugins.Config{Data: map[string]any{"host": "h"}}}, "x", "")
	outputs.Items = outputs.Items[1:]
	inputs := ClusterInputList{Items: []ClusterInput{{Spec: InputSpec{Dummy: &input.Dummy{Tag: "a"}}}}}
	got, err := ClusterFluentBitConfig{}.RenderMainConfigInYaml(plugins.SecretLoader{}, inputs,
		ClusterFilterList{}, ClusterOutputList{}, []FilterList{filters}, []OutputList{outputs}, nil)
	g.Expect(err).NotTo(HaveOccurred())
	g.Expect(got).NotTo(ContainSubstring("filters:"))
	g.Expect(got).To(HaveSuffix("  outputs:\n    - name: null\n      match: \"*\"\n"))
}

// Line breaks in a yamlConfig are escaped when it is written, so they stay inside the value.
func TestCustomPluginYamlEscapesLineBreaks(t *testing.T) {
	for _, c := range []string{"\n", "\r", "\u0085", "\u2028", "\u2029"} {
		t.Run(fmt.Sprintf("%q", c), func(t *testing.T) {
			g := NewWithT(t)
			plugin := &custom.CustomPlugin{YamlConfig: &plugins.Config{
				Data: map[string]any{"name": "file", "file": "a" + c + "    - name: injected"}}}
			outputs, _ := namespacedCustomPlugin(plugin, "x", "")
			outputs.Items = outputs.Items[1:]
			got, err := outputs.LoadAsYaml(plugins.SecretLoader{}, 1)
			g.Expect(err).NotTo(HaveOccurred())
			if c != "\n" { // written as an indented block
				g.Expect(got).NotTo(ContainSubstring(c))
			}
			var items []map[string]any
			g.Expect(yaml.Unmarshal([]byte(got), &items)).To(Succeed())
			g.Expect(items).To(HaveLen(1))
			g.Expect(items[0]["name"]).To(Equal("file"))
		})
	}
}

// The value of the first key may span several lines.
func TestCustomPluginYamlMultiLineFirstValue(t *testing.T) {
	for name, value := range map[string]any{
		"text": "x\ny\n", "list": []any{"x", "y"}, "map": map[string]any{"x": "y"}, "maps": []any{map[string]any{"name": "x"}},
	} {
		t.Run(name, func(t *testing.T) {
			g := NewWithT(t)
			plugin := &custom.CustomPlugin{YamlConfig: &plugins.Config{
				Data: map[string]any{"a": value, "b": "c", "name": "file", "z": "z"}}}
			outputs, _ := namespacedCustomPlugin(plugin, "x", "")
			outputs.Items = outputs.Items[1:]
			got, err := outputs.LoadAsYaml(plugins.SecretLoader{}, 1)
			g.Expect(err).NotTo(HaveOccurred())
			var items []map[string]any
			g.Expect(yaml.Unmarshal([]byte(got), &items)).To(Succeed(), got)
			g.Expect(items).To(HaveLen(1))
			delete(items[0], "match")
			g.Expect(items[0]).To(Equal(map[string]any{"a": value, "b": "c", "name": "file", "z": "z"}))
		})
	}
}
