package common

// AllNamespaces is the allowedNamespaces entry that allows every namespace. It is valid only as the sole entry.
const AllNamespaces = "*"

// NamespaceName is a Kubernetes namespace name, or "*" in an allowedNamespaces list.
// The rule uses the CEL format library: Kubernetes 1.32 or later.
// +kubebuilder:validation:MaxLength=63
// +kubebuilder:validation:XValidation:rule="self == '*' || !format.dns1123Label().validate(self).hasValue()",message="must be \"*\" or a namespace name"
type NamespaceName string
