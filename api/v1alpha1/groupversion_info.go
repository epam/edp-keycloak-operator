// NOTE: Boilerplate only.  Ignore this file.

// Package v1alpha1 contains API Schema definitions for the v1 v1alpha1 API group
// +kubebuilder:object:generate=true
// +groupName=v1.edp.epam.com
package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

var (
	// GroupVersion is group version used to register these objects.
	GroupVersion = schema.GroupVersion{Group: "v1.edp.epam.com", Version: "v1alpha1"}

	// SchemeBuilder is used to add go types to the GroupVersionKind scheme.
	SchemeBuilder = runtime.NewSchemeBuilder(func(scheme *runtime.Scheme) error {
		metav1.AddToGroupVersion(scheme, GroupVersion)

		return nil
	})

	AddToScheme = SchemeBuilder.AddToScheme
)

const (
	ClusterKeycloakKind      = "ClusterKeycloak"
	ClusterKeycloakRealmKind = "ClusterKeycloakRealm"
)
