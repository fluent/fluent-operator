package v1alpha2

import (
	"crypto/md5"
	"fmt"
	"testing"

	. "github.com/onsi/gomega"
	"sigs.k8s.io/yaml"

	"github.com/fluent/fluent-operator/v3/apis/fluentbit/v1alpha2/plugins"
	"github.com/fluent/fluent-operator/v3/apis/fluentbit/v1alpha2/plugins/custom"
	"github.com/fluent/fluent-operator/v3/apis/fluentbit/v1alpha2/plugins/filter"
	"github.com/fluent/fluent-operator/v3/apis/fluentbit/v1alpha2/plugins/output"
)

const matchRegexNamespace = "team-a"

type matchRegexRenderer struct {
	name          string
	classic, yaml func() (string, error)
}

// matchRegexRenderers returns an Output and a Filter that can be rendered repeatedly.
func matchRegexRenderers(matchRegex string, customPlugin *custom.CustomPlugin) []matchRegexRenderer {
	sl := plugins.NewSecretLoader(nil, matchRegexNamespace)

	out := Output{Name: "o", Namespace: matchRegexNamespace, Spec: OutputSpec{MatchRegex: matchRegex}}
	item := FilterItem{}
	if customPlugin != nil {
		out.Spec.CustomPlugin = customPlugin.DeepCopy()
		item.CustomPlugin = customPlugin.DeepCopy()
	} else {
		out.Spec.Stdout = &output.Stdout{}
		item.Grep = &filter.Grep{Regex: "log ."}
	}
	fil := Filter{Name: "f", Namespace: matchRegexNamespace, Spec: FilterSpec{
		MatchRegex: matchRegex, FilterItems: []FilterItem{item},
	}}
	outputs, filters := OutputList{Items: []Output{out}}, FilterList{Items: []Filter{fil}}

	return []matchRegexRenderer{
		{
			"Output",
			func() (string, error) { return outputs.Load(sl) },
			func() (string, error) { return outputs.LoadAsYaml(sl, 0) },
		},
		{
			"Filter",
			func() (string, error) { return filters.Load(sl) },
			func() (string, error) { return filters.LoadAsYaml(sl, 0) },
		},
	}
}

// parsedMatchRegex reads match_regex back with a YAML parser.
func parsedMatchRegex(g Gomega, rendered string) string {
	var items []map[string]any
	g.Expect(yaml.Unmarshal([]byte(rendered), &items)).To(Succeed(), rendered)
	g.Expect(items).To(HaveLen(1))
	value, _ := items[0]["match_regex"].(string)
	return value
}

func TestNamespacedMatchRegexRendering(t *testing.T) {
	hash := fmt.Sprintf("%x", md5.Sum([]byte(matchRegexNamespace)))
	prefix, guard := `^`+hash+`\.`, `^(?=`+hash+`)(?:`

	tests := []struct{ name, in, classic, yaml string }{
		{"no alternation", `kube\..*`, prefix + `kube\..*`, prefix + `kube\..*`},
		{"alternation", `x|.*`, guard + prefix + `x|.*)`, guard + prefix + `x|.*)`},
		{"unbalanced", `x)|(.*`, prefix + `(?!)`, prefix + `(?!)`},
		// An unquoted YAML value ends at a blank followed by '#'.
		{"hash", `x|.* #note`, guard + prefix + `x|.* #note)`, guard + prefix + `x|.*)`},
		{"hash after tab", "x|.*\t#note", guard + prefix + "x|.*\t#note)", guard + prefix + `x|.*)`},
		{"hash without blank", `x|.*#note`, guard + prefix + `x|.*#note)`, guard + prefix + `x|.*#note)`},
		{"hash before alternation", `x #a|b`, guard + prefix + `x #a|b)`, prefix + `x`},
		{"hash in group", `(a|b #)`, guard + prefix + `(a|b #))`, prefix + `(?!)`},
		{"paren after hash", `x|(y #)|(.*`, prefix + `(?!)`, prefix + `(?!)`},
	}
	for _, tt := range tests {
		for _, r := range matchRegexRenderers(tt.in, nil) {
			t.Run(r.name+"/"+tt.name, func(t *testing.T) {
				g := NewWithT(t)
				classic, err := r.classic()
				g.Expect(err).NotTo(HaveOccurred())
				g.Expect(classic).To(ContainSubstring("    Match_Regex    " + tt.classic + "\n"))

				rendered, err := r.yaml()
				g.Expect(err).NotTo(HaveOccurred())
				g.Expect(parsedMatchRegex(g, rendered)).To(Equal(tt.yaml))
			})
		}
	}
}

func TestNamespacedCustomPluginMatchRegexRendering(t *testing.T) {
	hash := fmt.Sprintf("%x", md5.Sum([]byte(matchRegexNamespace)))
	prefix, guard := `^`+hash+`\.`, `^(?=`+hash+`)(?:`

	tests := []struct{ name, in, classic, yaml string }{
		{"no alternation", `kube\..*`, prefix + `kube\..*`, hash + `.kube\..*`},
		{"anchored", `^kube`, prefix + `kube`, hash + `.^kube`},
		{"alternation", `x|.*`, guard + prefix + `x|.*)`, guard + hash + `.x|.*)`},
		{
			"already prefixed", hash + `\.x|.*`,
			guard + prefix + hash + `\.x|.*)`, guard + hash + `\.x|.*)`,
		},
		{"unbalanced", `x)|(.*`, prefix + `(?!)`, prefix + `(?!)`},
	}
	for _, tt := range tests {
		plugin := &custom.CustomPlugin{Config: "Name stdout\nMatch_Regex " + tt.in}
		yamlPlugin := &custom.CustomPlugin{YamlConfig: &plugins.Config{Data: map[string]any{
			"name": "stdout", "match_regex": tt.in,
		}}}
		classicRenderers, yamlRenderers := matchRegexRenderers("", plugin), matchRegexRenderers("", yamlPlugin)
		for i, r := range classicRenderers {
			t.Run(r.name+"/"+tt.name, func(t *testing.T) {
				g := NewWithT(t)
				// Rendering must not change the object, so a second render gives the same result.
				for range 2 {
					classic, err := r.classic()
					g.Expect(err).NotTo(HaveOccurred())
					g.Expect(classic).To(ContainSubstring("    Match_Regex " + tt.classic + "\n"))

					rendered, err := yamlRenderers[i].yaml()
					g.Expect(err).NotTo(HaveOccurred())
					g.Expect(parsedMatchRegex(g, rendered)).To(Equal(tt.yaml))
				}
			})
		}
	}
}
