package input

import (
	"testing"

	"github.com/fluent/fluent-operator/v3/apis/fluentbit/v1alpha2/plugins"
	"github.com/fluent/fluent-operator/v3/apis/fluentbit/v1alpha2/plugins/params"
	. "github.com/onsi/gomega"
)

func TestInput_HTTP_ParamsHTTPServer(t *testing.T) {
	g := NewGomegaWithT(t)

	sl := plugins.NewSecretLoader(nil, "test namespace")

	h := HTTP{
		Port:          new(int32(9880)),
		BufferMaxSize: "8M",
		HTTPServer: &plugins.HTTPServer{
			Workers:        new(int32(4)),
			MaxConnections: new(int32(512)),
		},
	}

	expected := params.NewKVs()
	expected.Insert("buffer_max_size", "8M")
	expected.Insert("port", "9880")
	expected.Insert("http_server.workers", "4")
	expected.Insert("http_server.max_connections", "512")

	kvs, err := h.Params(sl)
	g.Expect(err).NotTo(HaveOccurred())
	g.Expect(kvs).To(Equal(expected))
}
