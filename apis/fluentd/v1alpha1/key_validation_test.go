package v1alpha1

import (
	"strings"
	"testing"

	"github.com/fluent/fluent-operator/v3/apis/fluentd/v1alpha1/plugins"
	"github.com/fluent/fluent-operator/v3/apis/fluentd/v1alpha1/plugins/filter"
	"github.com/fluent/fluent-operator/v3/apis/fluentd/v1alpha1/plugins/output"
	"github.com/go-logr/logr"
)

// Keys taken from a resource must not add directives to the shared config.
func TestNamespacedKeysWithLineBreaks(t *testing.T) {
	const bad = "x\n</record>\n</filter>\n<match **>\n  @type exec"
	value := "v"
	url := "http://loki"
	newFilter := func(key string) []Filter {
		return []Filter{{Spec: FilterSpec{Filters: []filter.Filter{{RecordTransformer: &filter.RecordTransformer{
			Records: []*filter.Record{{Key: &key, Value: &value}}}}}}}}
	}
	newOutput := func(key string) []Output {
		return []Output{{Spec: OutputSpec{Outputs: []output.Output{{Loki: &output.Loki{
			Url: &url, LabelKeys: []string{key}}}}}}}
	}
	for name, tc := range map[string]struct {
		filters []Filter
		outputs []Output
		wantErr bool
	}{
		"record key":         {newFilter(bad), nil, true},
		"record key with CR": {newFilter("a\rb"), nil, true},
		"loki label key":     {nil, newOutput(bad), true},
		"ordinary keys":      {newFilter("host"), newOutput("pod"), false},
		"key with a space":   {newFilter(`"my key"`), nil, false},
	} {
		t.Run(name, func(t *testing.T) {
			res, errs := NewGlobalPluginResources("main").PatchAndFilterNamespacedLevelResources(
				plugins.NewSecretLoader(nil, "team-a", logr.Discard()), "cfg", nil, tc.filters, tc.outputs)
			if (len(errs) > 0) != tc.wantErr {
				t.Fatalf("errors = %v, want error: %v", errs, tc.wantErr)
			}
			for _, ps := range append(res.FilterPlugins, res.OutputPlugins...) {
				if strings.Contains(ps.String(), "<match **>\n  @type exec") {
					t.Errorf("directive was added:\n%s", ps.String())
				}
			}
		})
	}
}
