package v1alpha2

import (
	"crypto/md5"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/fluent/fluent-operator/v3/apis/fluentbit/v1alpha2/plugins"
	"github.com/fluent/fluent-operator/v3/apis/fluentbit/v1alpha2/plugins/custom"
)

func classicCustomOutput(config string) OutputList {
	return OutputList{Items: []Output{{
		Name: "o", Namespace: "team-a",
		Spec: OutputSpec{CustomPlugin: &custom.CustomPlugin{Config: config}},
	}}}
}

// A prefix the user wrote is kept in spellings that had no prefix added before.
func TestCustomPluginKeepsExistingMatchRegexPrefix(t *testing.T) {
	hash := fmt.Sprintf("%x", md5.Sum([]byte("team-a")))
	for _, tc := range []struct{ in, want string }{
		{"^" + hash + `\.kube.*`, "^" + hash + `\.kube.*`},
		{hash + `\.kube.*`, hash + `\.kube.*`},
		{"^" + hash + `\.a|.*`, "^(?=" + hash + ")(?:^" + hash + `\.a|.*)`},
		{"^kube.*", "^" + hash + `\.kube.*`},
	} {
		got, err := classicCustomOutput("name null\nmatch_regex " + tc.in).Load(plugins.NewSecretLoader(nil, "team-a"))
		if err != nil {
			t.Fatal(err)
		}
		if want := "    match_regex " + tc.want + "\n"; !strings.Contains(got, want) {
			t.Errorf("match_regex %s rendered as %q, want %q", tc.in, got, want)
		}
	}
}

func TestManyMatchRegexLinesRenderQuickly(t *testing.T) {
	line := "match_regex " + strings.Repeat("x|${A:-(?-x)}${B:-(?x)}a", 20) + "\n"
	start := time.Now()
	if _, err := classicCustomOutput("name null\n" + strings.Repeat(line, 100)).Load(plugins.NewSecretLoader(nil, "team-a")); err != nil {
		t.Fatal(err)
	}
	if took := time.Since(start); took > 2*time.Second {
		t.Errorf("rendering took %s", took)
	}
}
