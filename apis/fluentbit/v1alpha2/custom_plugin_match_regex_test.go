package v1alpha2

import (
	"crypto/md5"
	"fmt"
	"testing"

	"github.com/fluent/fluent-operator/v3/apis/fluentbit/v1alpha2/plugins"
	"github.com/fluent/fluent-operator/v3/apis/fluentbit/v1alpha2/plugins/custom"
	. "github.com/onsi/gomega"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// Alternation is scoped in every spelling of match_regex, including merged maps.
func TestNamespacedCustomPluginMatchRegexAlternation(t *testing.T) {
	hash := fmt.Sprintf("%x", md5.Sum([]byte("team-a")))
	scoped := fmt.Sprintf(`^(?=%s)(?:^%s\.x|.*)`, hash, hash)
	scopedPlain := fmt.Sprintf(`^(?=%s)(?:%s.x|.*)`, hash, hash)
	sl := plugins.SecretLoader{}

	for _, key := range []string{"Match_Regex", "match_regex", "MATCH_REGEX"} {
		t.Run("classic "+key, func(t *testing.T) {
			g := NewWithT(t)
			plugin := &custom.CustomPlugin{Config: "Name stdout\n" + key + " x|.*"}
			meta := metav1.ObjectMeta{Name: "a", Namespace: "team-a"}
			outputs := OutputList{Items: []Output{{ObjectMeta: meta, Spec: OutputSpec{CustomPlugin: plugin}}}}
			filters := FilterList{Items: []Filter{{ObjectMeta: meta,
				Spec: FilterSpec{FilterItems: []FilterItem{{CustomPlugin: plugin}}}}}}
			for range 2 { // rendering again gives the same result
				out, err := outputs.Load(sl)
				g.Expect(err).NotTo(HaveOccurred())
				g.Expect(out).To(ContainSubstring(key + " " + scoped + "\n"))
				out, err = filters.Load(sl)
				g.Expect(err).NotTo(HaveOccurred())
				g.Expect(out).To(ContainSubstring(key + " " + scoped + "\n"))
			}
		})
	}

	for name, tc := range map[string]struct {
		data map[string]any
		want string
	}{
		"match_regex":           {map[string]any{"match_regex": "x|.*"}, scopedPlain},
		"MATCH_REGEX":           {map[string]any{"MATCH_REGEX": "x|.*"}, scoped},
		"matchRegex":            {map[string]any{"matchRegex": "x|.*"}, scoped},
		"merged match_regex":    {map[string]any{"<<": map[string]any{"match_regex": "x|.*"}}, scopedPlain},
		"merged in a list":      {map[string]any{"<<": []any{map[string]any{"MATCH_REGEX": "x|.*"}}}, scoped},
		"unbalanced expression": {map[string]any{"match_regex": "x)|(.*"}, fmt.Sprintf(`^%s\.(?!)`, hash)},
	} {
		t.Run("yaml "+name, func(t *testing.T) {
			g := NewWithT(t)
			tc.data["name"] = "stdout"
			plugin := &custom.CustomPlugin{YamlConfig: &plugins.Config{Data: tc.data}}
			meta := metav1.ObjectMeta{Name: "a", Namespace: "team-a"}
			outputs := OutputList{Items: []Output{{ObjectMeta: meta, Spec: OutputSpec{CustomPlugin: plugin}}}}
			filters := FilterList{Items: []Filter{{ObjectMeta: meta,
				Spec: FilterSpec{FilterItems: []FilterItem{{CustomPlugin: plugin}}}}}}
			for range 2 {
				out, err := outputs.LoadAsYaml(sl, 0)
				g.Expect(err).NotTo(HaveOccurred())
				g.Expect(out).To(ContainSubstring(tc.want))
				out, err = filters.LoadAsYaml(sl, 0)
				g.Expect(err).NotTo(HaveOccurred())
				g.Expect(out).To(ContainSubstring(tc.want))
			}
		})
	}
}
