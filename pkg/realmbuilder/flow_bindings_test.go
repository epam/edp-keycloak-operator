package realmbuilder

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"k8s.io/utils/ptr"

	keycloakApi "github.com/epam/edp-keycloak-operator/api/v1"
	"github.com/epam/edp-keycloak-operator/api/v1alpha1"
	"github.com/epam/edp-keycloak-operator/pkg/client/keycloakapi"
	v2mocks "github.com/epam/edp-keycloak-operator/pkg/client/keycloakapi/mocks"
)

// allBindings returns every flow binding set to its own alias.
func allBindings() keycloakapi.RealmRepresentation {
	return keycloakapi.RealmRepresentation{
		BrowserFlow:              ptr.To("custom-browser"),
		RegistrationFlow:         ptr.To("custom-registration"),
		DirectGrantFlow:          ptr.To("custom-direct-grant"),
		ResetCredentialsFlow:     ptr.To("custom-reset"),
		ClientAuthenticationFlow: ptr.To("custom-clients"),
		DockerAuthenticationFlow: ptr.To("custom-docker"),
		FirstBrokerLoginFlow:     ptr.To("custom-first-broker"),
	}
}

// builtInRealm returns a realm bound to the built-in flows.
func builtInRealm() *keycloakapi.RealmRepresentation {
	return &keycloakapi.RealmRepresentation{
		Realm:                    ptr.To("r"),
		DisplayName:              ptr.To("Live Name"),
		BrowserFlow:              ptr.To("browser"),
		RegistrationFlow:         ptr.To("registration"),
		DirectGrantFlow:          ptr.To("direct grant"),
		ResetCredentialsFlow:     ptr.To("reset credentials"),
		ClientAuthenticationFlow: ptr.To("clients"),
		DockerAuthenticationFlow: ptr.To("docker auth"),
		FirstBrokerLoginFlow:     ptr.To("first broker login"),
	}
}

func flowsNamed(aliases ...string) []keycloakapi.AuthenticationFlowRepresentation {
	flows := make([]keycloakapi.AuthenticationFlowRepresentation, 0, len(aliases))
	for _, a := range aliases {
		flows = append(flows, keycloakapi.AuthenticationFlowRepresentation{Alias: ptr.To(a)})
	}

	return flows
}

func TestBuildFlowBindingsFromV1(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		spec keycloakApi.KeycloakRealmSpec
		want keycloakapi.RealmRepresentation
	}{
		{
			name: "nothing set",
			spec: keycloakApi.KeycloakRealmSpec{},
			want: keycloakapi.RealmRepresentation{},
		},
		{
			name: "empty strings stay nil",
			spec: keycloakApi.KeycloakRealmSpec{
				BrowserFlow:              ptr.To(""),
				RegistrationFlow:         ptr.To(""),
				DirectGrantFlow:          ptr.To(""),
				ResetCredentialsFlow:     ptr.To(""),
				ClientAuthenticationFlow: ptr.To(""),
				DockerAuthenticationFlow: ptr.To(""),
				FirstBrokerLoginFlow:     ptr.To(""),
			},
			want: keycloakapi.RealmRepresentation{},
		},
		{
			name: "every binding maps to its own field",
			spec: keycloakApi.KeycloakRealmSpec{
				BrowserFlow:              ptr.To("custom-browser"),
				RegistrationFlow:         ptr.To("custom-registration"),
				DirectGrantFlow:          ptr.To("custom-direct-grant"),
				ResetCredentialsFlow:     ptr.To("custom-reset"),
				ClientAuthenticationFlow: ptr.To("custom-clients"),
				DockerAuthenticationFlow: ptr.To("custom-docker"),
				FirstBrokerLoginFlow:     ptr.To("custom-first-broker"),
			},
			want: allBindings(),
		},
		{
			name: "non-binding fields are ignored",
			spec: keycloakApi.KeycloakRealmSpec{DisplayName: ptr.To("Name")},
			want: keycloakapi.RealmRepresentation{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := BuildFlowBindingsFromV1(&keycloakApi.KeycloakRealm{Spec: tt.spec})

			assert.Equal(t, tt.want, got)
		})
	}
}

func TestBuildFlowBindingsFromV1Alpha1(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		flows *v1alpha1.AuthenticationFlow
		want  keycloakapi.RealmRepresentation
	}{
		{
			name:  "authenticationFlows nil",
			flows: nil,
			want:  keycloakapi.RealmRepresentation{},
		},
		{
			name:  "all empty",
			flows: &v1alpha1.AuthenticationFlow{},
			want:  keycloakapi.RealmRepresentation{},
		},
		{
			name: "only browser flow, as before the other bindings existed",
			flows: &v1alpha1.AuthenticationFlow{
				BrowserFlow: "custom-browser",
			},
			want: keycloakapi.RealmRepresentation{BrowserFlow: ptr.To("custom-browser")},
		},
		{
			name: "every binding maps to its own field",
			flows: &v1alpha1.AuthenticationFlow{
				BrowserFlow:              "custom-browser",
				RegistrationFlow:         "custom-registration",
				DirectGrantFlow:          "custom-direct-grant",
				ResetCredentialsFlow:     "custom-reset",
				ClientAuthenticationFlow: "custom-clients",
				DockerAuthenticationFlow: "custom-docker",
				FirstBrokerLoginFlow:     "custom-first-broker",
			},
			want: allBindings(),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			realm := &v1alpha1.ClusterKeycloakRealm{
				Spec: v1alpha1.ClusterKeycloakRealmSpec{AuthenticationFlow: tt.flows},
			}

			assert.Equal(t, tt.want, BuildFlowBindingsFromV1Alpha1(realm))
		})
	}
}

func TestApplyRealmFlowBindings(t *testing.T) {
	t.Parallel()

	const realmName = "r"

	tests := []struct {
		name      string
		bindings  keycloakapi.RealmRepresentation
		setupMock func(*v2mocks.MockRealmClient)
		wantErr   func(t *testing.T, err error)
	}{
		{
			// The strict mock has no expectations; any call fails the test.
			name:      "nothing set, no Keycloak call",
			bindings:  keycloakapi.RealmRepresentation{},
			setupMock: func(*v2mocks.MockRealmClient) {},
		},
		{
			name:      "empty strings and a non-binding field, no Keycloak call",
			bindings:  keycloakapi.RealmRepresentation{BrowserFlow: ptr.To(""), DisplayName: ptr.To("x")},
			setupMock: func(*v2mocks.MockRealmClient) {},
		},
		{
			// GetAuthenticationFlows and UpdateRealm are not stubbed.
			name:     "binding equals live, no flow lookup, no write",
			bindings: keycloakapi.RealmRepresentation{ResetCredentialsFlow: ptr.To("reset credentials")},
			setupMock: func(m *v2mocks.MockRealmClient) {
				m.EXPECT().GetRealm(mock.Anything, realmName).Return(builtInRealm(), nil, nil)
			},
		},
		{
			// The alias is a sub-flow, absent from the top-level list; unchanged bindings are not looked up.
			name:     "unchanged binding on a sub-flow, no lookup, no write",
			bindings: keycloakapi.RealmRepresentation{BrowserFlow: ptr.To("sub-flow")},
			setupMock: func(m *v2mocks.MockRealmClient) {
				live := builtInRealm()
				live.BrowserFlow = ptr.To("sub-flow")
				m.EXPECT().GetRealm(mock.Anything, realmName).Return(live, nil, nil)
			},
		},
		{
			name:     "one binding changes, body is the live realm with only that field set",
			bindings: keycloakapi.RealmRepresentation{ResetCredentialsFlow: ptr.To("custom-reset")},
			setupMock: func(m *v2mocks.MockRealmClient) {
				m.EXPECT().GetRealm(mock.Anything, realmName).Return(builtInRealm(), nil, nil)
				m.EXPECT().GetAuthenticationFlows(mock.Anything, realmName).
					Return(flowsNamed("browser", "custom-reset"), nil, nil)

				want := builtInRealm()
				want.ResetCredentialsFlow = ptr.To("custom-reset")
				m.EXPECT().UpdateRealm(mock.Anything, realmName, *want).Return(nil, nil)
			},
		},
		{
			name:     "all seven change, each field carries its own alias, one write",
			bindings: allBindings(),
			setupMock: func(m *v2mocks.MockRealmClient) {
				m.EXPECT().GetRealm(mock.Anything, realmName).Return(builtInRealm(), nil, nil)
				m.EXPECT().GetAuthenticationFlows(mock.Anything, realmName).Return(flowsNamed(
					"custom-browser", "custom-registration", "custom-direct-grant", "custom-reset",
					"custom-clients", "custom-docker", "custom-first-broker",
				), nil, nil).Once()

				want := allBindings()
				want.Realm = ptr.To("r")
				want.DisplayName = ptr.To("Live Name")
				m.EXPECT().UpdateRealm(mock.Anything, realmName, want).Return(nil, nil).Once()
			},
		},
		{
			// The write body keeps the live DisplayName, not the one in bindings.
			name: "non-binding fields of bindings are not written",
			bindings: keycloakapi.RealmRepresentation{
				DisplayName: ptr.To("From Spec"),
				BrowserFlow: ptr.To("custom-browser"),
				Enabled:     ptr.To(false),
			},
			setupMock: func(m *v2mocks.MockRealmClient) {
				m.EXPECT().GetRealm(mock.Anything, realmName).Return(builtInRealm(), nil, nil)
				m.EXPECT().GetAuthenticationFlows(mock.Anything, realmName).
					Return(flowsNamed("custom-browser"), nil, nil)

				want := builtInRealm()
				want.BrowserFlow = ptr.To("custom-browser")
				m.EXPECT().UpdateRealm(mock.Anything, realmName, *want).Return(nil, nil)
			},
		},
		{
			name:     "live binding nil counts as changed",
			bindings: keycloakapi.RealmRepresentation{DockerAuthenticationFlow: ptr.To("custom-docker")},
			setupMock: func(m *v2mocks.MockRealmClient) {
				live := builtInRealm()
				live.DockerAuthenticationFlow = nil
				m.EXPECT().GetRealm(mock.Anything, realmName).Return(live, nil, nil)
				m.EXPECT().GetAuthenticationFlows(mock.Anything, realmName).
					Return(flowsNamed("custom-docker"), nil, nil)

				want := builtInRealm()
				want.DockerAuthenticationFlow = ptr.To("custom-docker")
				m.EXPECT().UpdateRealm(mock.Anything, realmName, *want).Return(nil, nil)
			},
		},
		{
			name:     "changed alias missing, no write, error names field alias realm and KeycloakAuthFlow",
			bindings: keycloakapi.RealmRepresentation{ResetCredentialsFlow: ptr.To("custom-reset")},
			setupMock: func(m *v2mocks.MockRealmClient) {
				m.EXPECT().GetRealm(mock.Anything, realmName).Return(builtInRealm(), nil, nil)
				m.EXPECT().GetAuthenticationFlows(mock.Anything, realmName).
					Return(flowsNamed("browser"), nil, nil)
			},
			wantErr: func(t *testing.T, err error) {
				t.Helper()
				require.Error(t, err)
				assert.Contains(t, err.Error(), "top-level authentication flows")
				assert.Contains(t, err.Error(), `resetCredentialsFlow "custom-reset"`)
				assert.Contains(t, err.Error(), `realm "r"`)
				assert.Contains(t, err.Error(), "create them with a KeycloakAuthFlow with topLevel true")
			},
		},
		{
			name: "two missing one present, both listed in table order, no write",
			bindings: keycloakapi.RealmRepresentation{
				FirstBrokerLoginFlow: ptr.To("custom-first-broker"),
				BrowserFlow:          ptr.To("custom-browser"),
				RegistrationFlow:     ptr.To("custom-registration"),
			},
			setupMock: func(m *v2mocks.MockRealmClient) {
				m.EXPECT().GetRealm(mock.Anything, realmName).Return(builtInRealm(), nil, nil)
				m.EXPECT().GetAuthenticationFlows(mock.Anything, realmName).
					Return(flowsNamed("custom-registration"), nil, nil)
			},
			wantErr: func(t *testing.T, err error) {
				t.Helper()
				require.Error(t, err)
				assert.Contains(t, err.Error(),
					`top-level authentication flows browserFlow "custom-browser", `+
						`firstBrokerLoginFlow "custom-first-broker" not found in realm "r"`)
				assert.NotContains(t, err.Error(), "registrationFlow")
			},
		},
		{
			name:     "changed alias names a sub-flow absent from the top-level list, rejected",
			bindings: keycloakapi.RealmRepresentation{DirectGrantFlow: ptr.To("child-flow")},
			setupMock: func(m *v2mocks.MockRealmClient) {
				m.EXPECT().GetRealm(mock.Anything, realmName).Return(builtInRealm(), nil, nil)
				m.EXPECT().GetAuthenticationFlows(mock.Anything, realmName).
					Return(flowsNamed("direct grant", "parent"), nil, nil)
			},
			wantErr: func(t *testing.T, err error) {
				t.Helper()
				require.Error(t, err)
				assert.Contains(t, err.Error(), "top-level authentication flows")
				assert.Contains(t, err.Error(), `directGrantFlow "child-flow"`)
			},
		},
		{
			name:     "flow without alias is skipped",
			bindings: keycloakapi.RealmRepresentation{BrowserFlow: ptr.To("custom-browser")},
			setupMock: func(m *v2mocks.MockRealmClient) {
				m.EXPECT().GetRealm(mock.Anything, realmName).Return(builtInRealm(), nil, nil)

				flows := append([]keycloakapi.AuthenticationFlowRepresentation{{}}, flowsNamed("custom-browser")...)
				m.EXPECT().GetAuthenticationFlows(mock.Anything, realmName).Return(flows, nil, nil)

				want := builtInRealm()
				want.BrowserFlow = ptr.To("custom-browser")
				m.EXPECT().UpdateRealm(mock.Anything, realmName, *want).Return(nil, nil)
			},
		},
		{
			name:     "built-in alias rebinds a custom live binding",
			bindings: keycloakapi.RealmRepresentation{ResetCredentialsFlow: ptr.To("reset credentials")},
			setupMock: func(m *v2mocks.MockRealmClient) {
				live := builtInRealm()
				live.ResetCredentialsFlow = ptr.To("custom-reset")
				m.EXPECT().GetRealm(mock.Anything, realmName).Return(live, nil, nil)
				m.EXPECT().GetAuthenticationFlows(mock.Anything, realmName).
					Return(flowsNamed("reset credentials", "custom-reset"), nil, nil)
				m.EXPECT().UpdateRealm(mock.Anything, realmName, *builtInRealm()).Return(nil, nil)
			},
		},
		{
			name: "same alias in two fields, one lookup, one write",
			bindings: keycloakapi.RealmRepresentation{
				RegistrationFlow:     ptr.To("shared"),
				ResetCredentialsFlow: ptr.To("shared"),
			},
			setupMock: func(m *v2mocks.MockRealmClient) {
				m.EXPECT().GetRealm(mock.Anything, realmName).Return(builtInRealm(), nil, nil)
				m.EXPECT().GetAuthenticationFlows(mock.Anything, realmName).
					Return(flowsNamed("shared"), nil, nil).Once()

				want := builtInRealm()
				want.RegistrationFlow = ptr.To("shared")
				want.ResetCredentialsFlow = ptr.To("shared")
				m.EXPECT().UpdateRealm(mock.Anything, realmName, *want).Return(nil, nil).Once()
			},
		},
		{
			name:     "GetRealm fails, no write",
			bindings: keycloakapi.RealmRepresentation{BrowserFlow: ptr.To("custom-browser")},
			setupMock: func(m *v2mocks.MockRealmClient) {
				m.EXPECT().GetRealm(mock.Anything, realmName).Return(nil, nil, assert.AnError)
			},
			wantErr: func(t *testing.T, err error) {
				t.Helper()
				require.ErrorIs(t, err, assert.AnError)
				assert.Contains(t, err.Error(), "unable to get realm")
			},
		},
		{
			name:     "GetRealm returns no body, no write",
			bindings: keycloakapi.RealmRepresentation{BrowserFlow: ptr.To("custom-browser")},
			setupMock: func(m *v2mocks.MockRealmClient) {
				m.EXPECT().GetRealm(mock.Anything, realmName).Return(nil, nil, nil)
			},
			wantErr: func(t *testing.T, err error) {
				t.Helper()
				require.ErrorIs(t, err, keycloakapi.ErrNilRealmRepresentation)
			},
		},
		{
			name:     "GetAuthenticationFlows fails, no write",
			bindings: keycloakapi.RealmRepresentation{BrowserFlow: ptr.To("custom-browser")},
			setupMock: func(m *v2mocks.MockRealmClient) {
				m.EXPECT().GetRealm(mock.Anything, realmName).Return(builtInRealm(), nil, nil)
				m.EXPECT().GetAuthenticationFlows(mock.Anything, realmName).Return(nil, nil, assert.AnError)
			},
			wantErr: func(t *testing.T, err error) {
				t.Helper()
				require.ErrorIs(t, err, assert.AnError)
				assert.Contains(t, err.Error(), "unable to get authentication flows")
			},
		},
		{
			name:     "UpdateRealm fails",
			bindings: keycloakapi.RealmRepresentation{BrowserFlow: ptr.To("custom-browser")},
			setupMock: func(m *v2mocks.MockRealmClient) {
				m.EXPECT().GetRealm(mock.Anything, realmName).Return(builtInRealm(), nil, nil)
				m.EXPECT().GetAuthenticationFlows(mock.Anything, realmName).
					Return(flowsNamed("custom-browser"), nil, nil)
				m.EXPECT().UpdateRealm(mock.Anything, realmName, mock.Anything).Return(nil, assert.AnError)
			},
			wantErr: func(t *testing.T, err error) {
				t.Helper()
				require.ErrorIs(t, err, assert.AnError)
				assert.Contains(t, err.Error(), "unable to update realm authentication flow bindings")
			},
		},
		{
			name: "changed missing alias plus unchanged binding on a sub-flow, only the changed one is reported",
			bindings: keycloakapi.RealmRepresentation{
				BrowserFlow:      ptr.To("sub-flow"),
				RegistrationFlow: ptr.To("custom-registration"),
			},
			setupMock: func(m *v2mocks.MockRealmClient) {
				live := builtInRealm()
				live.BrowserFlow = ptr.To("sub-flow")
				m.EXPECT().GetRealm(mock.Anything, realmName).Return(live, nil, nil)
				m.EXPECT().GetAuthenticationFlows(mock.Anything, realmName).
					Return(flowsNamed("registration"), nil, nil)
			},
			wantErr: func(t *testing.T, err error) {
				t.Helper()
				require.Error(t, err)
				assert.Contains(t, err.Error(), `registrationFlow "custom-registration"`)
				assert.NotContains(t, err.Error(), "browserFlow")
				assert.NotContains(t, err.Error(), "sub-flow")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			m := v2mocks.NewMockRealmClient(t)
			tt.setupMock(m)

			err := ApplyRealmFlowBindings(context.Background(), realmName, tt.bindings, m)
			if tt.wantErr != nil {
				tt.wantErr(t, err)

				return
			}

			require.NoError(t, err)
		})
	}
}

func TestFlowBindingFieldsBoundTo(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		rep   keycloakapi.RealmRepresentation
		alias string
		want  []string
	}{
		{
			name:  "no field bound",
			rep:   *builtInRealm(),
			alias: "custom",
			want:  nil,
		},
		{
			name:  "nil fields",
			rep:   keycloakapi.RealmRepresentation{},
			alias: "custom",
			want:  nil,
		},
		{
			name:  "one field",
			rep:   keycloakapi.RealmRepresentation{DockerAuthenticationFlow: ptr.To("custom")},
			alias: "custom",
			want:  []string{"dockerAuthenticationFlow"},
		},
		{
			name: "several fields in table order",
			rep: keycloakapi.RealmRepresentation{
				FirstBrokerLoginFlow: ptr.To("custom"),
				ResetCredentialsFlow: ptr.To("custom"),
				BrowserFlow:          ptr.To("custom"),
				RegistrationFlow:     ptr.To("other"),
			},
			alias: "custom",
			want:  []string{"browserFlow", "resetCredentialsFlow", "firstBrokerLoginFlow"},
		},
		{
			name: "each field is reported under its own name",
			rep: keycloakapi.RealmRepresentation{
				BrowserFlow:              ptr.To("a"),
				RegistrationFlow:         ptr.To("b"),
				DirectGrantFlow:          ptr.To("c"),
				ResetCredentialsFlow:     ptr.To("d"),
				ClientAuthenticationFlow: ptr.To("e"),
				DockerAuthenticationFlow: ptr.To("f"),
				FirstBrokerLoginFlow:     ptr.To("g"),
			},
			alias: "e",
			want:  []string{"clientAuthenticationFlow"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.want, FlowBindingFieldsBoundTo(&tt.rep, tt.alias))
		})
	}
}

func TestFlowBindingFieldsBoundTo_NilRepresentation(t *testing.T) {
	t.Parallel()

	assert.Nil(t, FlowBindingFieldsBoundTo(nil, "custom"))
}
