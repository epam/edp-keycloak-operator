package chain

import (
	"context"
	"errors"
	"testing"

	"github.com/go-logr/logr"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"

	keycloakApi "github.com/epam/edp-keycloak-operator/api/v1alpha1"
	"github.com/epam/edp-keycloak-operator/pkg/client/keycloakapi"
	v2mocks "github.com/epam/edp-keycloak-operator/pkg/client/keycloakapi/mocks"
)

func TestAuthFlow_ServeRequest(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		realm     *keycloakApi.ClusterKeycloakRealm
		mockRealm func(t *testing.T) *v2mocks.MockRealmClient
		wantErr   require.ErrorAssertionFunc
	}{
		{
			name:  "authenticationFlows is not provided",
			realm: &keycloakApi.ClusterKeycloakRealm{},
			mockRealm: func(t *testing.T) *v2mocks.MockRealmClient {
				return v2mocks.NewMockRealmClient(t)
			},
			wantErr: require.NoError,
		},
		{
			name: "every binding is empty",
			realm: &keycloakApi.ClusterKeycloakRealm{
				Spec: keycloakApi.ClusterKeycloakRealmSpec{
					RealmName:          "realm1",
					AuthenticationFlow: &keycloakApi.AuthenticationFlow{},
				},
			},
			mockRealm: func(t *testing.T) *v2mocks.MockRealmClient {
				return v2mocks.NewMockRealmClient(t)
			},
			wantErr: require.NoError,
		},
		{
			name: "realm browser flow updated successfully",
			realm: &keycloakApi.ClusterKeycloakRealm{
				Spec: keycloakApi.ClusterKeycloakRealmSpec{
					RealmName: "realm1",
					AuthenticationFlow: &keycloakApi.AuthenticationFlow{
						BrowserFlow: "flow-alias-1",
					},
				},
			},
			mockRealm: func(t *testing.T) *v2mocks.MockRealmClient {
				m := v2mocks.NewMockRealmClient(t)
				m.EXPECT().GetRealm(mock.Anything, "realm1").
					Return(&keycloakapi.RealmRepresentation{BrowserFlow: ptr.To("browser")}, nil, nil)
				m.EXPECT().GetAuthenticationFlows(mock.Anything, "realm1").
					Return([]keycloakapi.AuthenticationFlowRepresentation{{Alias: ptr.To("flow-alias-1")}}, nil, nil)
				m.EXPECT().UpdateRealm(mock.Anything, "realm1", keycloakapi.RealmRepresentation{
					BrowserFlow: ptr.To("flow-alias-1"),
				}).Return(nil, nil)

				return m
			},
			wantErr: require.NoError,
		},
		{
			name: "reset credentials flow bound",
			realm: &keycloakApi.ClusterKeycloakRealm{
				Spec: keycloakApi.ClusterKeycloakRealmSpec{
					RealmName: "realm1",
					AuthenticationFlow: &keycloakApi.AuthenticationFlow{
						ResetCredentialsFlow: "custom-reset",
					},
				},
			},
			mockRealm: func(t *testing.T) *v2mocks.MockRealmClient {
				m := v2mocks.NewMockRealmClient(t)
				m.EXPECT().GetRealm(mock.Anything, "realm1").
					Return(&keycloakapi.RealmRepresentation{ResetCredentialsFlow: ptr.To("reset credentials")}, nil, nil)
				m.EXPECT().GetAuthenticationFlows(mock.Anything, "realm1").
					Return([]keycloakapi.AuthenticationFlowRepresentation{{Alias: ptr.To("custom-reset")}}, nil, nil)
				m.EXPECT().UpdateRealm(mock.Anything, "realm1", keycloakapi.RealmRepresentation{
					ResetCredentialsFlow: ptr.To("custom-reset"),
				}).Return(nil, nil)

				return m
			},
			wantErr: require.NoError,
		},
		{
			name: "bound flow does not exist",
			realm: &keycloakApi.ClusterKeycloakRealm{
				Spec: keycloakApi.ClusterKeycloakRealmSpec{
					RealmName: "realm1",
					AuthenticationFlow: &keycloakApi.AuthenticationFlow{
						ResetCredentialsFlow: "custom-reset",
					},
				},
			},
			mockRealm: func(t *testing.T) *v2mocks.MockRealmClient {
				m := v2mocks.NewMockRealmClient(t)
				m.EXPECT().GetRealm(mock.Anything, "realm1").
					Return(&keycloakapi.RealmRepresentation{ResetCredentialsFlow: ptr.To("reset credentials")}, nil, nil)
				m.EXPECT().GetAuthenticationFlows(mock.Anything, "realm1").
					Return([]keycloakapi.AuthenticationFlowRepresentation{{Alias: ptr.To("browser")}}, nil, nil)

				return m
			},
			wantErr: func(t require.TestingT, err error, i ...any) {
				require.Error(t, err)
				require.Contains(t, err.Error(), "KeycloakAuthFlow with topLevel true")
				require.Contains(t, err.Error(), `resetCredentialsFlow "custom-reset"`)
			},
		},
		{
			name: "error on reading the realm",
			realm: &keycloakApi.ClusterKeycloakRealm{
				Spec: keycloakApi.ClusterKeycloakRealmSpec{
					RealmName: "realm1",
					AuthenticationFlow: &keycloakApi.AuthenticationFlow{
						BrowserFlow: "flow-alias-1",
					},
				},
			},
			mockRealm: func(t *testing.T) *v2mocks.MockRealmClient {
				m := v2mocks.NewMockRealmClient(t)
				m.EXPECT().GetRealm(mock.Anything, "realm1").
					Return(nil, nil, errors.New("failed to get realm"))

				return m
			},
			wantErr: func(t require.TestingT, err error, i ...any) {
				require.Error(t, err)
				require.Contains(t, err.Error(), "setting realm authentication flows")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			kClient := &keycloakapi.KeycloakClient{Realms: tt.mockRealm(t)}

			a := NewAuthFlow()
			err := a.ServeRequest(
				ctrl.LoggerInto(context.Background(), logr.Discard()),
				tt.realm,
				kClient,
			)

			tt.wantErr(t, err)
		})
	}
}
