package plugins

import (
	"testing"

	"github.com/fluent/fluent-operator/v3/apis/fluentbit/v1alpha2/plugins/params"
	. "github.com/onsi/gomega"
)

func TestHTTPServer_Params(t *testing.T) {
	g := NewGomegaWithT(t)

	sl := NewSecretLoader(nil, "test namespace")

	h := HTTPServer{
		HTTP2:                  new(false),
		Workers:                new(int32(4)),
		IngressQueueEventLimit: new(int32(16384)),
		IngressQueueByteLimit:  "512M",
		MaxConnections:         new(int32(1000)),
		IdleTimeout:            "1m",
		HTTP1MaxHeaderSize:     "64KiB",
		MaxDecodedBodySize:     "200M",
	}

	expected := params.NewKVs()
	expected.Insert("http_server.http2", "false")
	expected.Insert("http_server.workers", "4")
	expected.Insert("http_server.ingress_queue_event_limit", "16384")
	expected.Insert("http_server.ingress_queue_byte_limit", "512M")
	expected.Insert("http_server.max_connections", "1000")
	expected.Insert("http_server.idle_timeout", "1m")
	expected.Insert("http_server.http1_max_header_size", "64KiB")
	expected.Insert("http_server.max_decoded_body_size", "200M")

	kvs, err := h.Params(sl)
	g.Expect(err).NotTo(HaveOccurred())
	g.Expect(kvs).To(Equal(expected))
}

func TestHTTPServer_ParamsOnlySetFields(t *testing.T) {
	g := NewGomegaWithT(t)

	sl := NewSecretLoader(nil, "test namespace")

	kvs, err := (&HTTPServer{}).Params(sl)
	g.Expect(err).NotTo(HaveOccurred())
	g.Expect(kvs).To(Equal(params.NewKVs()))

	h := HTTPServer{
		IngressQueueEventLimit: new(int32(0)),
		MaxConnections:         new(int32(0)),
		IdleTimeout:            "0",
	}

	expected := params.NewKVs()
	expected.Insert("http_server.ingress_queue_event_limit", "0")
	expected.Insert("http_server.max_connections", "0")
	expected.Insert("http_server.idle_timeout", "0")

	kvs, err = h.Params(sl)
	g.Expect(err).NotTo(HaveOccurred())
	g.Expect(kvs).To(Equal(expected))
}
