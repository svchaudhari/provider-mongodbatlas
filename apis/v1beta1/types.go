/*
Copyright 2022 Upbound Inc.
*/

package v1beta1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	xpv1 "github.com/crossplane/crossplane-runtime/apis/common/v1"
)

// AWSSecretsManagerReference holds configuration for AWS Secrets Manager storage.
type AWSSecretsManagerReference struct {
	// Region is the AWS region where the secret is stored
	Region string `json:"region"`

	// SecretName is the name or ARN of the secret in AWS Secrets Manager
	SecretName string `json:"secretName"`

	// SecretKey is the key within the JSON secret (optional, defaults to "credentials")
	// +optional
	SecretKey *string `json:"secretKey,omitempty"`

	// KMSKeyID is the AWS KMS key ID for decryption (optional)
	// +optional
	KMSKeyID *string `json:"kmsKeyId,omitempty"`
}

// AWSCredentialsSource contains AWS credential source details.
type AWSCredentialsSource struct {
	// SecretsManager holds configuration for retrieving credentials from AWS Secrets Manager
	// +optional
	SecretsManager *AWSSecretsManagerReference `json:"secretsManager,omitempty"`
}

// A ProviderConfigSpec defines the desired state of a ProviderConfig.
type ProviderConfigSpec struct {
	// Credentials required to authenticate to this provider.
	Credentials ProviderCredentials `json:"credentials"`
}

// ProviderCredentials required to authenticate.
type ProviderCredentials struct {
	// Source of the provider credentials.
	// +kubebuilder:validation:Enum=None;Secret;InjectedIdentity;Environment;Filesystem;AWS
	Source xpv1.CredentialsSource `json:"source"`

	// CommonCredentialSelectors for Kubernetes-based credential sources
	// +optional
	xpv1.CommonCredentialSelectors `json:",inline"`

	// AWS holds configuration for AWS-based credential sources
	// Required when source is "AWS"
	// +optional
	AWS *AWSCredentialsSource `json:"aws,omitempty"`
}

// A ProviderConfigStatus reflects the observed state of a ProviderConfig.
type ProviderConfigStatus struct {
	xpv1.ProviderConfigStatus `json:",inline"`
}

// +kubebuilder:object:root=true

// A ProviderConfig configures a MongoDBAtlas provider.
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="AGE",type="date",JSONPath=".metadata.creationTimestamp"
// +kubebuilder:printcolumn:name="SECRET-NAME",type="string",JSONPath=".spec.credentials.secretRef.name",priority=1
// +kubebuilder:printcolumn:name="AWS-SECRET",type="string",JSONPath=".spec.credentials.aws.secretsManager.secretName",priority=1
// +kubebuilder:resource:scope=Cluster
// +kubebuilder:resource:scope=Cluster,categories={crossplane,provider,mongodbatlas}
type ProviderConfig struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   ProviderConfigSpec   `json:"spec"`
	Status ProviderConfigStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// ProviderConfigList contains a list of ProviderConfig.
type ProviderConfigList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []ProviderConfig `json:"items"`
}

// +kubebuilder:object:root=true

// A ProviderConfigUsage indicates that a resource is using a ProviderConfig.
// +kubebuilder:printcolumn:name="AGE",type="date",JSONPath=".metadata.creationTimestamp"
// +kubebuilder:printcolumn:name="CONFIG-NAME",type="string",JSONPath=".providerConfigRef.name"
// +kubebuilder:printcolumn:name="RESOURCE-KIND",type="string",JSONPath=".resourceRef.kind"
// +kubebuilder:printcolumn:name="RESOURCE-NAME",type="string",JSONPath=".resourceRef.name"
// +kubebuilder:resource:scope=Cluster,categories={crossplane,provider,mongodbatlas}
type ProviderConfigUsage struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	xpv1.ProviderConfigUsage `json:",inline"`
}

// +kubebuilder:object:root=true

// ProviderConfigUsageList contains a list of ProviderConfigUsage
type ProviderConfigUsageList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []ProviderConfigUsage `json:"items"`
}
