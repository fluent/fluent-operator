package input

import (
	"testing"

	"github.com/fluent/fluent-operator/v3/apis/fluentbit/v1alpha2/plugins"
	"github.com/fluent/fluent-operator/v3/apis/fluentbit/v1alpha2/plugins/params"
	. "github.com/onsi/gomega"
)

func TestProcessExporterMetrics_Name(t *testing.T) {
	g := NewGomegaWithT(t)
	p := ProcessExporterMetrics{}
	g.Expect(p.Name()).To(Equal("process_exporter_metrics"))
}

func TestProcessExporterMetrics_Params(t *testing.T) {
	g := NewGomegaWithT(t)
	sl := plugins.NewSecretLoader(nil, "test namespace")

	p := ProcessExporterMetrics{
		Tag:                   "process_metrics",
		ScrapeInterval:        "10",
		ProcfsPath:            "/host/proc",
		ProcessIncludePattern: "fluent.*",
		ProcessExcludePattern: "kworker.*",
		Metrics:               "cpu,memory",
	}

	expected := params.NewKVs()
	expected.Insert("Tag", "process_metrics")
	expected.Insert("scrape_interval", "10")
	expected.Insert("path.procfs", "/host/proc")
	expected.Insert("process_include_pattern", "fluent.*")
	expected.Insert("process_exclude_pattern", "kworker.*")
	expected.Insert("metrics", "cpu,memory")

	kvs, err := p.Params(sl)
	g.Expect(err).NotTo(HaveOccurred())
	g.Expect(kvs).To(Equal(expected))
}
