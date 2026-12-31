package v1alpha2

import (
	"strings"

	"github.com/fluent/fluent-operator/v3/apis/fluentbit/v1alpha2/plugins"
	"github.com/fluent/fluent-operator/v3/apis/fluentbit/v1alpha2/plugins/custom"
)

// isUnnamedCustomPlugin reports whether p is a custom plugin without a name. In YAML its settings would
// become part of the plugin before it.
func isUnnamedCustomPlugin(p plugins.Plugin) bool {
	c, ok := p.(*custom.CustomPlugin)
	return ok && !c.SetYamlName()
}

// joinPluginItem puts the fields of the resource, such as match, after the line that starts the plugin.
// Only the body of a custom plugin holds that line.
func joinPluginItem(p plugins.Plugin, fields, body string) string {
	if _, ok := p.(*custom.CustomPlugin); !ok {
		return fields + body
	}
	first, rest, _ := strings.Cut(body, "\n")
	return first + "\n" + fields + rest
}

// HasUnnamedCustomPlugin reports whether the Output is left out of a YAML config because its custom plugin
// has no name.
func (o *Output) HasUnnamedCustomPlugin() bool {
	return o.Spec.CustomPlugin != nil && isUnnamedCustomPlugin(o.Spec.CustomPlugin.DeepCopy())
}

// HasUnnamedCustomPlugin reports whether part of the Filter is left out of a YAML config because a custom
// plugin has no name.
func (f *Filter) HasUnnamedCustomPlugin() bool {
	for _, item := range f.Spec.FilterItems {
		if item.CustomPlugin != nil && isUnnamedCustomPlugin(item.CustomPlugin.DeepCopy()) {
			return true
		}
	}
	return false
}
