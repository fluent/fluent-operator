package common

import "testing"

func TestBufferParamsPath(t *testing.T) {
	for _, tc := range []struct {
		name string
		path string
		want string
	}{
		{name: "inside the buffer volume", path: "/buffers/es.log", want: "/buffers/es.log"},
		{name: "absolute path", path: "/var/log/es.log", want: "/buffers/var/log/es.log"},
		{name: "relative path", path: "es.log", want: "/buffers/es.log"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bufferType := "file"
			b := &Buffer{
				BufferCommon: BufferCommon{Type: &bufferType},
				Path:         &tc.path,
			}

			ps, err := b.Params(nil)
			if err != nil {
				t.Fatalf("Params returned an error: %v", err)
			}
			if got := ps.Store["path"]; got != tc.want {
				t.Errorf("path = %q, want %q", got, tc.want)
			}
		})
	}
}
