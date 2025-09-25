package v1alpha1

import (
	"reflect"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	xpv1 "github.com/crossplane/crossplane-runtime/apis/common/v1"
)

// CredentialsSource constants
const (
	CredentialsSourceAWS xpv1.CredentialsSource = "AWS"
)

// AWSSecretsManagerReference holds AWS Secrets Manager config
type AWSSecretsManagerReference struct {
	Region     string  `json:"region"`
	SecretName *string `json:"secretName,omitempty"`
	KMSKeyID   *string `json:"kmsKeyId,omitempty"`
	SecretKey  *string `json:"secretKey,omitempty"`
}

// AWSCredentialsSource contains AWS credential source details.
type AWSCredentialsSource struct {
	SecretsManager *AWSSecretsManagerReference `json:"secretsManager,omitempty"`
}

// ProviderCredentials holds credentials source details.
type ProviderCredentials struct {
	Source xpv1.CredentialsSource `json:"source"`
	AWS    *AWSCredentialsSource  `json:"aws,omitempty"`
}

// ProviderConfigSpec defines the desired state of ProviderConfig
type ProviderConfigSpec struct {
	Credentials ProviderCredentials `json:"credentials"`
}

// ProviderConfigStatus represents the observed state of ProviderConfig
type ProviderConfigStatus struct {
	xpv1.ProviderConfigStatus `json:",inline"`
}

// +kubebuilder:object:root=true
// +kubebuilder:storageversion
// +kubebuilder:subresource:status
// +kubebuilder:resource:scope=Cluster,categories={crossplane,provider,mongodb}
type ProviderConfig struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   ProviderConfigSpec   `json:"spec"`
	Status ProviderConfigStatus `json:"status,omitempty"`
}

// Condition helpers
func (pc *ProviderConfig) GetCondition(ct xpv1.ConditionType) xpv1.Condition { return pc.Status.GetCondition(ct) }
func (pc *ProviderConfig) SetConditions(c ...xpv1.Condition)                 { pc.Status.SetConditions(c...) }
func (pc *ProviderConfig) GetUsers() int64                                   { return pc.Status.Users }
func (pc *ProviderConfig) SetUsers(i int64)                                  { pc.Status.Users = i }

// +kubebuilder:object:root=true
type ProviderConfigList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []ProviderConfig `json:"items"`
}

// Kind metadata
var (
	ProviderConfigKind             = reflect.TypeOf(ProviderConfig{}).Name()
	ProviderConfigGroupKind        = Group + "/" + ProviderConfigKind
	ProviderConfigKindAPIVersion   = ProviderConfigKind + "." + SchemeGroupVersion.String()
	ProviderConfigGroupVersionKind = SchemeGroupVersion.WithKind(ProviderConfigKind)
)

func init() {
	SchemeBuilder.Register(&ProviderConfig{}, &ProviderConfigList{})
}
