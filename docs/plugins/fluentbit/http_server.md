# HTTPServer

HTTPServer defines the listener settings shared by the HTTP-based inputs, such as the number of listener threads and the limits on connections and requests. <br /> The request buffer sizes are set through bufferMaxSize and bufferChunkSize of the input. <br /> **For full documentation, refer to https://docs.fluentbit.io/manual/administration/configuring-fluent-bit/yaml/pipeline-section#shared-http-listener-settings-for-inputs**


| Field | Description | Scheme |
| ----- | ----------- | ------ |
| http2 | Accept HTTP/2 requests in addition to HTTP/1.1, defaults to true. | *bool |
| workers | Number of listener threads, defaults to 1. With more than 1, the threads share the port and pass the requests to the input through the ingress queue. | *int32 |
| ingressQueueEventLimit | Maximum number of requests waiting in the ingress queue when workers is greater than 1, defaults to 8192. Set it to 0 for no limit. Requires Fluent Bit 5.0.3 or later. | *int32 |
| ingressQueueByteLimit | Maximum size of the requests waiting in the ingress queue when workers is greater than 1, e.g. 512M, defaults to 256M. Set it to 0 for no limit. Requires Fluent Bit 5.0.3 or later. | string |
| maxConnections | Maximum number of concurrent connections, defaults to 0, which means no limit. | *int32 |
| idleTimeout | Time after which an idle connection is closed, e.g. 10s or 1m, defaults to 10s. Set it to 0 to keep idle connections open. Requires Fluent Bit 5.0.6 or later. | string |
| http1MaxHeaderSize | Maximum size of the request line and headers of an HTTP/1 request, e.g. 64KiB, defaults to 32KiB. Set it to 0 to use the default. K, KB and KiB all mean 1024 bytes. Requests whose headers reach the limit, for example because of large tokens, are dropped without a response. Requires Fluent Bit 5.2 or later. | string |
| maxDecodedBodySize | Maximum size of a request body after decompression, e.g. 200M. Defaults to 100M, except for the opentelemetry input, where it defaults to the request size limit of the input. Set it to 0 to use 100M on any input. Requires Fluent Bit 5.2 or later. | string |
