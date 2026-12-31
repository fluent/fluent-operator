package v1alpha2

import (
	"crypto/md5"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/fluent/fluent-operator/v3/apis/fluentbit/v1alpha2/plugins"
	"github.com/fluent/fluent-operator/v3/apis/fluentbit/v1alpha2/plugins/custom"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/yaml"
)

const matchTestNamespace = "team-a"

var matchTestPrefix = fmt.Sprintf("%x", md5.Sum([]byte(matchTestNamespace)))

type matchTestLoader interface {
	Load(plugins.SecretLoader) (string, error)
	LoadAsYaml(plugins.SecretLoader, int) (string, error)
}

// namespacedCustomPlugins returns an Output and a Filter that use the plugin.
func namespacedCustomPlugins(plugin custom.CustomPlugin) map[string]matchTestLoader {
	meta := metav1.ObjectMeta{Name: "custom", Namespace: matchTestNamespace}
	return map[string]matchTestLoader{
		"[Output]": OutputList{Items: []Output{{
			ObjectMeta: meta, Spec: OutputSpec{CustomPlugin: plugin.DeepCopy()},
		}}},
		"[Filter]": FilterList{Items: []Filter{{
			ObjectMeta: meta, Spec: FilterSpec{FilterItems: []FilterItem{{CustomPlugin: plugin.DeepCopy()}}},
		}}},
	}
}

// renderTwice renders the same object twice and checks that the result is stable.
func renderTwice(t *testing.T, render func() (string, error)) string {
	t.Helper()
	first, err := render()
	if err != nil {
		t.Fatalf("first render: %v", err)
	}
	second, err := render()
	if err != nil {
		t.Fatalf("second render: %v", err)
	}
	if first != second {
		t.Fatalf("second render differs:\n%s\nfirst:\n%s", second, first)
	}
	return first
}

func TestNamespacedCustomPluginMatchClassic(t *testing.T) {
	glob := matchTestPrefix + "."
	regex := "^" + matchTestPrefix + `\.`
	tests := []struct{ line, want string }{
		{"match    *", "match " + glob + "*"},
		{"MATCH *", "MATCH " + glob + "*"},
		{"mAtCh kube.*", "mAtCh " + glob + "kube.*"},
		{"match\t*", "match " + glob + "*"},
		{"match\t *", "match " + glob + "*"},
		{"match \t*\t", "match " + glob + "*"},
		{"match\v *", "match " + glob + "*"},
		{"match\f *", "match " + glob + "*"},
		{"match\r *\r", "match " + glob + "*"},
		{"\u00a0match *", "match " + glob + "*"},
		{"match a b", "match " + glob + "a b"},
		{"match " + glob + "app", "match " + glob + "app"},
		{"match", "match " + glob},
		{"match_regex .*", "match_regex " + regex + ".*"},
		{"MATCH_REGEX\t^kube", "MATCH_REGEX " + regex + "kube"},
		{"mATCH_rEGEX a b", "mATCH_rEGEX " + regex + "a b"},

		// These have always been rewritten this way.
		{"Match    *", "Match " + glob + "*"},
		{"Match\t*", "Match " + glob + "Match\t*"},
		{"Match a b", "Match " + glob + "b"},
		{"Match", "Match " + glob + "Match"},
		{"Match_regex x", "Match " + glob + "x"},
		{"Matchfoo x", "Match " + glob + "x"},
		{"Match_Regex ^x", "Match_Regex " + regex + "x"},

		// These do not set the match.
		{"matches *", "matches *"},
		{"match_regexp x", "match_regexp x"},
		{"rematch *", "rematch *"},
		{"Rule  match  *", "Rule  match  *"},
		{"# match *", "# match *"},
	}
	for _, tt := range tests {
		for section, list := range namespacedCustomPlugins(custom.CustomPlugin{Config: "Name stdout\n" + tt.line + "\n"}) {
			t.Run(fmt.Sprintf("%s %q", section, tt.line), func(t *testing.T) {
				got := renderTwice(t, func() (string, error) { return list.Load(plugins.SecretLoader{}) })
				want := section + "\n    Name stdout\n    " + tt.want + "\n"
				if got != want {
					t.Fatalf("got:\n%q\nwant:\n%q", got, want)
				}
			})
		}
	}
}

func TestNamespacedCustomPluginMatchYaml(t *testing.T) {
	glob := matchTestPrefix + "."
	regex := "^" + matchTestPrefix + `\.`
	tests := []struct {
		name string
		// data is JSON, as the API server returns it.
		data string
		want map[string]any
	}{
		{"match", `{"match":"*"}`, map[string]any{"match": glob + "*"}},
		{"match_regex", `{"match_regex":"^x"}`, map[string]any{"match_regex": glob + "^x"}},
		{"Match", `{"Match":"*"}`, map[string]any{"Match": glob + "*"}},
		{"MATCH_REGEX", `{"MATCH_REGEX":"^x"}`, map[string]any{"MATCH_REGEX": regex + "x"}},
		{"match_Regex", `{"match_Regex":".*"}`, map[string]any{"match_Regex": regex + ".*"}},
		{"camelCase", `{"matchRegex":".*"}`, map[string]any{"matchRegex": regex + ".*"}},
		{"several spellings", `{"match":"a","Match":"b","MATCH":"c"}`,
			map[string]any{"match": glob + "a", "Match": glob + "b", "MATCH": glob + "c"}},
		{"padded keys", `{" match":"*","match_regex\t":".*"}`,
			map[string]any{" match": glob + "*", "match_regex\t": regex + ".*"}},
		{"number", `{"match":5}`, map[string]any{"match": glob + "5"}},
		{"boolean", `{"Match":true}`, map[string]any{"Match": glob + "true"}},
		{"null", `{"match":null}`, map[string]any{"match": glob + "null"}},
		{"list", `{"match":["a","*"]}`, map[string]any{"match": glob + "*"}},
		{"list in other case", `{"Match":["*"]}`, map[string]any{"Match": glob + "*"}},
		{"regex list", `{"match_regex":["a",".*"]}`, map[string]any{"match_regex": glob + ".*"}},
		{"empty list", `{"match":[]}`, map[string]any{"match": glob}},
		{"map", `{"Match":{"a":"*"}}`, map[string]any{"Match": glob}},
		{"other keys", `{"matches":"*","format":"x","port":5}`,
			map[string]any{"matches": "*", "format": "x", "port": float64(5)}},
	}
	for _, tt := range tests {
		config := &plugins.Config{}
		if err := config.UnmarshalJSON([]byte(tt.data)); err != nil {
			t.Fatal(err)
		}
		config.Data["name"] = "stdout"
		tt.want["name"] = "stdout"
		for kind, list := range namespacedCustomPlugins(custom.CustomPlugin{YamlConfig: config}) {
			t.Run(kind+" "+tt.name, func(t *testing.T) {
				got := renderTwice(t, func() (string, error) { return list.LoadAsYaml(plugins.SecretLoader{}, 1) })
				var items []map[string]any
				if err := yaml.Unmarshal([]byte(got), &items); err != nil {
					t.Fatalf("invalid YAML: %v\n%s", err, got)
				}
				if len(items) != 1 || fmt.Sprintf("%#v", items[0]) != fmt.Sprintf("%#v", tt.want) {
					t.Fatalf("got:\n%#v\nwant:\n%#v", items, tt.want)
				}
			})
		}
	}
}

func TestNamespacedCustomPluginMergeKeys(t *testing.T) {
	glob := matchTestPrefix + "."
	regex := "^" + matchTestPrefix + `\.`
	// The leading key keeps the merge key off the first line.
	const head, tail = "- name: stdout\n", "  ' alias': x\n"
	tests := []struct{ name, data, want string }{
		{"map", `{"match":"*"}`, "  <<:\n    match: " + glob + "*\n"},
		{"spellings", `{"MATCH":"*","MATCH_REGEX":"^x","matchRegex":"y","match_regex":"^z"}`,
			"  <<:\n    MATCH: " + glob + "*\n    MATCH_REGEX: " + regex + "x\n    match_regex: " + glob + "^z\n    matchRegex: " + regex + "y\n"},
		{"list of maps", `[{"match":"a"},{"Match":["b","*"]}]`,
			"  <<:\n  - match: " + glob + "a\n  - Match: " + glob + "*\n"},
		{"nested", `{"<<":[{"<<":{"match":5}}]}`,
			"  <<:\n    <<:\n    - <<:\n        match: " + glob + "5\n"},
		{"other keys", `{"format":"x","matches":"*","processors":{"logs":[{"match":"*","name":"grep"}]}}`,
			"  <<:\n    format: x\n    matches: '*'\n    processors:\n      logs:\n      - match: '*'\n        name: grep\n"},
		{"not a map", `"*"`, "  <<: '*'\n"},
	}
	for _, tt := range tests {
		config := &plugins.Config{}
		data := `{" alias":"x","name":"stdout","<<":` + tt.data + `}`
		if err := config.UnmarshalJSON([]byte(data)); err != nil {
			t.Fatal(err)
		}
		original := config.DeepCopy()
		plugin := &custom.CustomPlugin{YamlConfig: config}
		meta := metav1.ObjectMeta{Name: "custom", Namespace: matchTestNamespace}
		for kind, list := range map[string]matchTestLoader{
			"Output": OutputList{Items: []Output{{ObjectMeta: meta, Spec: OutputSpec{CustomPlugin: plugin}}}},
			"Filter": FilterList{Items: []Filter{{
				ObjectMeta: meta, Spec: FilterSpec{FilterItems: []FilterItem{{CustomPlugin: plugin}}},
			}}},
		} {
			t.Run(kind+" "+tt.name, func(t *testing.T) {
				got := renderTwice(t, func() (string, error) { return list.LoadAsYaml(plugins.SecretLoader{}, 0) })
				got = strings.ReplaceAll(strings.TrimPrefix(got, "  "), "\n  ", "\n")
				if want := head + tt.want + tail; strings.TrimRight(got, " ") != want {
					t.Fatalf("got:\n%s\nwant:\n%s", got, want)
				}
				if !reflect.DeepEqual(plugin.YamlConfig, original) {
					t.Fatalf("the object was changed: %#v", plugin.YamlConfig.Data)
				}
			})
		}
	}
}

func TestClusterCustomPluginMatchUnchanged(t *testing.T) {
	const body = "Name stdout\nmatch    *\nMATCH *\nmatch\t*\nmatch_regex .*\nMatch    *"
	yamlConfig := func() *plugins.Config {
		return &plugins.Config{Data: map[string]any{"name": "stdout", "Match": "*", "matchRegex": ".*", "match": []any{"*"},
			"<<": map[string]any{"match": "*"}}}
	}
	lists := map[string]func(*custom.CustomPlugin) matchTestLoader{
		"ClusterOutput": func(p *custom.CustomPlugin) matchTestLoader {
			return ClusterOutputList{Items: []ClusterOutput{{Spec: OutputSpec{CustomPlugin: p}}}}
		},
		"ClusterFilter": func(p *custom.CustomPlugin) matchTestLoader {
			return ClusterFilterList{Items: []ClusterFilter{{Spec: FilterSpec{FilterItems: []FilterItem{{CustomPlugin: p}}}}}}
		},
	}
	for kind, list := range lists {
		t.Run(kind, func(t *testing.T) {
			got, err := list(&custom.CustomPlugin{Config: body}).Load(plugins.SecretLoader{})
			if err != nil {
				t.Fatal(err)
			}
			_, got, _ = strings.Cut(got, "\n")
			if want := "    " + strings.ReplaceAll(body, "\n", "\n    ") + "\n"; got != want {
				t.Fatalf("classic: got:\n%q\nwant:\n%q", got, want)
			}

			got, err = list(&custom.CustomPlugin{YamlConfig: yamlConfig()}).LoadAsYaml(plugins.SecretLoader{}, 1)
			if err != nil {
				t.Fatal(err)
			}
			if strings.Count(got, "'*'") != 3 || !strings.Contains(got, "matchRegex: .*\n") {
				t.Fatalf("yaml: match values changed:\n%s", got)
			}
		})
	}
}
