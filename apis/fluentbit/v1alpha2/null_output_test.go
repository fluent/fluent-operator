package v1alpha2

import (
	"strings"
	"testing"

	"github.com/fluent/fluent-operator/v3/apis/fluentbit/v1alpha2/plugins"
	"github.com/fluent/fluent-operator/v3/apis/fluentbit/v1alpha2/plugins/input"
	"github.com/fluent/fluent-operator/v3/apis/fluentbit/v1alpha2/plugins/output"
)

// Fluent Bit does not start with an empty outputs section.
func TestYamlFallsBackToNullOutput(t *testing.T) {
	dummy := ClusterInput{Spec: InputSpec{Dummy: &input.Dummy{Tag: "a"}}}
	noPlugin := ClusterOutput{Spec: OutputSpec{Match: "*"}}
	stdout := ClusterOutput{Spec: OutputSpec{Match: "*", Stdout: &output.Stdout{}}}
	for _, tc := range []struct {
		name    string
		inputs  []ClusterInput
		outputs []ClusterOutput
		want    bool
	}{
		{"no outputs", []ClusterInput{dummy}, nil, true},
		{"output without a plugin", []ClusterInput{dummy}, []ClusterOutput{noPlugin}, true},
		{"output with a plugin", []ClusterInput{dummy}, []ClusterOutput{noPlugin, stdout}, false},
		{"input without a plugin", []ClusterInput{{}}, nil, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ClusterFluentBitConfig{}.RenderMainConfigInYaml(plugins.NewSecretLoader(nil, "fluent"),
				ClusterInputList{Items: tc.inputs}, ClusterFilterList{}, ClusterOutputList{Items: tc.outputs}, nil, nil, nil)
			if err != nil {
				t.Fatal(err)
			}
			if has := strings.Contains(got, "- name: null\n"); has != tc.want {
				t.Errorf("null output = %v, want %v in:\n%s", has, tc.want, got)
			}
		})
	}
}
