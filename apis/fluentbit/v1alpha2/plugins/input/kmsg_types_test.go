package input

import (
	"testing"

	"github.com/fluent/fluent-operator/v3/apis/fluentbit/v1alpha2/plugins"
	"github.com/fluent/fluent-operator/v3/apis/fluentbit/v1alpha2/plugins/params"
	. "github.com/onsi/gomega"
)

func TestKmsg_Name(t *testing.T) {
	g := NewGomegaWithT(t)
	kmsg := Kmsg{}
	g.Expect(kmsg.Name()).To(Equal("kmsg"))
}

func TestKmsg_Params(t *testing.T) {
	g := NewGomegaWithT(t)
	sl := plugins.NewSecretLoader(nil, "test namespace")

	kmsg := Kmsg{
		Tag:       "kernel",
		PrioLevel: new(int32(4)),
		Threaded:  new(true),
	}

	expected := params.NewKVs()
	expected.Insert("Tag", "kernel")
	expected.Insert("Prio_Level", "4")
	expected.Insert("Threaded", "true")

	kvs, err := kmsg.Params(sl)
	g.Expect(err).NotTo(HaveOccurred())
	g.Expect(kvs).To(Equal(expected))
}

func TestKmsg_ParamsEmpty(t *testing.T) {
	g := NewGomegaWithT(t)
	sl := plugins.NewSecretLoader(nil, "test namespace")

	kvs, err := (&Kmsg{}).Params(sl)
	g.Expect(err).NotTo(HaveOccurred())
	g.Expect(kvs).To(Equal(params.NewKVs()))
}
