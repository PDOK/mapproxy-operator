// +kubebuilder:object:generate=true
// +groupName=pdok.nl
package v2

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

var (
	GroupVersion  = schema.GroupVersion{Group: "pdok.nl", Version: "v2"}
	SchemeBuilder = runtime.NewSchemeBuilder(addKnownTypes)
	GroupKind     = schema.GroupKind{Group: GroupVersion.Group, Kind: "WMTS"}
	AddToScheme   = SchemeBuilder.AddToScheme
	TypeMetaWMTS  = metav1.TypeMeta{
		Kind:       "WMTS",
		APIVersion: GroupVersion.String(),
	}
)

func addKnownTypes(scheme *runtime.Scheme) error {
	scheme.AddKnownTypes(GroupVersion, &WMTS{}, &WMTSList{})
	metav1.AddToGroupVersion(scheme, GroupVersion)
	return nil
}
