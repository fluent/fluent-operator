# ProcessExporterMetrics

A plugin based on Prometheus Process Exporter to collect process level metrics of the host. <br /> **Note: Metrics collected with Process Exporter Metrics flow through a separate pipeline from logs and current filters do not operate on top of metrics.** <br /> This plugin is currently only supported on Linux based operating systems. <br /> To collect metrics for the host's processes, mount the host's /proc into the Fluent Bit pod through the FluentBit `volumes` and `volumeMounts` and point procfsPath at it. Without that mount the plugin only sees the processes of the Fluent Bit container. <br /> **For full documentation, refer to https://docs.fluentbit.io/manual/pipeline/inputs/process-exporter-metrics**


| Field | Description | Scheme |
| ----- | ----------- | ------ |
| tag | Tag name associated to all records coming from this plugin. | string |
| scrapeInterval | The rate at which metrics are collected from the host operating system, default is 5 seconds. | string |
| procfsPath | The mount point used to collect process information and metrics, default is /proc. Set it to the path where the host's /proc is mounted to collect host processes. | string |
| processIncludePattern | Regex of the process names to collect metrics for, default is all processes. | string |
| processExcludePattern | Regex of the process names to skip. Not set by default. | string |
| metrics | Comma separated list of the metric groups to collect, from cpu, io, memory, state, context_switches, fd, start_time, thread_wchan and thread. All of them are collected by default. | string |
