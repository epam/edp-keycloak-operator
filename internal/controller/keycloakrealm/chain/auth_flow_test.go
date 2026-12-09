package chain

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"k8s.io/utils/ptr"

	keycloakApi "github.com/epam/edp-keycloak-operator/api/v1"
	"github.com/epam/edp-keycloak-operator/pkg/client/keycloakapi"
	v2mocks "github.com/epam/edp-keycloak-operator/pkg/client/keycloakapi/mocks"
)

func TestAuthFlow_ServeRequest_NothingSet(t *testing.T) {
	// The strict mock has no expectations: any Keycloak call fails the test.
	kClient := &keycloakapi.KeycloakClient{Realms: v2mocks.NewMockRealmClient(t)}

	realm := keycloakApi.KeycloakRealm{
		Spec: keycloakApi.KeycloakRealmSpec{RealmName: "realm1", BrowserFlow: ptr.To("")},
	}

	require.NoError(t, AuthFlow{}.ServeRequest(context.Background(), &realm, kClient))
}

func TestAuthFlow_ServeRequest_BrowserFlow(t *testing.T) {
	mockRealm := v2mocks.NewMockRealmClient(t)
	mockRealm.EXPECT().GetRealm(mock.Anything, "realm1").
		Return(&keycloakapi.RealmRepresentation{BrowserFlow: ptr.To("browser")}, nil, nil)
	mockRealm.EXPECT().GetAuthenticationFlows(mock.Anything, "realm1").
		Return([]keycloakapi.AuthenticationFlowRepresentation{{Alias: ptr.To("flow-alias-1")}}, nil, nil)
	mockRealm.EXPECT().UpdateRealm(mock.Anything, "realm1", keycloakapi.RealmRepresentation{
		BrowserFlow: ptr.To("flow-alias-1"),
	}).Return(nil, nil)

	realm := keycloakApi.KeycloakRealm{
		Spec: keycloakApi.KeycloakRealmSpec{RealmName: "realm1", BrowserFlow: ptr.To("flow-alias-1")},
	}

	kClient := &keycloakapi.KeycloakClient{Realms: mockRealm}
	require.NoError(t, AuthFlow{}.ServeRequest(context.Background(), &realm, kClient))
}

func TestAuthFlow_ServeRequest_ResetCredentialsFlow(t *testing.T) {
	mockRealm := v2mocks.NewMockRealmClient(t)
	mockRealm.EXPECT().GetRealm(mock.Anything, "realm1").
		Return(&keycloakapi.RealmRepresentation{ResetCredentialsFlow: ptr.To("reset credentials")}, nil, nil)
	mockRealm.EXPECT().GetAuthenticationFlows(mock.Anything, "realm1").
		Return([]keycloakapi.AuthenticationFlowRepresentation{{Alias: ptr.To("custom-reset")}}, nil, nil)
	mockRealm.EXPECT().UpdateRealm(mock.Anything, "realm1", keycloakapi.RealmRepresentation{
		ResetCredentialsFlow: ptr.To("custom-reset"),
	}).Return(nil, nil)

	realm := keycloakApi.KeycloakRealm{
		Spec: keycloakApi.KeycloakRealmSpec{RealmName: "realm1", ResetCredentialsFlow: ptr.To("custom-reset")},
	}

	kClient := &keycloakapi.KeycloakClient{Realms: mockRealm}
	require.NoError(t, AuthFlow{}.ServeRequest(context.Background(), &realm, kClient))
}

func TestAuthFlow_ServeRequest_MissingFlow(t *testing.T) {
	mockRealm := v2mocks.NewMockRealmClient(t)
	mockRealm.EXPECT().GetRealm(mock.Anything, "realm1").
		Return(&keycloakapi.RealmRepresentation{ResetCredentialsFlow: ptr.To("reset credentials")}, nil, nil)
	mockRealm.EXPECT().GetAuthenticationFlows(mock.Anything, "realm1").
		Return([]keycloakapi.AuthenticationFlowRepresentation{{Alias: ptr.To("browser")}}, nil, nil)

	realm := keycloakApi.KeycloakRealm{
		Spec: keycloakApi.KeycloakRealmSpec{RealmName: "realm1", ResetCredentialsFlow: ptr.To("custom-reset")},
	}

	kClient := &keycloakapi.KeycloakClient{Realms: mockRealm}

	err := AuthFlow{}.ServeRequest(context.Background(), &realm, kClient)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "KeycloakAuthFlow with topLevel true")
	assert.Contains(t, err.Error(), `resetCredentialsFlow "custom-reset"`)
}

func TestAuthFlow_ServeRequest_Failure(t *testing.T) {
	mockRealm := v2mocks.NewMockRealmClient(t)
	mockErr := errors.New("fatal")

	mockRealm.EXPECT().GetRealm(mock.Anything, "realm1").Return(nil, nil, mockErr)

	realm := keycloakApi.KeycloakRealm{
		Spec: keycloakApi.KeycloakRealmSpec{RealmName: "realm1", BrowserFlow: ptr.To("flow-alias-1")},
	}

	kClient := &keycloakapi.KeycloakClient{Realms: mockRealm}

	err := AuthFlow{}.ServeRequest(context.Background(), &realm, kClient)
	require.Error(t, err)
	assert.ErrorIs(t, err, mockErr)
}
