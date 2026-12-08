package chain

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"

	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"

	"github.com/epam/edp-keycloak-operator/api/common"
	keycloakApi "github.com/epam/edp-keycloak-operator/api/v1"
	"github.com/epam/edp-keycloak-operator/internal/controller/keycloakrealm/chain/handler"
	"github.com/epam/edp-keycloak-operator/pkg/client/keycloakapi"
	"github.com/epam/edp-keycloak-operator/pkg/jsonutil"
	"github.com/epam/edp-keycloak-operator/pkg/realmbuilder"
)

type UserProfile struct {
	next handler.RealmHandler
}

func (a UserProfile) ServeRequest(ctx context.Context, realm *keycloakApi.KeycloakRealm, kClient *keycloakapi.KeycloakClient) error {
	l := ctrl.LoggerFrom(ctx)

	if realm.Spec.UserProfileConfig == nil {
		l.Info("User profile is empty, skipping configuration")

		return nextServeOrNil(ctx, a.next, realm, kClient)
	}

	l.Info("Start configuring keycloak realm user profile")

	err := ProcessUserProfile(ctx, realm.Spec.RealmName, realm.Spec.UserProfileConfig, kClient)
	if err != nil {
		return err
	}

	l.Info("User profile has been configured")

	return nextServeOrNil(ctx, a.next, realm, kClient)
}

func ProcessUserProfile(ctx context.Context, realm string, userProfileSpec *common.UserProfileConfig, kClient *keycloakapi.KeycloakClient) error {
	userProfile, _, err := kClient.Users.GetUsersProfile(ctx, realm)
	if err != nil {
		return fmt.Errorf("unable to get current user profile: %w", err)
	}

	if userProfile.Attributes == nil {
		userProfile.Attributes = &[]keycloakapi.UserProfileAttribute{}
	}

	if userProfile.Groups == nil {
		userProfile.Groups = &[]keycloakapi.UserProfileGroup{}
	}

	// Snapshot taken after the nil-to-empty normalization so nil-vs-empty slices
	// cannot defeat the compare.
	before, beforeErr := json.Marshal(userProfile)

	userProfileToUpdate := userProfileConfigSpecToModel(userProfileSpec)
	attributesToUpdate := userProfileConfigAttributeToMap(&userProfileToUpdate)

	for i := 0; i < len(*userProfile.Attributes); i++ {
		attribute := (*userProfile.Attributes)[i]
		if v, ok := attributesToUpdate[*attribute.Name]; ok {
			keepSetEqualLists(&v, attribute)

			(*userProfile.Attributes)[i] = v

			delete(attributesToUpdate, *attribute.Name)
		}
	}

	for _, v := range attributesToUpdate {
		*userProfile.Attributes = append(*userProfile.Attributes, v)
	}

	groupsToUpdate := userProfileConfigGroupToMap(&userProfileToUpdate)

	for i := 0; i < len(*userProfile.Groups); i++ {
		group := (*userProfile.Groups)[i]
		if v, ok := groupsToUpdate[*group.Name]; ok {
			(*userProfile.Groups)[i] = v

			delete(groupsToUpdate, *group.Name)
		}
	}

	for _, v := range groupsToUpdate {
		*userProfile.Groups = append(*userProfile.Groups, v)
	}

	userProfile.UnmanagedAttributePolicy = userProfileToUpdate.UnmanagedAttributePolicy

	if jsonutil.Unchanged(before, beforeErr, userProfile) {
		return nil
	}

	if _, _, err = kClient.Users.UpdateUsersProfile(
		ctx,
		realm,
		*userProfile,
	); err != nil {
		return fmt.Errorf("unable to update user profile: %w", err)
	}

	return nil
}

func userProfileConfigAttributeToMap(profile *keycloakapi.UserProfileConfig) map[string]keycloakapi.UserProfileAttribute {
	if profile.Attributes == nil {
		return make(map[string]keycloakapi.UserProfileAttribute)
	}

	attributes := make(map[string]keycloakapi.UserProfileAttribute, len(*profile.Attributes))

	for _, v := range *profile.Attributes {
		attributes[*v.Name] = v
	}

	return attributes
}

func userProfileConfigGroupToMap(spec *keycloakapi.UserProfileConfig) map[string]keycloakapi.UserProfileGroup {
	if spec.Groups == nil {
		return make(map[string]keycloakapi.UserProfileGroup)
	}

	groups := make(map[string]keycloakapi.UserProfileGroup, len(*spec.Groups))

	for _, v := range *spec.Groups {
		groups[*v.Name] = v
	}

	return groups
}

func userProfileConfigSpecToModel(spec *common.UserProfileConfig) keycloakapi.UserProfileConfig {
	userProfile := keycloakapi.UserProfileConfig{}

	if spec.UnmanagedAttributePolicy != "" {
		userProfile.UnmanagedAttributePolicy = ptr.To(keycloakapi.UnmanagedAttributePolicy(spec.UnmanagedAttributePolicy))
	}

	if spec.Attributes != nil {
		attributes := make([]keycloakapi.UserProfileAttribute, 0, len(spec.Attributes))

		for _, v := range spec.Attributes {
			attr := userProfileConfigAttributeSpecToModel(&v)

			attributes = append(attributes, attr)
		}

		userProfile.Attributes = &attributes
	}

	if spec.Groups != nil {
		groups := make([]keycloakapi.UserProfileGroup, 0, len(spec.Groups))

		for _, v := range spec.Groups {
			group := userProfileConfigGroupSpecToModel(v)

			groups = append(groups, group)
		}

		userProfile.Groups = &groups
	}

	return userProfile
}

func userProfileConfigGroupSpecToModel(v common.UserProfileGroup) keycloakapi.UserProfileGroup {
	group := keycloakapi.UserProfileGroup{
		DisplayDescription: &v.DisplayDescription,
		DisplayHeader:      &v.DisplayHeader,
		Name:               &v.Name,
	}

	annotations := make(map[string]any, len(v.Annotations))
	for ak, av := range v.Annotations {
		annotations[ak] = av
	}

	group.Annotations = &annotations

	return group
}

func userProfileConfigAttributeSpecToModel(v *common.UserProfileAttribute) keycloakapi.UserProfileAttribute {
	if v == nil {
		return keycloakapi.UserProfileAttribute{}
	}

	attr := keycloakapi.UserProfileAttribute{
		DisplayName: &v.DisplayName,
		Name:        &v.Name,
		Multivalued: &v.Multivalued,
	}

	if v.Group != "" {
		attr.Group = &v.Group
	}

	annotations := make(map[string]any, len(v.Annotations))
	for ak, av := range v.Annotations {
		annotations[ak] = av
	}

	attr.Annotations = &annotations
	validations := userProfileConfigValidationSpecToModel(v.Validations)
	attr.Validations = &validations

	if v.Permissions != nil {
		attr.Permissions = &keycloakapi.UserProfileAttributePermissions{
			Edit: ptr.To(emptyIfNil(v.Permissions.Edit)),
			View: ptr.To(emptyIfNil(v.Permissions.View)),
		}
	}

	if v.Required != nil {
		attr.Required = &keycloakapi.UserProfileAttributeRequired{
			Roles:  clonedOrNil(v.Required.Roles),
			Scopes: clonedOrNil(v.Required.Scopes),
		}
	}

	if v.Selector != nil {
		attr.Selector = &keycloakapi.UserProfileAttributeSelector{
			Scopes: clonedOrNil(v.Selector.Scopes),
		}
	}

	return attr
}

// keepSetEqualLists takes the live list for every list that is set-equal to the wanted one.
// Keycloak stores these lists as sets: it returns them in its own order, without duplicates.
func keepSetEqualLists(want *keycloakapi.UserProfileAttribute, live keycloakapi.UserProfileAttribute) {
	if want.Permissions != nil && live.Permissions != nil {
		want.Permissions.Edit = liveIfSetEqual(live.Permissions.Edit, want.Permissions.Edit)
		want.Permissions.View = liveIfSetEqual(live.Permissions.View, want.Permissions.View)
	}

	if want.Required != nil && live.Required != nil {
		want.Required.Roles = liveIfSetEqual(live.Required.Roles, want.Required.Roles)
		want.Required.Scopes = liveIfSetEqual(live.Required.Scopes, want.Required.Scopes)
	}

	if want.Selector != nil && live.Selector != nil {
		want.Selector.Scopes = liveIfSetEqual(live.Selector.Scopes, want.Selector.Scopes)
	}
}

func liveIfSetEqual(live, want *[]string) *[]string {
	if live != nil && want != nil && realmbuilder.EqualStringSets(*live, *want) {
		return live
	}

	return want
}

// emptyIfNil returns a non-nil list: Keycloak returns [] for an unset edit or view list.
func emptyIfNil(s []string) []string {
	if s == nil {
		return []string{}
	}

	return slices.Clone(s)
}

// clonedOrNil returns nil for a nil or empty list: Keycloak omits an unset roles or scopes list
// and treats an empty one as unset.
func clonedOrNil(s []string) *[]string {
	if len(s) == 0 {
		return nil
	}

	return ptr.To(slices.Clone(s))
}

func userProfileConfigValidationSpecToModel(validations map[string]map[string]common.UserProfileAttributeValidation) map[string]map[string]any {
	model := make(map[string]map[string]any, len(validations))

	for validatorName, validatorVal := range validations {
		val := make(map[string]any, len(validatorVal))

		for k, v := range validatorVal {
			if v.StringVal != "" {
				val[k] = v.StringVal
				continue
			}

			if v.MapVal != nil {
				val[k] = v.MapVal
				continue
			}

			if v.IntVal != 0 {
				val[k] = v.IntVal
				continue
			}

			if v.SliceVal != nil {
				val[k] = v.SliceVal
			}
		}

		model[validatorName] = val
	}

	return model
}
