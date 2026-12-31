package params

import "testing"

func TestKVs_RejectsControlCharacters(t *testing.T) {
	for _, tc := range []struct{ name, key, value string }{
		{"line feed in key", "rdkafka.x\n\n[OUTPUT]\n    Name    file", "1"},
		{"carriage return in key", "a\rb", "1"},
		{"NUL in key", "a\x00b", "1"},
		{"NUL in value", "workers", "1\x00"},
		{"line feed in value", "workers", "1\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			kvs := NewKVs()
			kvs.Insert(tc.key, tc.value)
			if out, err := kvs.String(); err == nil {
				t.Errorf("String() = %q, want an error", out)
			}
			if out, err := kvs.YamlString(1); err == nil {
				t.Errorf("YamlString() = %q, want an error", out)
			}
			kvs.Insert(tc.key, "2") // values of a repeated key are written as a list
			if out, err := kvs.YamlString(1); err == nil {
				t.Errorf("YamlString() with a repeated key = %q, want an error", out)
			}
		})
	}
}

func TestKVs_KeepsUnusualKeys(t *testing.T) {
	kvs := NewKVs()
	kvs.Insert("rdkafka.sasl.mechanism", "PLAIN")
	kvs.Insert("my key", "a: \"b\" #c")
	got, err := kvs.String()
	if err != nil {
		t.Fatal(err)
	}
	if want := "    rdkafka.sasl.mechanism    PLAIN\n    my key    a: \"b\" #c\n"; got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}
}

func TestKVs_RejectsUnicodeLineBreaksInYamlOnly(t *testing.T) {
	for _, tc := range []struct{ name, key, value string }{
		{"NEL in value", "file", "a\u0085    - name: file"},
		{"line separator in value", "file", "a\u2028    - name: file"},
		{"paragraph separator in value", "file", "a\u2029    - name: file"},
		{"line separator in key", "a\u2028b", "1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			kvs := NewKVs()
			kvs.Insert(tc.key, tc.value)
			got, err := kvs.String()
			if err != nil {
				t.Fatal(err)
			}
			if want := "    " + tc.key + "    " + tc.value + "\n"; got != want {
				t.Errorf("String() = %q, want %q", got, want)
			}
			if out, err := kvs.YamlString(1); err == nil {
				t.Errorf("YamlString() = %q, want an error", out)
			}
			kvs.Insert(tc.key, "2") // values of a repeated key are written as a list
			if out, err := kvs.YamlString(1); err == nil {
				t.Errorf("YamlString() with a repeated key = %q, want an error", out)
			}
		})
	}
}
