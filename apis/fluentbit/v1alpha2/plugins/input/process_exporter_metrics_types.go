package input

import (
	"github.com/fluent/fluent-operator/v3/apis/fluentbit/v1alpha2/plugins"
	"github.com/fluent/fluent-operator/v3/apis/fluentbit/v1alpha2/plugins/params"
)

// +kubebuilder:object:generate:=true

// A plugin based on Prometheus Process Exporter to collect process level metrics of the host. <br />
// **Note: Metrics collected with Process Exporter Metrics flow through a separate pipeline from logs and current filters do not operate on top of metrics.** <br />
// This plugin is currently only supported on Linux based operating systems. <br />
// To collect metrics for the host's processes, mount the host's /proc into the Fluent Bit pod through the FluentBit `volumes` and `volumeMounts` and point procfsPath at it.
// Without that mount the plugin only sees the processes of the Fluent Bit container. <br />
// **For full documentation, refer to https://docs.fluentbit.io/manual/pipeline/inputs/process-exporter-metrics**
type ProcessExporterMetrics struct {
	// Tag name associated to all records coming from this plugin.
	Tag string `json:"tag,omitempty"`
	// The rate at which metrics are collected from the host operating system, default is 5 seconds.
	ScrapeInterval string `json:"scrapeInterval,omitempty"`
	// The mount point used to collect process information and metrics, default is /proc.
	// Set it to the path where the host's /proc is mounted to collect host processes.
	ProcfsPath string `json:"procfsPath,omitempty"`
	// Regex of the process names to collect metrics for, default is all processes.
	ProcessIncludePattern string `json:"processIncludePattern,omitempty"`
	// Regex of the process names to skip. Not set by default.
	ProcessExcludePattern string `json:"processExcludePattern,omitempty"`
	// Comma separated list of the metric groups to collect, from
	// cpu, io, memory, state, context_switches, fd, start_time, thread_wchan and thread.
	// All of them are collected by default.
	Metrics string `json:"metrics,omitempty"`
}

func (*ProcessExporterMetrics) Name() string {
	return "process_exporter_metrics"
}

// Params implement Section() method
func (p *ProcessExporterMetrics) Params(_ plugins.SecretLoader) (*params.KVs, error) {
	kvs := params.NewKVs()

	plugins.InsertKVString(kvs, "Tag", p.Tag)
	plugins.InsertKVString(kvs, "scrape_interval", p.ScrapeInterval)
	plugins.InsertKVString(kvs, "path.procfs", p.ProcfsPath)
	plugins.InsertKVString(kvs, "process_include_pattern", p.ProcessIncludePattern)
	plugins.InsertKVString(kvs, "process_exclude_pattern", p.ProcessExcludePattern)
	plugins.InsertKVString(kvs, "metrics", p.Metrics)

	return kvs, nil
}
