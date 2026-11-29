package plugins

import (
	"fmt"
	"maps"

	"github.com/fluent/fluent-operator/v3/apis/fluentbit/v1alpha2/plugins/params"
)

// InsertKVField is a generic helper to insert fields into KVs with type conversion
func InsertKVField[T any](kvs *params.KVs, key string, value *T) {
	if value != nil {
		converted := fmt.Sprint(*value)
		if converted != "" {
			kvs.Insert(key, converted)
		}
	}
}

// InsertKVString is a helper for string fields (replaces the old insertKVStore)
func InsertKVString(kvs *params.KVs, key string, value string) {
	if value != "" {
		kvs.Insert(key, value)
	}
}

// InsertKVSecret is a helper for secret fields with error handling
func InsertKVSecret(kvs *params.KVs, key string, secret *Secret, sl SecretLoader) error {
	if secret != nil {
		value, err := sl.LoadSecret(*secret)
		if err != nil {
			return err
		}
		kvs.Insert(key, value)
	}
	return nil
}

// InsertKVRdkafka inserts librdkafka properties as rdkafka.<property> entries, sorted by property name.
// The values of secrets are loaded through sl, and a property set in both properties and secrets
// takes its value from secrets.
func InsertKVRdkafka(kvs *params.KVs, properties map[string]string, secrets map[string]Secret, sl SecretLoader) error {
	if len(secrets) > 0 {
		merged := make(map[string]string, len(properties)+len(secrets))
		maps.Copy(merged, properties)
		for name, secret := range secrets {
			value, err := sl.LoadSecret(secret)
			if err != nil {
				return fmt.Errorf("failed to load rdkafka property %q from secret: %w", name, err)
			}
			merged[name] = value
		}
		properties = merged
	}
	kvs.InsertStringMap(properties, func(k, v string) (string, string) {
		return fmt.Sprintf("rdkafka.%s", k), v
	})
	return nil
}
