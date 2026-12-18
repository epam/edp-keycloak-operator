package objectmeta

import (
	"fmt"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// ManagementModeAnnotation limits what the operator may do with the Keycloak object of a resource.
const ManagementModeAnnotation = "edp.epam.com/management-mode"

// Mode is the value of ManagementModeAnnotation.
type Mode string

const (
	// ModeEnforce is the default without the annotation: the operator enforces the declared state.
	ModeEnforce Mode = ""

	// ModeCreateOnly creates a missing Keycloak object, but never changes an existing one.
	ModeCreateOnly Mode = "create-only"

	// ModePaused neither creates, changes nor deletes the Keycloak object.
	ModePaused Mode = "paused"
)

// GetMode returns the mode of the object. An unknown value is an error, so a typo never falls back to enforcing.
func GetMode(object metav1.Object) (Mode, error) {
	value, ok := object.GetAnnotations()[ManagementModeAnnotation]
	if !ok {
		return ModeEnforce, nil
	}

	switch mode := Mode(value); mode {
	case ModeCreateOnly, ModePaused:
		return mode, nil
	default:
		return "", fmt.Errorf("unsupported value %q of annotation %s, use %q or %q",
			value, ManagementModeAnnotation, ModeCreateOnly, ModePaused)
	}
}

// IsCreateOnly tells whether the object has a valid create-only mode.
func IsCreateOnly(object metav1.Object) bool {
	mode, err := GetMode(object)

	return err == nil && mode == ModeCreateOnly
}

// ModeChanged tells whether the mode annotation differs between two versions of an object.
func ModeChanged(oldObject, newObject metav1.Object) bool {
	return oldObject.GetAnnotations()[ManagementModeAnnotation] != newObject.GetAnnotations()[ManagementModeAnnotation]
}
