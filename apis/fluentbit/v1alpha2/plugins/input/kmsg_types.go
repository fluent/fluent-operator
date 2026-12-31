package input

import (
	"github.com/fluent/fluent-operator/v3/apis/fluentbit/v1alpha2/plugins"
	"github.com/fluent/fluent-operator/v3/apis/fluentbit/v1alpha2/plugins/params"
)

// +kubebuilder:object:generate:=true

// The kmsg input plugin reads the Linux kernel log buffer from /dev/kmsg. <br />
// /dev/kmsg has to be mounted into the Fluent Bit pods through the FluentBit `volumes` and `volumesMounts`,
// and reading it usually needs a privileged container (`containerSecurityContext`). <br />
// **For full documentation, refer to https://docs.fluentbit.io/manual/pipeline/inputs/kernel-logs**
type Kmsg struct {
	// Tag name associated to all records coming from this plugin.
	Tag string `json:"tag,omitempty"`
	// PrioLevel drops kernel messages with a priority higher than this value (0 emerg to 7 debug).
	// The default of 8 keeps every message.
	// +kubebuilder:validation:Minimum:=0
	// +kubebuilder:validation:Maximum:=8
	PrioLevel *int32 `json:"prioLevel,omitempty"`
	// Threaded mechanism allows input plugin to run in a separate thread which helps to desaturate the main pipeline.
	Threaded *bool `json:"threaded,omitempty"`
}

func (*Kmsg) Name() string {
	return "kmsg"
}

func (k *Kmsg) Params(_ plugins.SecretLoader) (*params.KVs, error) {
	kvs := params.NewKVs()

	plugins.InsertKVString(kvs, "Tag", k.Tag)
	plugins.InsertKVField(kvs, "Prio_Level", k.PrioLevel)
	plugins.InsertKVField(kvs, "Threaded", k.Threaded)

	return kvs, nil
}
