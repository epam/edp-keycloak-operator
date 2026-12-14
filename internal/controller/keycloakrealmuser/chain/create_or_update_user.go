package chain

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	keycloakApi "github.com/epam/edp-keycloak-operator/api/v1"
	"github.com/epam/edp-keycloak-operator/pkg/client/keycloakapi"
)

const (
	updatePasswordAction = "UPDATE_PASSWORD"

	// ConditionUserDeletedInKeycloak is set while the Keycloak user that the operator created or took over is
	// deleted in Keycloak. The operator does not create the user again until a new actions e-mail is requested.
	ConditionUserDeletedInKeycloak = "UserDeletedInKeycloak"
)

// ErrUserDeletedInKeycloak tells that the Keycloak user of the resource was deleted outside the operator.
var ErrUserDeletedInKeycloak = errors.New("the user was deleted in Keycloak")

type CreateOrUpdateUser struct {
	k8sClient client.Client
	kClient   *keycloakapi.KeycloakClient
}

func NewCreateOrUpdateUser(k8sClient client.Client, kClient *keycloakapi.KeycloakClient) *CreateOrUpdateUser {
	return &CreateOrUpdateUser{k8sClient: k8sClient, kClient: kClient}
}

func (h *CreateOrUpdateUser) Serve(
	ctx context.Context,
	user *keycloakApi.KeycloakRealmUser,
	realmName string,
	userCtx *UserContext,
) error {
	log := ctrl.LoggerFrom(ctx)
	log.Info("Creating or updating user in Keycloak")

	userSpec := user.Spec.DeepCopy()
	addOnly := user.IsReconciliationStrategyAddOnly()

	existing, _, err := h.kClient.Users.FindUserByUsername(ctx, realmName, userSpec.Username)
	if err != nil && !keycloakapi.IsNotFound(err) {
		return fmt.Errorf("unable to find user by username: %w", err)
	}

	if keycloakapi.IsNotFound(err) {
		if deletedInKeycloak(user) {
			return fmt.Errorf("%w: the user %s with ID %s no longer exists",
				ErrUserDeletedInKeycloak, userSpec.Username, user.Status.UserID)
		}

		// User does not exist — create
		newUser := keycloakapi.UserRepresentation{
			Username:        &userSpec.Username,
			Enabled:         ptr.To(ptr.Deref(userSpec.Enabled, true)),
			EmailVerified:   ptr.To(ptr.Deref(userSpec.EmailVerified, false)),
			FirstName:       userSpec.FirstName,
			LastName:        userSpec.LastName,
			RequiredActions: userSpec.RequiredUserActions,
			Email:           userSpec.Email,
		}

		if len(userSpec.AttributesV2) > 0 {
			newUser.Attributes = makeUserAttributes(nil, userSpec.AttributesV2, addOnly)
		}

		resp, err := h.kClient.Users.CreateUser(ctx, realmName, newUser)
		if err != nil {
			return fmt.Errorf("unable to create user: %w", err)
		}

		userID := keycloakapi.GetResourceIDFromResponse(resp)
		if userID == "" {
			return fmt.Errorf("unable to get user ID from response")
		}

		userCtx.UserID = userID
		user.Status.UserID = userID

		log.Info("User created successfully", "userID", userID)

		return nil
	}

	// User exists — update
	existing.Username = &userSpec.Username

	// Keycloak clears login failures of a locked user on a PUT with enabled: true. Send enabled only on change.
	existing.Enabled = boolUpdate(userSpec.Enabled, existing.Enabled)

	existing.EmailVerified = boolUpdate(userSpec.EmailVerified, existing.EmailVerified)
	existing.FirstName = specOrFetched(userSpec.FirstName, existing.FirstName)
	existing.LastName = specOrFetched(userSpec.LastName, existing.LastName)
	existing.RequiredActions = requiredActionsUpdate(userSpec.RequiredUserActions, existing.RequiredActions, addOnly)
	existing.Email = specOrFetched(userSpec.Email, existing.Email)

	if len(userSpec.AttributesV2) > 0 {
		existing.Attributes = makeUserAttributes(existing.Attributes, userSpec.AttributesV2, addOnly)
	}

	if _, err := h.kClient.Users.UpdateUser(ctx, realmName, *existing.Id, *existing); err != nil {
		return fmt.Errorf("unable to update user: %w", err)
	}

	userCtx.UserID = *existing.Id
	user.Status.UserID = *existing.Id

	log.Info("User updated successfully", "userID", *existing.Id)

	return nil
}

// deletedInKeycloak tells whether the operator created or took over the user before, so a missing user was deleted
// in Keycloak, and no new actions e-mail asks to create it again.
func deletedInKeycloak(user *keycloakApi.KeycloakRealmUser) bool {
	if user.Status.UserID == "" {
		return false
	}

	request := user.Spec.ActionsEmail
	if request != nil && (user.Status.ActionsEmail == nil || user.Status.ActionsEmail.RequestID != request.RequestID) {
		return false
	}

	return true
}

// boolUpdate returns the value to send, or nil when the spec leaves it unset or equals Keycloak.
func boolUpdate(spec, fetched *bool) *bool {
	if ptr.Equal(spec, fetched) {
		return nil
	}

	return spec
}

// specOrFetched returns the spec value when set, otherwise the value fetched from Keycloak.
func specOrFetched(spec, fetched *string) *string {
	if spec != nil {
		return spec
	}

	return fetched
}

// makeUserAttributes merges desired attributes into existing ones respecting addOnly semantics.
func makeUserAttributes(existing *map[string][]string, desired map[string][]string, addOnly bool) *map[string][]string {
	attrs := make(map[string][]string)

	if existing != nil {
		for k, v := range *existing {
			attrs[k] = v
		}
	}

	for k, v := range desired {
		if addOnly {
			current := attrs[k]

			for _, newVal := range v {
				if !slices.Contains(current, newVal) {
					current = append(current, newVal)
				}
			}

			attrs[k] = current
		} else {
			attrs[k] = v
		}
	}

	if !addOnly {
		for k := range attrs {
			if _, exists := desired[k]; !exists {
				delete(attrs, k)
			}
		}
	}

	return &attrs
}

// requiredActionsUpdate returns the required actions to send, or nil to leave them unchanged in Keycloak.
// A nil spec returns nil. addOnly returns the fetched actions plus the missing spec actions,
// or nil when none is missing; blank spec entries are skipped. Otherwise it returns the spec actions, plus UPDATE_PASSWORD when Keycloak holds it.
func requiredActionsUpdate(spec, fetched *[]string, addOnly bool) *[]string {
	if spec == nil {
		return nil
	}

	have := ptr.Deref(fetched, nil)

	if addOnly {
		out := slices.Clone(have)
		added := false

		for _, action := range *spec {
			if isJavaBlank(action) || slices.Contains(out, action) {
				continue
			}

			out = append(out, action)
			added = true
		}

		if !added {
			return nil
		}

		return &out
	}

	out := make([]string, 0, len(*spec)+1)
	out = append(out, *spec...)

	if slices.Contains(have, updatePasswordAction) && !slices.Contains(out, updatePasswordAction) {
		out = append(out, updatePasswordAction)
	}

	return &out
}
