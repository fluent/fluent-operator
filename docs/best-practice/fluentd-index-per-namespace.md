# Elasticsearch Index per Namespace

To write the logs of each namespace to its own Elasticsearch index with Fluentd, use the regular `elasticsearch` output with a placeholder in `logstashPrefix`, and set the same field as the buffer's `tag`:

```yaml
apiVersion: fluentd.fluent.io/v1alpha1
kind: ClusterOutput
metadata:
  name: fluentd-output-es-per-namespace
  labels:
    output.fluentd.fluent.io/enabled: "true"
spec:
  outputs:
  - elasticsearch:
      host: elasticsearch.logging.svc
      port: 9200
      logstashFormat: true
      logstashPrefix: logs-${$.kubernetes.namespace_name}
    buffer:
      type: memory
      tag: "$.kubernetes.namespace_name"
```

Logs from the `default` namespace then go to `logs-default-<date>`. The operator renders `tag` as the chunk keys of the `<buffer>` section, and Fluentd can only fill in a placeholder when its field is one of the chunk keys, so the two have to match. See the [buffer section docs](https://docs.fluentd.org/configuration/buffer-section) for more on chunk keys.

Records without a namespace end up in `logs--<date>`.

There's no need for the `elasticsearch_dynamic` plugin here. Upstream only keeps it for backward compatibility and [plans to deprecate it](https://github.com/uken/fluent-plugin-elasticsearch#dynamic-configuration).
