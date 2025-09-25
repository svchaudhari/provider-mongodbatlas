package v1alpha1

import (
	"reflect"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	xpv1 "github.com/crossplane/crossplane-runtime/apis/common/v1"
	"github.com/crossplane/crossplane-runtime/pkg/resource"
)

// +kubebuilder:object:root=true
// +kubebuilder:storageversion
// +kubebuilder:resource:scope=Cluster,categories={crossplane,provider,mongodb}
type ProviderConfigUsage struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	ProviderConfigReference *xpv1.Reference     `json:"providerConfigReference,omitempty"`
	ResourceReference       xpv1.TypedReference `json:"resourceReference"`
}

// Interface implementations
func (u *ProviderConfigUsage) GetProviderConfigReference() xpv1.Reference {
	if u.ProviderConfigReference == nil {
		return xpv1.Reference{}
	}
	return *u.ProviderConfigReference
}
func (u *ProviderConfigUsage) SetProviderConfigReference(r xpv1.Reference) { u.ProviderConfigReference = &r }
func (u *ProviderConfigUsage) GetResourceReference() xpv1.TypedReference   { return u.ResourceReference }
func (u *ProviderConfigUsage) SetResourceReference(r xpv1.TypedReference)  { u.ResourceReference = r }

// +kubebuilder:object:root=true
type ProviderConfigUsageList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []ProviderConfigUsage `json:"items"`
}

func (ul *ProviderConfigUsageList) GetItems() []resource.ProviderConfigUsage {
	items := make([]resource.ProviderConfigUsage, len(ul.Items))
	for i := range ul.Items {
		items[i] = &ul.Items[i]
	}
	return items
}

// Kind metadata
var (
	ProviderConfigUsageKind             = reflect.TypeOf(ProviderConfigUsage{}).Name()
	ProviderConfigUsageGroupKind        = Group + "/" + ProviderConfigUsageKind
	ProviderConfigUsageKindAPIVersion   = ProviderConfigUsageKind + "." + SchemeGroupVersion.String()
	ProviderConfigUsageGroupVersionKind = SchemeGroupVersion.WithKind(ProviderConfigUsageKind)

	ProviderConfigUsageListKind             = reflect.TypeOf(ProviderConfigUsageList{}).Name()
	ProviderConfigUsageListGroupKind        = Group + "/" + ProviderConfigUsageListKind
	ProviderConfigUsageListKindAPIVersion   = ProviderConfigUsageListKind + "." + SchemeGroupVersion.String()
	ProviderConfigUsageListGroupVersionKind = SchemeGroupVersion.WithKind(ProviderConfigUsageListKind)
)

func init() {
	SchemeBuilder.Register(&ProviderConfigUsage{}, &ProviderConfigUsageList{})
}
