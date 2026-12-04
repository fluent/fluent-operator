package input

import (
	"testing"

	"github.com/fluent/fluent-operator/v3/apis/fluentbit/v1alpha2/plugins"
	"github.com/fluent/fluent-operator/v3/apis/fluentbit/v1alpha2/plugins/params"
	. "github.com/onsi/gomega"
)

func TestInput_OpenTelemetry_ParamsHTTPServer(t *testing.T) {
	g := NewGomegaWithT(t)

	sl := plugins.NewSecretLoader(nil, "test namespace")

	ot := OpenTelemetry{
		Port: new(int32(4318)),
		Tag:  "otel",
		HTTPServer: &plugins.HTTPServer{
			Workers:            new(int32(2)),
			HTTP1MaxHeaderSize: "128KiB",
			MaxDecodedBodySize: "64M",
		},
	}

	expected := params.NewKVs()
	expected.Insert("tag", "otel")
	expected.Insert("port", "4318")
	expected.Insert("http_server.workers", "2")
	expected.Insert("http_server.http1_max_header_size", "128KiB")
	expected.Insert("http_server.max_decoded_body_size", "64M")

	kvs, err := ot.Params(sl)
	g.Expect(err).NotTo(HaveOccurred())
	g.Expect(kvs).To(Equal(expected))
}
