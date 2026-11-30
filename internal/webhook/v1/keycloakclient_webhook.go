package v1

import (
	"context"
	"fmt"

	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/webhook"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	keycloakApi "github.com/epam/edp-keycloak-operator/api/v1"
	"github.com/epam/edp-keycloak-operator/pkg/clusterref"
)

// log is for logging in this package.
var keycloakclientlog = logf.Log.WithName("keycloakclient-resource")

// SetupKeycloakClientWebhookWithManager registers the webhook for KeycloakClient in the manager.
// refs is required.
func SetupKeycloakClientWebhookWithManager(mgr ctrl.Manager, refs *clusterref.Resolver) error {
	if refs == nil {
		return clusterref.ErrResolverRequired
	}

	return ctrl.NewWebhookManagedBy(mgr).For(&keycloakApi.KeycloakClient{}).
		WithDefaulter(&KeycloakClientCustomDefaulter{}).
		WithValidator(NewKeycloakClientCustomValidator(refs)).
		Complete()
}

// +kubebuilder:webhook:path=/mutate-v1-edp-epam-com-v1-keycloakclient,mutating=true,failurePolicy=fail,sideEffects=None,groups=v1.edp.epam.com,resources=keycloakclients,verbs=create;update,versions=v1,name=mkeycloakclient-v1.kb.io,admissionReviewVersions=v1

// KeycloakClientCustomDefaulter struct is responsible for setting default values on the custom resource of the
// Kind KeycloakClient when those are created or updated.
type KeycloakClientCustomDefaulter struct {
	// TODO(user): Add more fields as needed for defaulting
}

var _ webhook.CustomDefaulter = &KeycloakClientCustomDefaulter{}

// Default implements webhook.CustomDefaulter so a webhook will be registered for the Kind KeycloakClient.
func (d *KeycloakClientCustomDefaulter) Default(_ context.Context, obj runtime.Object) error {
	keycloakclient, ok := obj.(*keycloakApi.KeycloakClient)

	if !ok {
		return fmt.Errorf("expected a KeycloakClient object but got %T", obj)
	}

	keycloakclientlog.Info("Defaulting for KeycloakClient", "name", keycloakclient.GetName())

	updated := d.applyDefaults(keycloakclient)

	if updated {
		keycloakclientlog.Info("Applied defaults to KeycloakClient", "name", keycloakclient.GetName())
	}

	return nil
}

const (
	ClientAttributeLogoutRedirectUris         = "post.logout.redirect.uris"
	ClientAttributeLogoutRedirectUrisDefValue = "+"
)

// applyDefaults applies default values to KeycloakClient.
func (r *KeycloakClientCustomDefaulter) applyDefaults(keycloakClient *keycloakApi.KeycloakClient) bool {
	if keycloakClient.Spec.Attributes == nil {
		keycloakClient.Spec.Attributes = make(map[string]string)
	}

	updated := false

	if _, ok := keycloakClient.Spec.Attributes[ClientAttributeLogoutRedirectUris]; !ok {
		// set default value for logout redirect uris to "+" is required for correct logout from keycloak
		keycloakClient.Spec.Attributes[ClientAttributeLogoutRedirectUris] = ClientAttributeLogoutRedirectUrisDefValue
		updated = true
	}

	if keycloakClient.Spec.WebOrigins == nil && keycloakClient.Spec.WebUrl != "" {
		keycloakClient.Spec.WebOrigins = &[]string{keycloakClient.Spec.WebUrl}

		updated = true
	}

	if migrated := r.migrateClientRoles(keycloakClient); migrated {
		updated = true
	}

	if keycloakClient.Spec.ServiceAccount != nil {
		if migrated := r.migrateServiceAccountAttributes(keycloakClient); migrated {
			updated = true
		}
	}

	return updated
}

// migrateClientRoles migrates ClientRoles to ClientRolesV2 format.
// This function converts the old string-based client roles to the new ClientRole struct format.
// It only performs migration if ClientRolesV2 is empty and ClientRoles is not empty.
func (r *KeycloakClientCustomDefaulter) migrateClientRoles(keycloakClient *keycloakApi.KeycloakClient) bool {
	if len(keycloakClient.Spec.ClientRolesV2) == 0 && len(keycloakClient.Spec.ClientRoles) > 0 {
		keycloakclientlog.Info("Migrating ClientRoles to ClientRolesV2",
			"name", keycloakClient.GetName(),
			"roleCount", len(keycloakClient.Spec.ClientRoles))

		// Convert string-based roles to ClientRole structs
		for _, roleName := range keycloakClient.Spec.ClientRoles {
			clientRole := keycloakApi.ClientRole{
				Name: roleName,
				// Composite field is left empty as it wasn't available in the old format
			}
			keycloakClient.Spec.ClientRolesV2 = append(keycloakClient.Spec.ClientRolesV2, clientRole)
		}

		// Keep the original ClientRoles field for backward compatibility
		// keycloakClient.Spec.ClientRoles remains unchanged

		return true
	}

	return false
}

// migrateServiceAccountAttributes migrates Attributes to AttributesV2 format.
// This function converts the old string-based attributes to the new []string format.
// It only performs migration if AttributesV2 is empty and Attributes is not empty.
func (r *KeycloakClientCustomDefaulter) migrateServiceAccountAttributes(keycloakClient *keycloakApi.KeycloakClient) bool {
	if len(keycloakClient.Spec.ServiceAccount.AttributesV2) == 0 && len(keycloakClient.Spec.ServiceAccount.Attributes) > 0 {
		keycloakclientlog.Info("Migrating ServiceAccount.Attributes to AttributesV2",
			"name", keycloakClient.GetName(),
			"attributeCount", len(keycloakClient.Spec.ServiceAccount.Attributes))

		keycloakClient.Spec.ServiceAccount.AttributesV2 = make(map[string][]string, len(keycloakClient.Spec.ServiceAccount.Attributes))

		// Convert string bases attributes to []string
		for attr, value := range keycloakClient.Spec.ServiceAccount.Attributes {
			keycloakClient.Spec.ServiceAccount.AttributesV2[attr] = []string{value}
		}

		// Keep the original Attributes field for backward compatibility
		// keycloakClient.Spec.ServiceAccount.Attributes remains unchanged

		return true
	}

	return false
}

// failurePolicy=ignore: an unreachable webhook admits the request; the controller enforces
// spec.allowedNamespaces of the referenced cluster kind.
// +kubebuilder:webhook:path=/validate-v1-edp-epam-com-v1-keycloakclient,mutating=false,failurePolicy=ignore,sideEffects=None,groups=v1.edp.epam.com,resources=keycloakclients,verbs=create;update,versions=v1,name=vkeycloakclient-v1.kb.io,admissionReviewVersions=v1

// KeycloakClientCustomValidator validates KeycloakClient references and returns admission warnings.
type KeycloakClientCustomValidator struct {
	refs *clusterref.Resolver
}

func NewKeycloakClientCustomValidator(refs *clusterref.Resolver) *KeycloakClientCustomValidator {
	return &KeycloakClientCustomValidator{refs: refs}
}

var _ webhook.CustomValidator = &KeycloakClientCustomValidator{}

// deprecatedRealmRolesWarning returns an admission warning when spec.realmRoles is set.
//
// Deprecated: removed together with KeycloakClientSpec.RealmRoles.
func deprecatedRealmRolesWarning(keycloakClient *keycloakApi.KeycloakClient) admission.Warnings {
	if keycloakClient.Spec.RealmRoles == nil || len(*keycloakClient.Spec.RealmRoles) == 0 {
		return nil
	}

	return admission.Warnings{"spec.realmRoles is deprecated; use KeycloakRealmRole"}
}

// ValidateCreate implements webhook.CustomValidator.
func (v *KeycloakClientCustomValidator) ValidateCreate(ctx context.Context, obj runtime.Object) (admission.Warnings, error) {
	keycloakClient, ok := obj.(*keycloakApi.KeycloakClient)
	if !ok {
		return nil, fmt.Errorf("expected a KeycloakClient object but got %T", obj)
	}

	if err := checkClusterRealmRef(ctx, v.refs, keycloakClient.Spec.RealmRef, keycloakClient.Namespace); err != nil {
		return nil, err
	}

	return deprecatedRealmRolesWarning(keycloakClient), nil
}

// ValidateUpdate implements webhook.CustomValidator.
// The namespace check runs only when spec.realmRef changes and the object is not being deleted.
func (v *KeycloakClientCustomValidator) ValidateUpdate(ctx context.Context, oldObj, newObj runtime.Object) (admission.Warnings, error) {
	keycloakClient, ok := newObj.(*keycloakApi.KeycloakClient)
	if !ok {
		return nil, fmt.Errorf("expected a KeycloakClient object but got %T", newObj)
	}

	oldClient, ok := oldObj.(*keycloakApi.KeycloakClient)
	if !ok {
		return nil, fmt.Errorf("expected a KeycloakClient object but got %T", oldObj)
	}

	if keycloakClient.DeletionTimestamp.IsZero() && realmRefChanged(oldClient.Spec.RealmRef, keycloakClient.Spec.RealmRef) {
		if err := checkClusterRealmRef(ctx, v.refs, keycloakClient.Spec.RealmRef, keycloakClient.Namespace); err != nil {
			return nil, err
		}
	}

	return deprecatedRealmRolesWarning(keycloakClient), nil
}

// ValidateDelete implements webhook.CustomValidator.
func (v *KeycloakClientCustomValidator) ValidateDelete(_ context.Context, _ runtime.Object) (admission.Warnings, error) {
	return nil, nil
}
