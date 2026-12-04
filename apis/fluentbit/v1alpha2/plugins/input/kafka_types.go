package input

import (
	"github.com/fluent/fluent-operator/v3/apis/fluentbit/v1alpha2/plugins"
	"github.com/fluent/fluent-operator/v3/apis/fluentbit/v1alpha2/plugins/params"
)

// +kubebuilder:object:generate:=true

// The Kafka input plugin subscribes to one or more Kafka topics and ingests the messages as records. <br />
// Every Fluent Bit pod that loads this input joins the same consumer group. In the default DaemonSet, each node
// becomes a consumer, nodes beyond the partition count sit idle, and the group rebalances whenever a node joins
// or leaves. Run it on a Collector or a dedicated FluentBit instead, by giving it labels that only the inputSelector
// of their ClusterFluentBitConfig matches. <br />
// **For full documentation, refer to https://docs.fluentbit.io/manual/pipeline/inputs/kafka**
type Kafka struct {
	// Tag name associated to all records coming from this plugin.
	Tag string `json:"tag,omitempty"`
	// Single entry or list of comma-separated Kafka brokers, e.g: 192.168.1.3:9092,192.168.1.4:9092.
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:MinLength=1
	Brokers string `json:"brokers"`
	// Single entry or list of comma-separated topics that Fluent Bit will subscribe to.
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:MinLength=1
	Topics string `json:"topics"`
	// Kafka consumer group ID, defaults to fluent-bit.
	GroupID string `json:"groupId,omitempty"`
	// Kafka client ID, defaults to fluent-bit.
	ClientID string `json:"clientId,omitempty"`
	// Format of the message payload. none stores the payload as a string, json parses it into a map
	// and falls back to a string if it is not valid JSON. Defaults to none.
	// +kubebuilder:validation:Enum:=none;json
	Format string `json:"format,omitempty"`
	// Time in milliseconds between checks for new messages, defaults to 500.
	// +kubebuilder:validation:Minimum:=1
	PollMs *int32 `json:"pollMs,omitempty"`
	// Timeout in milliseconds for each Kafka consumer poll, defaults to 1.
	// Only takes effect when threaded is enabled. A higher value, such as 1.5x to 2x rdkafka.fetch.wait.max.ms,
	// lets the consumer benefit from Kafka's batching.
	// +kubebuilder:validation:Minimum:=0
	PollTimeoutMs *int32 `json:"pollTimeoutMs,omitempty"`
	// Maximum amount of data fetched from Kafka and ingested in one poll, defaults to 4M.
	// Set it to 0 for no limit.
	// +kubebuilder:validation:Pattern:="^\\d+(k|K|KB|kb|m|M|MB|mb|g|G|GB|gb)?$"
	BufferMaxSize string `json:"bufferMaxSize,omitempty"`
	// Rely on Kafka auto-commit and commit messages in batches instead of committing each message, defaults to false.
	EnableAutoCommit *bool `json:"enableAutoCommit,omitempty"`
	// Run the input in its own thread instead of the main event loop, see pollTimeoutMs.
	Threaded *bool `json:"threaded,omitempty"`
	// Librdkafka properties of the consumer, for example auto.offset.reset or security.protocol.
	Rdkafka map[string]string `json:"rdkafka,omitempty"`
	// Librdkafka properties whose values are read from a Secret, for example sasl.username or sasl.password.
	// A property set in both rdkafka and rdkafkaSecrets takes its value from rdkafkaSecrets.
	RdkafkaSecrets map[string]plugins.Secret `json:"rdkafkaSecrets,omitempty"`
	// Limit of memory the input can use for records that are not flushed yet, e.g. 50M.
	// When the limit is reached, the input stops polling Kafka until the records are flushed.
	// If it stops for longer than the consumer's max.poll.interval.ms, 5 minutes by default, the consumer leaves the group
	// and the group rebalances, so raise rdkafka.max.poll.interval.ms if the outputs can fall behind for longer.
	// Only applies to memory buffering.
	// +kubebuilder:validation:Pattern:="^\\d+(k|K|KB|kb|m|M|MB|mb|g|G|GB|gb)?$"
	MemBufLimit string `json:"memBufLimit,omitempty"`
	// Buffering mechanism of the input, memory or filesystem, defaults to memory.
	// Filesystem buffering requires storage.path to be set in the service.
	// +kubebuilder:validation:Enum:=filesystem;memory
	StorageType string `json:"storageType,omitempty"`
	// Pause the input, so it stops polling Kafka, when the number of chunks loaded in memory reaches
	// storage.max_chunks_up of the service. Only applies to filesystem buffering, defaults to off.
	// A pause longer than max.poll.interval.ms makes the consumer leave the group, see memBufLimit.
	// +kubebuilder:validation:Enum:=on;off
	PauseOnChunksOverlimit string `json:"pauseOnChunksOverlimit,omitempty"`
}

func (*Kafka) Name() string {
	return "kafka"
}

// Params implement Section() method
func (k *Kafka) Params(sl plugins.SecretLoader) (*params.KVs, error) {
	kvs := params.NewKVs()

	plugins.InsertKVString(kvs, "tag", k.Tag)
	plugins.InsertKVString(kvs, "brokers", k.Brokers)
	plugins.InsertKVString(kvs, "topics", k.Topics)
	plugins.InsertKVString(kvs, "group_id", k.GroupID)
	plugins.InsertKVString(kvs, "client_id", k.ClientID)
	plugins.InsertKVString(kvs, "format", k.Format)
	plugins.InsertKVField(kvs, "poll_ms", k.PollMs)
	plugins.InsertKVField(kvs, "poll_timeout_ms", k.PollTimeoutMs)
	plugins.InsertKVString(kvs, "buffer_max_size", k.BufferMaxSize)
	plugins.InsertKVField(kvs, "enable_auto_commit", k.EnableAutoCommit)
	plugins.InsertKVField(kvs, "threaded", k.Threaded)

	if err := plugins.InsertKVRdkafka(kvs, k.Rdkafka, k.RdkafkaSecrets, sl); err != nil {
		return nil, err
	}

	plugins.InsertKVString(kvs, "mem_buf_limit", k.MemBufLimit)
	plugins.InsertKVString(kvs, "storage.type", k.StorageType)
	plugins.InsertKVString(kvs, "storage.pause_on_chunks_overlimit", k.PauseOnChunksOverlimit)

	return kvs, nil
}
