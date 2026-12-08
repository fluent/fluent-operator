package plugins

import (
	"github.com/fluent/fluent-operator/v3/apis/fluentbit/v1alpha2/plugins/params"
)

// +kubebuilder:object:generate:=true

// HTTPServer defines the listener settings shared by the HTTP-based inputs, such as the number of listener threads
// and the limits on connections and requests. <br />
// The request buffer sizes are set through bufferMaxSize and bufferChunkSize of the input. <br />
// **For full documentation, refer to https://docs.fluentbit.io/manual/administration/configuring-fluent-bit/yaml/pipeline-section#shared-http-listener-settings-for-inputs**
type HTTPServer struct {
	// Accept HTTP/2 requests in addition to HTTP/1.1, defaults to true.
	HTTP2 *bool `json:"http2,omitempty"`
	// Number of listener threads, defaults to 1. With more than 1, the threads share the port
	// and pass the requests to the input through the ingress queue.
	// +kubebuilder:validation:Minimum:=1
	Workers *int32 `json:"workers,omitempty"`
	// Maximum number of requests waiting in the ingress queue when workers is greater than 1, defaults to 8192.
	// Set it to 0 for no limit. Requires Fluent Bit 5.0.3 or later.
	// +kubebuilder:validation:Minimum:=0
	IngressQueueEventLimit *int32 `json:"ingressQueueEventLimit,omitempty"`
	// Maximum size of the requests waiting in the ingress queue when workers is greater than 1, e.g. 512M, defaults to 256M.
	// Set it to 0 for no limit. Requires Fluent Bit 5.0.3 or later.
	// +kubebuilder:validation:Pattern:="^\\d+(k|K|KB|kb|m|M|MB|mb|g|G|GB|gb)?$"
	IngressQueueByteLimit string `json:"ingressQueueByteLimit,omitempty"`
	// Maximum number of concurrent connections, defaults to 0, which means no limit.
	// +kubebuilder:validation:Minimum:=0
	MaxConnections *int32 `json:"maxConnections,omitempty"`
	// Time after which an idle connection is closed, e.g. 10s or 1m, defaults to 10s.
	// Set it to 0 to keep idle connections open. Requires Fluent Bit 5.0.6 or later.
	// +kubebuilder:validation:Pattern:="^\\d+(s|m|h|d)?$"
	IdleTimeout string `json:"idleTimeout,omitempty"`
	// Maximum size of the request line and headers of an HTTP/1 request, e.g. 64KiB, defaults to 32KiB.
	// Set it to 0 to use the default. K, KB and KiB all mean 1024 bytes. Requests whose headers reach the limit,
	// for example because of large tokens, are dropped without a response. Requires Fluent Bit 5.2 or later.
	// +kubebuilder:validation:Pattern:="^\\d+([kKmMgG]([bB]|[iI][bB])?)?$"
	HTTP1MaxHeaderSize string `json:"http1MaxHeaderSize,omitempty"`
	// Maximum size of a request body after decompression, e.g. 200M. Defaults to 100M,
	// except for the opentelemetry input, where it defaults to the request size limit of the input.
	// Set it to 0 to use 100M on any input. Requires Fluent Bit 5.2 or later.
	// +kubebuilder:validation:Pattern:="^\\d+(k|K|KB|kb|m|M|MB|mb|g|G|GB|gb)?$"
	MaxDecodedBodySize string `json:"maxDecodedBodySize,omitempty"`
}

func (h *HTTPServer) Params(_ SecretLoader) (*params.KVs, error) {
	kvs := params.NewKVs()
	InsertKVField(kvs, "http_server.http2", h.HTTP2)
	InsertKVField(kvs, "http_server.workers", h.Workers)
	InsertKVField(kvs, "http_server.ingress_queue_event_limit", h.IngressQueueEventLimit)
	InsertKVString(kvs, "http_server.ingress_queue_byte_limit", h.IngressQueueByteLimit)
	InsertKVField(kvs, "http_server.max_connections", h.MaxConnections)
	InsertKVString(kvs, "http_server.idle_timeout", h.IdleTimeout)
	InsertKVString(kvs, "http_server.http1_max_header_size", h.HTTP1MaxHeaderSize)
	InsertKVString(kvs, "http_server.max_decoded_body_size", h.MaxDecodedBodySize)
	return kvs, nil
}
