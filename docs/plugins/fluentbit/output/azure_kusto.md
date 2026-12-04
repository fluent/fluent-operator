# AzureKusto

Azure Kusto is the Azure Data Explorer output plugin, allows you to ingest your records into an Azure Data Explorer cluster or a Microsoft Fabric Eventhouse through queued ingestion. <br /> Each record is ingested as a JSON object with the record under logKey, plus the tag under tagKey and the timestamp under timeKey, so the table needs matching columns, e.g. `.create table FluentBit (log:dynamic, tag:string, timestamp:datetime)`, or an ingestion mapping set in ingestionMappingReference. <br /> **For full documentation, refer to https://docs.fluentbit.io/manual/pipeline/outputs/azure_kusto**


| Field | Description | Scheme |
| ----- | ----------- | ------ |
| authType | Authentication method, defaults to service_principal. service_principal requires tenantID, clientID and clientSecret. managed_identity requires clientID, set to system for a system-assigned identity or to the client ID of a user-assigned identity. workload_identity requires tenantID and clientID, and reads the federated token from workloadIdentityTokenFile. | string |
| tenantID | Microsoft Entra tenant ID of the application. | string |
| clientID | Client ID of the Microsoft Entra application or of the managed identity. | string |
| clientSecret | Client secret of the Microsoft Entra application, used by service_principal. | *[plugins.Secret](../secret.md) |
| workloadIdentityTokenFile | Path of the federated token used by workload_identity, defaults to /var/run/secrets/azure/tokens/azure-identity-token where the Azure Workload Identity webhook mounts it. | string |
| ingestionEndpoint | Ingestion endpoint of the cluster, e.g. https://ingest-mycluster.eastus.kusto.windows.net. | string |
| databaseName | Name of the database. | string |
| tableName | Name of the table the records are ingested into. | string |
| ingestionMappingReference | Name of a JSON ingestion mapping of the table that maps the ingested JSON to the table columns. | string |
| logKey | Key that holds the record in the ingested JSON, defaults to log. | string |
| includeTagKey | Add the tag of the record to the ingested JSON under tagKey, defaults to true. | *bool |
| tagKey | Key that holds the tag when includeTagKey is enabled, defaults to tag. | string |
| includeTimeKey | Add the timestamp of the record to the ingested JSON under timeKey, defaults to true. | *bool |
| timeKey | Key that holds the timestamp when includeTimeKey is enabled, defaults to timestamp. | string |
| ingestionEndpointConnectTimeout | Timeout for connecting to the ingestion endpoint and the storage resources, e.g. 60 or 1m, defaults to 60 seconds. | string |
| compressionEnabled | Gzip the payload sent to the cluster, defaults to true. | *bool |
| ingestionResourcesRefreshInterval | Interval for refreshing the ingestion resources of the cluster, e.g. 3600 or 1h, defaults to 3600 seconds. | string |
| bufferingEnabled | Buffer the records in files under bufferDir and ingest a file when it reaches uploadFileSize or is older than uploadTimeout, defaults to false. | *bool |
| bufferDir | Directory of the buffer files, defaults to /tmp/fluent-bit/azure-kusto/. To keep the files across pod restarts, mount a volume through the volumes and volumesMounts of the FluentBit resource and point bufferDir to it. | string |
| uploadTimeout | Ingest a buffer file once it is older than this, even if it hasn't reached uploadFileSize, e.g. 30m, defaults to 30m. | string |
| uploadFileSize | Size at which a buffer file is ingested, from 1M to 4G, defaults to 200M. | string |
| azureKustoBufferKey | Name of the subdirectory of bufferDir that holds the buffer files of this output, defaults to key. Set a different value on each azureKusto output with buffering enabled. | string |
| storeDirLimitSize | Maximum size of the buffer directory, defaults to 8G. | string |
| bufferFileDeleteEarly | Delete a buffer file as soon as its blob is uploaded, before its ingestion is queued, defaults to false. | *bool |
| unifyTag | Buffer the records of all tags in a single file instead of one file per tag, defaults to true. When enabled, the blobs are named with a random string of blobUriLength characters instead of the encoded tag. | *bool |
| blobUriLength | Length of the random string in the names of the blobs created when unifyTag is enabled, defaults to 64. | *int32 |
| schedulerMaxRetries | Number of failed attempts to ingest a buffer file after which it is given up, see deleteOnMaxUploadError, defaults to 3. | *int32 |
| deleteOnMaxUploadError | Delete a buffer file that is given up after schedulerMaxRetries instead of keeping it on disk, defaults to false. | *bool |
| ioTimeout | I/O timeout of the requests to Azure when buffering is enabled, e.g. 60s, defaults to 60s. | string |
| totalLimitSize | Limit of disk space the chunks of this output can use when filesystem storage is enabled, e.g. 5G. | string |
| workers | Number of dedicated threads for this output, defaults to 0, so the records are flushed in the main thread. | *int32 |
| tls | TLS settings of the connections to Azure. TLS is always enabled for this output. | *[plugins.TLS](../tls.md) |
| networking | Include fluentbit networking options for this output-plugin | *[plugins.Networking](../net.md) |
