package output

import (
	"github.com/fluent/fluent-operator/v3/apis/fluentbit/v1alpha2/plugins"
	"github.com/fluent/fluent-operator/v3/apis/fluentbit/v1alpha2/plugins/params"
)

// +kubebuilder:object:generate:=true

// Azure Kusto is the Azure Data Explorer output plugin, allows you to ingest your records into an Azure Data Explorer cluster
// or a Microsoft Fabric Eventhouse through queued ingestion. <br />
// Each record is ingested as a JSON object with the record under logKey, plus the tag under tagKey and the timestamp under timeKey,
// so the table needs matching columns, e.g. `.create table FluentBit (log:dynamic, tag:string, timestamp:datetime)`,
// or an ingestion mapping set in ingestionMappingReference. <br />
// **For full documentation, refer to https://docs.fluentbit.io/manual/pipeline/outputs/azure_kusto**
// +kubebuilder:validation:XValidation:rule="(has(self.authType) && self.authType != 'service_principal') || (has(self.tenantID) && has(self.clientID) && has(self.clientSecret))",message="tenantID, clientID and clientSecret are required when authType is service_principal"
// +kubebuilder:validation:XValidation:rule="!has(self.authType) || self.authType != 'managed_identity' || has(self.clientID)",message="clientID is required when authType is managed_identity, set it to system for a system-assigned identity"
// +kubebuilder:validation:XValidation:rule="!has(self.authType) || self.authType != 'workload_identity' || (has(self.tenantID) && has(self.clientID))",message="tenantID and clientID are required when authType is workload_identity"
type AzureKusto struct {
	// Authentication method, defaults to service_principal.
	// service_principal requires tenantID, clientID and clientSecret.
	// managed_identity requires clientID, set to system for a system-assigned identity or to the client ID of a user-assigned identity.
	// workload_identity requires tenantID and clientID, and reads the federated token from workloadIdentityTokenFile.
	// +kubebuilder:validation:Enum:=service_principal;managed_identity;workload_identity
	AuthType string `json:"authType,omitempty"`
	// Microsoft Entra tenant ID of the application.
	// +kubebuilder:validation:MinLength=1
	TenantID string `json:"tenantID,omitempty"`
	// Client ID of the Microsoft Entra application or of the managed identity.
	// +kubebuilder:validation:MinLength=1
	ClientID string `json:"clientID,omitempty"`
	// Client secret of the Microsoft Entra application, used by service_principal.
	ClientSecret *plugins.Secret `json:"clientSecret,omitempty"`
	// Path of the federated token used by workload_identity,
	// defaults to /var/run/secrets/azure/tokens/azure-identity-token where the Azure Workload Identity webhook mounts it.
	WorkloadIdentityTokenFile string `json:"workloadIdentityTokenFile,omitempty"`
	// Ingestion endpoint of the cluster, e.g. https://ingest-mycluster.eastus.kusto.windows.net.
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:Pattern:="^https://\\S+$"
	IngestionEndpoint string `json:"ingestionEndpoint"`
	// Name of the database.
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:MinLength=1
	DatabaseName string `json:"databaseName"`
	// Name of the table the records are ingested into.
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:MinLength=1
	TableName string `json:"tableName"`
	// Name of a JSON ingestion mapping of the table that maps the ingested JSON to the table columns.
	IngestionMappingReference string `json:"ingestionMappingReference,omitempty"`
	// Key that holds the record in the ingested JSON, defaults to log.
	LogKey string `json:"logKey,omitempty"`
	// Add the tag of the record to the ingested JSON under tagKey, defaults to true.
	IncludeTagKey *bool `json:"includeTagKey,omitempty"`
	// Key that holds the tag when includeTagKey is enabled, defaults to tag.
	TagKey string `json:"tagKey,omitempty"`
	// Add the timestamp of the record to the ingested JSON under timeKey, defaults to true.
	IncludeTimeKey *bool `json:"includeTimeKey,omitempty"`
	// Key that holds the timestamp when includeTimeKey is enabled, defaults to timestamp.
	TimeKey string `json:"timeKey,omitempty"`
	// Timeout for connecting to the ingestion endpoint and the storage resources, e.g. 60 or 1m, defaults to 60 seconds.
	// +kubebuilder:validation:Pattern:="^\\d+(s|m|h|d)?$"
	IngestionEndpointConnectTimeout string `json:"ingestionEndpointConnectTimeout,omitempty"`
	// Gzip the payload sent to the cluster, defaults to true.
	CompressionEnabled *bool `json:"compressionEnabled,omitempty"`
	// Interval for refreshing the ingestion resources of the cluster, e.g. 3600 or 1h, defaults to 3600 seconds.
	// +kubebuilder:validation:Pattern:="^\\d+(s|m|h|d)?$"
	IngestionResourcesRefreshInterval string `json:"ingestionResourcesRefreshInterval,omitempty"`
	// Buffer the records in files under bufferDir and ingest a file when it reaches uploadFileSize or is older than uploadTimeout,
	// defaults to false.
	BufferingEnabled *bool `json:"bufferingEnabled,omitempty"`
	// Directory of the buffer files, defaults to /tmp/fluent-bit/azure-kusto/.
	// To keep the files across pod restarts, mount a volume through the volumes and volumesMounts of the FluentBit resource and point bufferDir to it.
	BufferDir string `json:"bufferDir,omitempty"`
	// Ingest a buffer file once it is older than this, even if it hasn't reached uploadFileSize, e.g. 30m, defaults to 30m.
	// +kubebuilder:validation:Pattern:="^\\d+(s|m|h|d)?$"
	UploadTimeout string `json:"uploadTimeout,omitempty"`
	// Size at which a buffer file is ingested, from 1M to 4G, defaults to 200M.
	// +kubebuilder:validation:Pattern:="^\\d+(k|K|KB|kb|m|M|MB|mb|g|G|GB|gb)?$"
	UploadFileSize string `json:"uploadFileSize,omitempty"`
	// Name of the subdirectory of bufferDir that holds the buffer files of this output, defaults to key.
	// Set a different value on each azureKusto output with buffering enabled.
	AzureKustoBufferKey string `json:"azureKustoBufferKey,omitempty"`
	// Maximum size of the buffer directory, defaults to 8G.
	// +kubebuilder:validation:Pattern:="^\\d+(k|K|KB|kb|m|M|MB|mb|g|G|GB|gb)?$"
	StoreDirLimitSize string `json:"storeDirLimitSize,omitempty"`
	// Delete a buffer file as soon as its blob is uploaded, before its ingestion is queued, defaults to false.
	BufferFileDeleteEarly *bool `json:"bufferFileDeleteEarly,omitempty"`
	// Buffer the records of all tags in a single file instead of one file per tag, defaults to true.
	// When enabled, the blobs are named with a random string of blobUriLength characters instead of the encoded tag.
	UnifyTag *bool `json:"unifyTag,omitempty"`
	// Length of the random string in the names of the blobs created when unifyTag is enabled, defaults to 64.
	// +kubebuilder:validation:Minimum:=1
	BlobURILength *int32 `json:"blobUriLength,omitempty"`
	// Number of failed attempts to ingest a buffer file after which it is given up, see deleteOnMaxUploadError, defaults to 3.
	// +kubebuilder:validation:Minimum:=1
	SchedulerMaxRetries *int32 `json:"schedulerMaxRetries,omitempty"`
	// Delete a buffer file that is given up after schedulerMaxRetries instead of keeping it on disk, defaults to false.
	DeleteOnMaxUploadError *bool `json:"deleteOnMaxUploadError,omitempty"`
	// I/O timeout of the requests to Azure when buffering is enabled, e.g. 60s, defaults to 60s.
	// +kubebuilder:validation:Pattern:="^\\d+(s|m|h|d)?$"
	IOTimeout string `json:"ioTimeout,omitempty"`
	// Limit of disk space the chunks of this output can use when filesystem storage is enabled, e.g. 5G.
	// +kubebuilder:validation:Pattern:="^\\d+(k|K|KB|kb|m|M|MB|mb|g|G|GB|gb)?$"
	TotalLimitSize string `json:"totalLimitSize,omitempty"`
	// Number of dedicated threads for this output, defaults to 0, so the records are flushed in the main thread.
	// +kubebuilder:validation:Minimum:=0
	Workers *int32 `json:"workers,omitempty"`
	// TLS settings of the connections to Azure. TLS is always enabled for this output.
	*plugins.TLS `json:"tls,omitempty"`
	// Include fluentbit networking options for this output-plugin
	*plugins.Networking `json:"networking,omitempty"`
}

// Name implement Section() method
func (*AzureKusto) Name() string {
	return "azure_kusto"
}

// Params implement Section() method
func (o *AzureKusto) Params(sl plugins.SecretLoader) (*params.KVs, error) {
	kvs := params.NewKVs()

	plugins.InsertKVString(kvs, "auth_type", o.AuthType)
	plugins.InsertKVString(kvs, "tenant_id", o.TenantID)
	plugins.InsertKVString(kvs, "client_id", o.ClientID)
	if err := plugins.InsertKVSecret(kvs, "client_secret", o.ClientSecret, sl); err != nil {
		return nil, err
	}
	plugins.InsertKVString(kvs, "workload_identity_token_file", o.WorkloadIdentityTokenFile)
	plugins.InsertKVString(kvs, "ingestion_endpoint", o.IngestionEndpoint)
	plugins.InsertKVString(kvs, "database_name", o.DatabaseName)
	plugins.InsertKVString(kvs, "table_name", o.TableName)
	plugins.InsertKVString(kvs, "ingestion_mapping_reference", o.IngestionMappingReference)
	plugins.InsertKVString(kvs, "log_key", o.LogKey)
	plugins.InsertKVField(kvs, "include_tag_key", o.IncludeTagKey)
	plugins.InsertKVString(kvs, "tag_key", o.TagKey)
	plugins.InsertKVField(kvs, "include_time_key", o.IncludeTimeKey)
	plugins.InsertKVString(kvs, "time_key", o.TimeKey)
	plugins.InsertKVString(kvs, "ingestion_endpoint_connect_timeout", o.IngestionEndpointConnectTimeout)
	plugins.InsertKVField(kvs, "compression_enabled", o.CompressionEnabled)
	plugins.InsertKVString(kvs, "ingestion_resources_refresh_interval", o.IngestionResourcesRefreshInterval)
	plugins.InsertKVField(kvs, "buffering_enabled", o.BufferingEnabled)
	plugins.InsertKVString(kvs, "buffer_dir", o.BufferDir)
	plugins.InsertKVString(kvs, "upload_timeout", o.UploadTimeout)
	plugins.InsertKVString(kvs, "upload_file_size", o.UploadFileSize)
	plugins.InsertKVString(kvs, "azure_kusto_buffer_key", o.AzureKustoBufferKey)
	plugins.InsertKVString(kvs, "store_dir_limit_size", o.StoreDirLimitSize)
	plugins.InsertKVField(kvs, "buffer_file_delete_early", o.BufferFileDeleteEarly)
	plugins.InsertKVField(kvs, "unify_tag", o.UnifyTag)
	plugins.InsertKVField(kvs, "blob_uri_length", o.BlobURILength)
	plugins.InsertKVField(kvs, "scheduler_max_retries", o.SchedulerMaxRetries)
	plugins.InsertKVField(kvs, "delete_on_max_upload_error", o.DeleteOnMaxUploadError)
	plugins.InsertKVString(kvs, "io_timeout", o.IOTimeout)
	plugins.InsertKVString(kvs, "storage.total_limit_size", o.TotalLimitSize)
	plugins.InsertKVField(kvs, "workers", o.Workers)

	if o.TLS != nil {
		tls, err := o.TLS.Params(sl)
		if err != nil {
			return nil, err
		}
		kvs.Merge(tls)
	}
	if o.Networking != nil {
		net, err := o.Networking.Params(sl)
		if err != nil {
			return nil, err
		}
		kvs.Merge(net)
	}

	return kvs, nil
}
