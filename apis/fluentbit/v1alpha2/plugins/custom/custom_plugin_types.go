package custom

import (
	"bytes"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/fluent/fluent-operator/v3/apis/fluentbit/v1alpha2/plugins"
	"github.com/fluent/fluent-operator/v3/apis/fluentbit/v1alpha2/plugins/params"
	"github.com/fluent/fluent-operator/v3/pkg/utils"
	"sigs.k8s.io/yaml"
)

// +kubebuilder:object:generate:=true

// CustomPlugin is used to support filter plugins that are not implemented yet. <br />
// **For example usage, refer to https://github.com/fluent/fluent-operator/blob/master/docs/best-practice/custom-plugin.md**
type CustomPlugin struct {
	// Config holds any unsupported plugins classic configurations,
	// if ConfigFileFormat is set to yaml, this filed will be ignored
	Config string `json:"config,omitempty"`
	// YamlConfig holds the unsupported plugins yaml configurations, it only works when the ConfigFileFormat is yaml
	// +kubebuilder:pruning:PreserveUnknownFields
	YamlConfig *plugins.Config `json:"yamlConfig,omitempty"`
}

func (c *CustomPlugin) Name() string {
	return ""
}

func (c *CustomPlugin) Params(_ plugins.SecretLoader) (*params.KVs, error) {
	kvs := params.NewKVs()
	if c.Config != "" {
		if err := validateClassicConfig(c.Config); err != nil {
			return nil, err
		}
		kvs.Content = indentation(c.Config)
	} else if c.YamlConfig != nil {
		if err := validateNoNUL(c.YamlConfig.Data); err != nil {
			return nil, err
		}
		yamlConfig, err := yaml.Marshal(c.YamlConfig)
		if err != nil {
			return nil, fmt.Errorf("failed to serialize yaml config: %s", err)
		}
		kvs.YamlContent = string(yamlConfig)
	}

	return kvs, nil
}

func (c *CustomPlugin) MakeNamespaced(ns string) {
	if c.Config != "" {
		c.Config = MakeCustomConfigNamespaced(c.Config, ns)
	}
	if c.YamlConfig != nil {
		namespaceMatchKeys(c.YamlConfig.Data, ns)
	}
}

// SetYamlName makes sure the plugin name is under the "name" key, which starts a
// new plugin when the config is written. It returns false if there is no name.
func (c *CustomPlugin) SetYamlName() bool {
	if c.Config != "" || c.YamlConfig == nil {
		return false
	}
	data := c.YamlConfig.Data
	if _, ok := data["name"]; !ok {
		for _, key := range slices.Sorted(maps.Keys(data)) {
			if strings.EqualFold(propertyName(key), "name") {
				data["name"] = data[key]
				delete(data, key)
				break
			}
		}
	}
	name, _ := data["name"].(string)
	return strings.TrimSpace(name) != "" && !strings.ContainsAny(name, "\r\n")
}

// namespaceMatchKeys scopes every key in data that sets match or match_regex.
func namespaceMatchKeys(data map[string]any, ns string) {
	for key, value := range data {
		// Fluent Bit merges the maps under this key into data.
		if key == "<<" {
			namespaceMergedMaps(value, ns)
			continue
		}
		property := propertyName(key)
		switch {
		case strings.EqualFold(property, "match"):
			data[key] = utils.GenerateNamespacedMatchExpr(ns, matchValue(value))
		// match_regex keeps the plain prefix it has always had.
		case key == "match_regex":
			data[key] = utils.ScopeMatchRegex(ns, utils.GenerateNamespacedMatchExpr(ns, matchValue(value)))
		// Fluent Bit also reads camelCase keys in YAML.
		case strings.EqualFold(property, "match_regex"), property == "matchRegex":
			data[key] = utils.EnsureNamespacedMatchRegExpr(ns, matchValue(value))
		}
	}
}

// namespaceMergedMaps scopes the value of a merge key: a map or a list of maps.
func namespaceMergedMaps(value any, ns string) {
	switch v := value.(type) {
	case map[string]any:
		namespaceMatchKeys(v, ns)
	case []any:
		for _, item := range v {
			namespaceMergedMaps(item, ns)
		}
	}
}

// propertySpace is the whitespace Fluent Bit trims from keys and values.
const propertySpace = " \t\n\v\f\r"

// propertyName returns key as Fluent Bit reads it. Fluent Bit compares names
// case-insensitively.
func propertyName(key string) string {
	return strings.Trim(key, propertySpace)
}

// matchValue returns the text Fluent Bit uses for a YAML match value.
func matchValue(value any) string {
	switch v := value.(type) {
	case string:
		return v
	case []any:
		// Fluent Bit applies each item in turn, so the last one wins.
		if len(v) == 0 {
			return ""
		}
		return matchValue(v[len(v)-1])
	case map[string]any:
		// Not a valid match, so leave the expression empty.
		return ""
	}
	text, err := yaml.Marshal(value)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(text))
}

// validateClassicConfig keeps a customPlugin config confined to the section the
// operator renders it into. The body is indented but the classic parser ignores
// leading whitespace, so a line opening a new [SECTION] or a Fluent Bit command
// (@INCLUDE/@SET) could inject an arbitrary plugin into the shared config
// (GHSA-2j8x-46rv-qmpq). A legitimate body holds only key-value properties, so
// reject any line starting with '[' or '@'.
func validateClassicConfig(config string) error {
	if strings.Contains(config, "\x00") {
		return &params.InvalidValueError{Field: "customPlugin.config"}
	}
	for i, raw := range strings.Split(config, "\n") {
		line := strings.TrimSpace(raw)
		if strings.HasPrefix(line, "[") {
			return fmt.Errorf("invalid customPlugin config: line %d %q opens a new config section; customPlugin config may only contain the key-value properties of the enclosing section", i+1, line)
		}
		if strings.HasPrefix(line, "@") {
			return fmt.Errorf("invalid customPlugin config: line %d %q is a Fluent Bit command, which is not permitted in customPlugin config", i+1, line)
		}
	}
	return nil
}

// validateNoNUL rejects a yamlConfig with a NUL in any key or string. Line breaks
// are fine there because they are escaped when the config is written.
func validateNoNUL(value any) error {
	switch v := value.(type) {
	case string:
		if strings.Contains(v, "\x00") {
			return &params.InvalidValueError{Field: "customPlugin.yamlConfig"}
		}
	case []any:
		for _, item := range v {
			if err := validateNoNUL(item); err != nil {
				return err
			}
		}
	case map[string]any:
		for key, item := range v {
			if err := validateNoNUL(key); err != nil {
				return err
			}
			if err := validateNoNUL(item); err != nil {
				return err
			}
		}
	}
	return nil
}

func indentation(str string) string {
	var buf bytes.Buffer
	for s := range strings.SplitSeq(str, "\n") {
		if s != "" {
			fmt.Fprintf(&buf, "    %s\n", strings.TrimSpace(s))
		}
	}
	return buf.String()
}

func MakeCustomConfigNamespaced(customConfig string, namespace string) string {
	var buf bytes.Buffer
	for section := range strings.SplitSeq(customConfig, "\n") {
		section = strings.TrimSpace(section)
		idx := strings.LastIndex(section, " ")
		if strings.HasPrefix(section, "Match_Regex") {
			fmt.Fprintf(&buf, "Match_Regex %s\n", utils.GenerateNamespacedMatchRegExpr(namespace, section[idx+1:]))
			continue
		}
		if strings.HasPrefix(section, "Match") {
			fmt.Fprintf(&buf, "Match %s\n", utils.GenerateNamespacedMatchExpr(namespace, section[idx+1:]))
			continue
		}
		fmt.Fprintf(&buf, "%s\n", namespaceMatchLine(section, namespace))
	}
	return buf.String()
}

// namespaceMatchLine scopes a line that sets match or match_regex in any other
// spelling, and returns every other line as is.
func namespaceMatchLine(line string, namespace string) string {
	end := strings.IndexAny(line, propertySpace)
	if end < 0 {
		end = len(line)
	}
	key := line[:end]
	value := strings.Trim(line[end:], propertySpace)

	switch {
	case strings.EqualFold(key, "match"):
		return key + " " + utils.GenerateNamespacedMatchExpr(namespace, value)
	case strings.EqualFold(key, "match_regex"):
		return key + " " + utils.EnsureNamespacedMatchRegExpr(namespace, value)
	}
	return line
}
