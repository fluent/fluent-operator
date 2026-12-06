package output

import (
	"testing"

	"github.com/fluent/fluent-operator/v3/apis/fluentbit/v1alpha2/plugins"
	"github.com/fluent/fluent-operator/v3/apis/fluentbit/v1alpha2/plugins/params"
	. "github.com/onsi/gomega"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
)

func azureKustoSecretLoader() plugins.SecretLoader {
	secret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: "kusto-credentials", Namespace: "test namespace"},
		Data: map[string][]byte{
			"client-secret": []byte("app-secret\n"),
		},
	}
	return plugins.NewSecretLoader(fake.NewClientBuilder().WithObjects(secret).Build(), "test namespace")
}

func azureKustoSecretRef(key string) *plugins.Secret {
	return &plugins.Secret{ValueFrom: plugins.ValueSource{
		SecretKeyRef: corev1.SecretKeySelector{
			LocalObjectReference: corev1.LocalObjectReference{Name: "kusto-credentials"},
			Key:                  key,
		},
	}}
}

func TestOutput_AzureKusto_Params(t *testing.T) {
	g := NewGomegaWithT(t)

	o := AzureKusto{
		AuthType:                          "service_principal",
		TenantID:                          "tenant",
		ClientID:                          "client",
		ClientSecret:                      azureKustoSecretRef("client-secret"),
		IngestionEndpoint:                 "https://ingest-logs.eastus.kusto.windows.net",
		DatabaseName:                      "observability",
		TableName:                         "FluentBit",
		IngestionMappingReference:         "fluentbit_mapping",
		LogKey:                            "record",
		IncludeTagKey:                     new(true),
		TagKey:                            "fluent_tag",
		IncludeTimeKey:                    new(true),
		TimeKey:                           "ingested_at",
		IngestionEndpointConnectTimeout:   "30s",
		CompressionEnabled:                new(true),
		IngestionResourcesRefreshInterval: "1h",
		BufferingEnabled:                  new(true),
		BufferDir:                         "/var/lib/fluent-bit/azure-kusto/",
		UploadTimeout:                     "5m",
		UploadFileSize:                    "100M",
		AzureKustoBufferKey:               "kusto-logs",
		StoreDirLimitSize:                 "16G",
		BufferFileDeleteEarly:             new(true),
		UnifyTag:                          new(true),
		BlobURILength:                     new(int32(128)),
		SchedulerMaxRetries:               new(int32(5)),
		DeleteOnMaxUploadError:            new(true),
		IOTimeout:                         "2m",
		TotalLimitSize:                    "5G",
		Workers:                           new(int32(2)),
		TLS: &plugins.TLS{
			Verify: new(true),
			CAFile: "/etc/ssl/certs/proxy-ca.crt",
		},
		Networking: &plugins.Networking{
			ProxyEnvIgnore: new(true),
		},
	}

	expected := params.NewKVs()
	expected.Insert("auth_type", "service_principal")
	expected.Insert("tenant_id", "tenant")
	expected.Insert("client_id", "client")
	expected.Insert("client_secret", "app-secret")
	expected.Insert("ingestion_endpoint", "https://ingest-logs.eastus.kusto.windows.net")
	expected.Insert("database_name", "observability")
	expected.Insert("table_name", "FluentBit")
	expected.Insert("ingestion_mapping_reference", "fluentbit_mapping")
	expected.Insert("log_key", "record")
	expected.Insert("include_tag_key", "true")
	expected.Insert("tag_key", "fluent_tag")
	expected.Insert("include_time_key", "true")
	expected.Insert("time_key", "ingested_at")
	expected.Insert("ingestion_endpoint_connect_timeout", "30s")
	expected.Insert("compression_enabled", "true")
	expected.Insert("ingestion_resources_refresh_interval", "1h")
	expected.Insert("buffering_enabled", "true")
	expected.Insert("buffer_dir", "/var/lib/fluent-bit/azure-kusto/")
	expected.Insert("upload_timeout", "5m")
	expected.Insert("upload_file_size", "100M")
	expected.Insert("azure_kusto_buffer_key", "kusto-logs")
	expected.Insert("store_dir_limit_size", "16G")
	expected.Insert("buffer_file_delete_early", "true")
	expected.Insert("unify_tag", "true")
	expected.Insert("blob_uri_length", "128")
	expected.Insert("scheduler_max_retries", "5")
	expected.Insert("delete_on_max_upload_error", "true")
	expected.Insert("io_timeout", "2m")
	expected.Insert("storage.total_limit_size", "5G")
	expected.Insert("workers", "2")
	expected.Insert("tls", "On")
	expected.Insert("tls.verify", "true")
	expected.Insert("tls.ca_file", "/etc/ssl/certs/proxy-ca.crt")
	expected.Insert("net.proxy_env_ignore", "true")

	kvs, err := o.Params(azureKustoSecretLoader())
	g.Expect(err).NotTo(HaveOccurred())
	g.Expect(kvs).To(Equal(expected))
	g.Expect(o.Name()).To(Equal("azure_kusto"))
}

func TestOutput_AzureKusto_ParamsOnlySetFields(t *testing.T) {
	g := NewGomegaWithT(t)

	sl := plugins.NewSecretLoader(nil, "test namespace")

	o := AzureKusto{
		AuthType:           "workload_identity",
		TenantID:           "tenant",
		ClientID:           "client",
		IngestionEndpoint:  "https://ingest-logs.eastus.kusto.windows.net",
		DatabaseName:       "observability",
		TableName:          "FluentBit",
		IncludeTagKey:      new(false),
		IncludeTimeKey:     new(false),
		CompressionEnabled: new(false),
		UnifyTag:           new(false),
		Workers:            new(int32(0)),
	}

	expected := params.NewKVs()
	expected.Insert("auth_type", "workload_identity")
	expected.Insert("tenant_id", "tenant")
	expected.Insert("client_id", "client")
	expected.Insert("ingestion_endpoint", "https://ingest-logs.eastus.kusto.windows.net")
	expected.Insert("database_name", "observability")
	expected.Insert("table_name", "FluentBit")
	expected.Insert("include_tag_key", "false")
	expected.Insert("include_time_key", "false")
	expected.Insert("compression_enabled", "false")
	expected.Insert("unify_tag", "false")
	expected.Insert("workers", "0")

	kvs, err := o.Params(sl)
	g.Expect(err).NotTo(HaveOccurred())
	g.Expect(kvs).To(Equal(expected))
}

func TestOutput_AzureKusto_ParamsMissingClientSecretKey(t *testing.T) {
	g := NewGomegaWithT(t)

	o := AzureKusto{
		TenantID:          "tenant",
		ClientID:          "client",
		ClientSecret:      azureKustoSecretRef("missing"),
		IngestionEndpoint: "https://ingest-logs.eastus.kusto.windows.net",
		DatabaseName:      "observability",
		TableName:         "FluentBit",
	}

	kvs, err := o.Params(azureKustoSecretLoader())
	g.Expect(err).To(MatchError(&plugins.KeyNotFoundError{Key: "missing"}))
	g.Expect(kvs).To(BeNil())
}
