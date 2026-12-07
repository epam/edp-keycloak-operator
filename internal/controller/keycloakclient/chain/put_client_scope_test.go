package chain

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/go-logr/logr"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	keycloakApi "github.com/epam/edp-keycloak-operator/api/v1"
	"github.com/epam/edp-keycloak-operator/pkg/client/keycloakapi"
	keycloakapiMocks "github.com/epam/edp-keycloak-operator/pkg/client/keycloakapi/mocks"
)

func scopeID(name string) string { return "id-" + name }

func ref(name string) scopeRef { return scopeRef{id: scopeID(name), name: name} }

func refs(names ...string) []scopeRef {
	out := make([]scopeRef, 0, len(names))
	for _, n := range names {
		out = append(out, ref(n))
	}

	return out
}

func setOf(names ...string) scopeSet {
	var s scopeSet
	for _, n := range names {
		s.add(ref(n))
	}

	return s
}

func setPtr(names ...string) *scopeSet {
	s := setOf(names...)

	return &s
}

func representations(names ...string) []keycloakapi.ClientScopeRepresentation {
	out := make([]keycloakapi.ClientScopeRepresentation, 0, len(names))
	for _, n := range names {
		out = append(out, keycloakapi.ClientScopeRepresentation{Id: ptr.To(scopeID(n)), Name: ptr.To(n)})
	}

	return out
}

func normalizePlan(p scopePlan) scopePlan {
	if p.unlinkDefault == nil {
		p.unlinkDefault = []scopeRef{}
	}

	if p.unlinkOptional == nil {
		p.unlinkOptional = []scopeRef{}
	}

	if p.linkDefault == nil {
		p.linkDefault = []scopeRef{}
	}

	if p.linkOptional == nil {
		p.linkOptional = []scopeRef{}
	}

	if p.skipped == nil {
		p.skipped = []scopeSkip{}
	}

	return p
}

func TestPlanClientScopes(t *testing.T) {
	t.Parallel()

	optionalSkipsDefault := scopeSkip{name: "c", listed: scopeTypeOptional, linked: scopeTypeDefault}

	tests := []struct {
		name    string
		desired desiredClientScopes
		linked  linkedClientScopes
		addOnly bool
		want    scopePlan
	}{
		{
			name:    "both fields absent leave everything alone",
			desired: desiredClientScopes{},
			linked:  linkedClientScopes{defaults: setOf("a", "c"), optionals: setOf("x")},
			want:    scopePlan{},
		},
		{
			name:    "full: default list sweeps and links",
			desired: desiredClientScopes{defaults: setPtr("a", "b")},
			linked:  linkedClientScopes{defaults: setOf("a", "c"), optionals: setOf("x")},
			want:    scopePlan{unlinkDefault: refs("c"), linkDefault: refs("b")},
		},
		{
			name:    "full: empty default list unlinks every default",
			desired: desiredClientScopes{defaults: setPtr()},
			linked:  linkedClientScopes{defaults: setOf("a", "c"), optionals: setOf("x")},
			want:    scopePlan{unlinkDefault: refs("a", "c")},
		},
		{
			name:    "full: empty optional list unlinks every optional",
			desired: desiredClientScopes{optionals: setPtr()},
			linked:  linkedClientScopes{defaults: setOf("a"), optionals: setOf("x", "b")},
			want:    scopePlan{unlinkOptional: refs("x", "b")},
		},
		{
			name:    "full: both lists set, default scope moves to optional",
			desired: desiredClientScopes{defaults: setPtr("a"), optionals: setPtr("c")},
			linked:  linkedClientScopes{defaults: setOf("a", "c")},
			want:    scopePlan{unlinkDefault: refs("c"), linkOptional: refs("c")},
		},
		{
			name:    "full: both scopes swap type",
			desired: desiredClientScopes{defaults: setPtr("b"), optionals: setPtr("a")},
			linked:  linkedClientScopes{defaults: setOf("a"), optionals: setOf("b")},
			want: scopePlan{
				unlinkDefault:  refs("a"),
				unlinkOptional: refs("b"),
				linkDefault:    refs("b"),
				linkOptional:   refs("a"),
			},
		},
		{
			name:    "full: other field absent leaves the scope in its type",
			desired: desiredClientScopes{optionals: setPtr("c")},
			linked:  linkedClientScopes{defaults: setOf("a", "c")},
			want:    scopePlan{skipped: []scopeSkip{optionalSkipsDefault}},
		},
		{
			name:    "full: settled",
			desired: desiredClientScopes{defaults: setPtr("a"), optionals: setPtr("b")},
			linked:  linkedClientScopes{defaults: setOf("a"), optionals: setOf("b")},
			want:    scopePlan{},
		},
		{
			name:    "addOnly: links and never unlinks",
			desired: desiredClientScopes{defaults: setPtr("a", "b")},
			linked:  linkedClientScopes{defaults: setOf("a", "c"), optionals: setOf("x")},
			addOnly: true,
			want:    scopePlan{linkDefault: refs("b")},
		},
		{
			name:    "addOnly: empty lists do nothing",
			desired: desiredClientScopes{defaults: setPtr(), optionals: setPtr()},
			linked:  linkedClientScopes{defaults: setOf("a"), optionals: setOf("x")},
			addOnly: true,
			want:    scopePlan{},
		},
		{
			name:    "addOnly: other field absent leaves a scope linked in the other type",
			desired: desiredClientScopes{optionals: setPtr("c")},
			linked:  linkedClientScopes{defaults: setOf("c")},
			addOnly: true,
			want:    scopePlan{skipped: []scopeSkip{optionalSkipsDefault}},
		},
		{
			name:    "addOnly: both lists set does not move",
			desired: desiredClientScopes{defaults: setPtr("a"), optionals: setPtr("c")},
			linked:  linkedClientScopes{defaults: setOf("a", "c")},
			addOnly: true,
			want:    scopePlan{skipped: []scopeSkip{optionalSkipsDefault}},
		},
		{
			name:    "default list skips come before optional list skips",
			desired: desiredClientScopes{defaults: setPtr("a"), optionals: setPtr("c")},
			linked:  linkedClientScopes{defaults: setOf("c"), optionals: setOf("a")},
			addOnly: true,
			want: scopePlan{skipped: []scopeSkip{
				{name: "a", listed: scopeTypeDefault, linked: scopeTypeOptional},
				{name: "c", listed: scopeTypeOptional, linked: scopeTypeDefault},
			}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := planClientScopes(tt.desired, tt.linked, tt.addOnly)

			require.Equal(t, normalizePlan(tt.want), normalizePlan(got))
		})
	}
}

func TestResolveDesiredScopes(t *testing.T) {
	t.Parallel()

	nameToID := map[string]string{"a": scopeID("a"), "b": scopeID("b")}

	t.Run("nil list is absent", func(t *testing.T) {
		t.Parallel()

		got, err := resolveDesiredScopes(nil, nameToID, "realm")

		require.NoError(t, err)
		require.Nil(t, got)
	})

	t.Run("empty list is present and empty", func(t *testing.T) {
		t.Parallel()

		got, err := resolveDesiredScopes(&[]string{}, nameToID, "realm")

		require.NoError(t, err)
		require.NotNil(t, got)
		require.Empty(t, got.refs)
	})

	t.Run("a duplicate name resolves once", func(t *testing.T) {
		t.Parallel()

		got, err := resolveDesiredScopes(&[]string{"a", "a"}, nameToID, "realm")

		require.NoError(t, err)
		require.Equal(t, refs("a"), got.refs)
	})

	t.Run("spec order is kept", func(t *testing.T) {
		t.Parallel()

		got, err := resolveDesiredScopes(&[]string{"b", "a"}, nameToID, "realm")

		require.NoError(t, err)
		require.Equal(t, refs("b", "a"), got.refs)
	})

	t.Run("missing scope error names the realm and KeycloakClientScope", func(t *testing.T) {
		t.Parallel()

		got, err := resolveDesiredScopes(&[]string{"a", "nope"}, nameToID, "my-realm")

		require.Nil(t, got)
		require.ErrorContains(t, err, `"nope"`)
		require.ErrorContains(t, err, `"my-realm"`)
		require.ErrorContains(t, err, "KeycloakClientScope")
	})
}

func TestLinkedScopeSet_SkipsEntriesWithoutIDOrName(t *testing.T) {
	t.Parallel()

	got := linkedScopeSet([]keycloakapi.ClientScopeRepresentation{
		{Id: ptr.To("id-1"), Name: ptr.To("one")},
		{Id: nil, Name: ptr.To("no-id")},
		{Id: ptr.To("id-3"), Name: nil},
		{Id: ptr.To("id-1"), Name: ptr.To("one")},
	})

	require.Equal(t, []scopeRef{{id: "id-1", name: "one"}}, got.refs)
	require.True(t, got.has("id-1"))
	require.False(t, got.has("id-3"))
}

func TestValidateClientScopes(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		defaults  *[]string
		optionals *[]string
		wantErr   string
	}{
		{name: "nil lists"},
		{name: "valid lists", defaults: &[]string{"a", "b"}, optionals: &[]string{"c"}},
		{name: "empty lists", defaults: &[]string{}, optionals: &[]string{}},
		{
			name:      "name in both lists",
			defaults:  &[]string{"a"},
			optionals: &[]string{"a"},
			wantErr:   `client scope "a" is listed in both defaultClientScopes and optionalClientScopes`,
		},
		{
			name:     "empty default name",
			defaults: &[]string{"a", ""},
			wantErr:  "defaultClientScopes[1]: client scope name must not be empty",
		},
		{
			name:      "blank optional name",
			optionals: &[]string{" "},
			wantErr:   "optionalClientScopes[0]: client scope name must not be empty",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := validateClientScopes(tt.defaults, tt.optionals)

			if tt.wantErr == "" {
				require.NoError(t, err)

				return
			}

			require.EqualError(t, err, tt.wantErr)
		})
	}
}

func TestPutClientScope_Serve(t *testing.T) {
	t.Parallel()

	const (
		realm      = "realm"
		clientUUID = "client-uuid"
		synced     = "Client scopes synchronized"
	)

	boom := errors.New("boom")
	notFound := &keycloakapi.ApiError{Code: http.StatusNotFound, Message: http.StatusText(http.StatusNotFound)}
	serverError := &keycloakapi.ApiError{Code: http.StatusInternalServerError, Message: "Internal Server Error"}

	realmScopes := func(m *keycloakapiMocks.MockClientsClient) {
		m.On("GetRealmClientScopes", mock.Anything, realm).
			Return(representations("a", "b", "c", "x"), (*keycloakapi.Response)(nil), nil).Once()
	}
	linked := func(m *keycloakapiMocks.MockClientsClient, defaults, optionals []string) {
		m.On("GetDefaultClientScopes", mock.Anything, realm, clientUUID).
			Return(representations(defaults...), (*keycloakapi.Response)(nil), nil).Once()
		m.On("GetOptionalClientScopes", mock.Anything, realm, clientUUID).
			Return(representations(optionals...), (*keycloakapi.Response)(nil), nil).Once()
	}
	call := func(m *keycloakapiMocks.MockClientsClient, method, name string, err error) *mock.Call {
		return m.On(method, mock.Anything, realm, clientUUID, scopeID(name)).
			Return((*keycloakapi.Response)(nil), err).Once()
	}

	tests := []struct {
		name        string
		strategy    string
		defaults    *[]string
		optionals   *[]string
		setup       func(m *keycloakapiMocks.MockClientsClient)
		wantErr     string
		wantStatus  metav1.ConditionStatus
		wantReason  string
		wantMessage string // exact when set
		wantInMsg   string // substring when set
	}{
		{
			name:        "both lists absent, no Keycloak call",
			strategy:    keycloakApi.ReconciliationStrategyFull,
			setup:       func(*keycloakapiMocks.MockClientsClient) {},
			wantStatus:  metav1.ConditionTrue,
			wantReason:  ReasonClientScopesSynced,
			wantMessage: synced,
		},
		{
			name:      "full: default scope moves to optional, unlink first",
			strategy:  keycloakApi.ReconciliationStrategyFull,
			defaults:  &[]string{"a"},
			optionals: &[]string{"c"},
			setup: func(m *keycloakapiMocks.MockClientsClient) {
				realmScopes(m)
				linked(m, []string{"a", "c"}, nil)

				del := call(m, "RemoveDefaultClientScope", "c", nil)
				call(m, "AddOptionalClientScope", "c", nil).NotBefore(del)
			},
			wantStatus:  metav1.ConditionTrue,
			wantReason:  ReasonClientScopesSynced,
			wantMessage: synced,
		},
		{
			name:      "full: settled, GETs only",
			strategy:  keycloakApi.ReconciliationStrategyFull,
			defaults:  &[]string{"a"},
			optionals: &[]string{"b"},
			setup: func(m *keycloakapiMocks.MockClientsClient) {
				realmScopes(m)
				linked(m, []string{"a"}, []string{"b"})
			},
			wantStatus:  metav1.ConditionTrue,
			wantReason:  ReasonClientScopesSynced,
			wantMessage: synced,
		},
		{
			name:      "full: other field absent, scope stays and is named",
			strategy:  keycloakApi.ReconciliationStrategyFull,
			optionals: &[]string{"c"},
			setup: func(m *keycloakapiMocks.MockClientsClient) {
				realmScopes(m)
				linked(m, []string{"a", "c"}, nil)
			},
			wantStatus:  metav1.ConditionTrue,
			wantReason:  ReasonClientScopesSynced,
			wantMessage: "Client scopes synchronized; listed in another type: c (listed optional, linked default)",
		},
		{
			name:       "missing scope fails before any write",
			strategy:   keycloakApi.ReconciliationStrategyFull,
			defaults:   &[]string{"a", "missing"},
			optionals:  &[]string{"b"},
			setup:      realmScopes,
			wantErr:    "KeycloakClientScope",
			wantStatus: metav1.ConditionFalse,
			wantReason: ReasonKeycloakAPIError,
			wantInMsg:  "KeycloakClientScope",
		},
		{
			name:       "name in both lists, no Keycloak call",
			strategy:   keycloakApi.ReconciliationStrategyFull,
			defaults:   &[]string{"a"},
			optionals:  &[]string{"a"},
			setup:      func(*keycloakapiMocks.MockClientsClient) {},
			wantErr:    "listed in both",
			wantStatus: metav1.ConditionFalse,
			wantReason: ReasonConfigurationError,
			wantInMsg:  "listed in both",
		},
		{
			name:       "name in both lists fails in addOnly too",
			strategy:   keycloakApi.ReconciliationStrategyAddOnly,
			defaults:   &[]string{"a"},
			optionals:  &[]string{"a"},
			setup:      func(*keycloakapiMocks.MockClientsClient) {},
			wantErr:    "listed in both",
			wantStatus: metav1.ConditionFalse,
			wantReason: ReasonConfigurationError,
		},
		{
			name:       "empty name, no Keycloak call",
			strategy:   keycloakApi.ReconciliationStrategyFull,
			defaults:   &[]string{"a", ""},
			setup:      func(*keycloakapiMocks.MockClientsClient) {},
			wantErr:    "defaultClientScopes[1]",
			wantStatus: metav1.ConditionFalse,
			wantReason: ReasonConfigurationError,
			wantInMsg:  "defaultClientScopes[1]",
		},
		{
			name:       "blank name in addOnly, no Keycloak call",
			strategy:   keycloakApi.ReconciliationStrategyAddOnly,
			optionals:  &[]string{" "},
			setup:      func(*keycloakapiMocks.MockClientsClient) {},
			wantErr:    "optionalClientScopes[0]",
			wantStatus: metav1.ConditionFalse,
			wantReason: ReasonConfigurationError,
		},
		{
			name:     "unlink answers 404, tolerated",
			strategy: keycloakApi.ReconciliationStrategyFull,
			defaults: &[]string{},
			setup: func(m *keycloakapiMocks.MockClientsClient) {
				realmScopes(m)
				linked(m, []string{"c", "d"}, nil)
				call(m, "RemoveDefaultClientScope", "c", notFound)
				call(m, "RemoveDefaultClientScope", "d", nil)
			},
			wantStatus:  metav1.ConditionTrue,
			wantReason:  ReasonClientScopesSynced,
			wantMessage: synced,
		},
		{
			name:     "default unlink fails, no link attempted",
			strategy: keycloakApi.ReconciliationStrategyFull,
			defaults: &[]string{"a", "b"},
			setup: func(m *keycloakapiMocks.MockClientsClient) {
				realmScopes(m)
				linked(m, []string{"a", "c"}, nil)
				call(m, "RemoveDefaultClientScope", "c", serverError)
			},
			wantErr:    "failed to unlink default client scope",
			wantStatus: metav1.ConditionFalse,
			wantReason: ReasonKeycloakAPIError,
		},
		{
			name:      "optional unlink fails",
			strategy:  keycloakApi.ReconciliationStrategyFull,
			optionals: &[]string{},
			setup: func(m *keycloakapiMocks.MockClientsClient) {
				realmScopes(m)
				linked(m, nil, []string{"x"})
				call(m, "RemoveOptionalClientScope", "x", serverError)
			},
			wantErr:    "failed to unlink optional client scope",
			wantStatus: metav1.ConditionFalse,
			wantReason: ReasonKeycloakAPIError,
		},
		{
			name:     "default link fails after unlinks",
			strategy: keycloakApi.ReconciliationStrategyFull,
			defaults: &[]string{"a", "b"},
			setup: func(m *keycloakapiMocks.MockClientsClient) {
				realmScopes(m)
				linked(m, []string{"a", "c"}, nil)
				call(m, "RemoveDefaultClientScope", "c", nil)
				call(m, "AddDefaultClientScope", "b", serverError)
			},
			wantErr:    "failed to link default client scope",
			wantStatus: metav1.ConditionFalse,
			wantReason: ReasonKeycloakAPIError,
		},
		{
			name:      "optional link fails",
			strategy:  keycloakApi.ReconciliationStrategyFull,
			optionals: &[]string{"b"},
			setup: func(m *keycloakapiMocks.MockClientsClient) {
				realmScopes(m)
				linked(m, nil, nil)
				call(m, "AddOptionalClientScope", "b", serverError)
			},
			wantErr:    "failed to link optional client scope",
			wantStatus: metav1.ConditionFalse,
			wantReason: ReasonKeycloakAPIError,
		},
		{
			name:     "realm scopes lookup fails",
			strategy: keycloakApi.ReconciliationStrategyFull,
			defaults: &[]string{"a"},
			setup: func(m *keycloakapiMocks.MockClientsClient) {
				m.On("GetRealmClientScopes", mock.Anything, realm).
					Return(nil, (*keycloakapi.Response)(nil), boom).Once()
			},
			wantErr:    "boom",
			wantStatus: metav1.ConditionFalse,
			wantReason: ReasonKeycloakAPIError,
		},
		{
			name:     "default scopes read fails",
			strategy: keycloakApi.ReconciliationStrategyFull,
			defaults: &[]string{"a"},
			setup: func(m *keycloakapiMocks.MockClientsClient) {
				realmScopes(m)
				m.On("GetDefaultClientScopes", mock.Anything, realm, clientUUID).
					Return(nil, (*keycloakapi.Response)(nil), boom).Once()
			},
			wantErr:    "boom",
			wantStatus: metav1.ConditionFalse,
			wantReason: ReasonKeycloakAPIError,
		},
		{
			name:     "optional scopes read fails",
			strategy: keycloakApi.ReconciliationStrategyFull,
			defaults: &[]string{"a"},
			setup: func(m *keycloakapiMocks.MockClientsClient) {
				realmScopes(m)
				m.On("GetDefaultClientScopes", mock.Anything, realm, clientUUID).
					Return(representations("a"), (*keycloakapi.Response)(nil), nil).Once()
				m.On("GetOptionalClientScopes", mock.Anything, realm, clientUUID).
					Return(nil, (*keycloakapi.Response)(nil), boom).Once()
			},
			wantErr:    "boom",
			wantStatus: metav1.ConditionFalse,
			wantReason: ReasonKeycloakAPIError,
		},
		{
			name:     "addOnly: links the missing scope and unlinks nothing",
			strategy: keycloakApi.ReconciliationStrategyAddOnly,
			defaults: &[]string{"a", "b"},
			setup: func(m *keycloakapiMocks.MockClientsClient) {
				realmScopes(m)
				linked(m, []string{"a", "c"}, []string{"x"})
				call(m, "AddDefaultClientScope", "b", nil)
			},
			wantStatus:  metav1.ConditionTrue,
			wantReason:  ReasonClientScopesSynced,
			wantMessage: synced,
		},
		{
			name:      "addOnly: empty lists do nothing",
			strategy:  keycloakApi.ReconciliationStrategyAddOnly,
			defaults:  &[]string{},
			optionals: &[]string{},
			setup: func(m *keycloakapiMocks.MockClientsClient) {
				realmScopes(m)
				linked(m, []string{"a"}, []string{"x"})
			},
			wantStatus:  metav1.ConditionTrue,
			wantReason:  ReasonClientScopesSynced,
			wantMessage: synced,
		},
		{
			name:      "addOnly: leaves a scope linked as default and names it",
			strategy:  keycloakApi.ReconciliationStrategyAddOnly,
			optionals: &[]string{"c"},
			setup: func(m *keycloakapiMocks.MockClientsClient) {
				realmScopes(m)
				linked(m, []string{"c"}, nil)
			},
			wantStatus:  metav1.ConditionTrue,
			wantReason:  ReasonClientScopesSynced,
			wantMessage: "Client scopes synchronized; listed in another type: c (listed optional, linked default)",
		},
		{
			name:     "realm scopes without name or ID are ignored",
			strategy: keycloakApi.ReconciliationStrategyFull,
			defaults: &[]string{"a"},
			setup: func(m *keycloakapiMocks.MockClientsClient) {
				m.On("GetRealmClientScopes", mock.Anything, realm).
					Return([]keycloakapi.ClientScopeRepresentation{
						{Id: ptr.To("id-nameless")},
						{Name: ptr.To("idless")},
						{Id: ptr.To(scopeID("a")), Name: ptr.To("a")},
					}, (*keycloakapi.Response)(nil), nil).Once()
				linked(m, nil, nil)
				call(m, "AddDefaultClientScope", "a", nil)
			},
			wantStatus:  metav1.ConditionTrue,
			wantReason:  ReasonClientScopesSynced,
			wantMessage: synced,
		},
		{
			name:      "full: empty optional list unlinks every optional scope",
			strategy:  keycloakApi.ReconciliationStrategyFull,
			optionals: &[]string{},
			setup: func(m *keycloakapiMocks.MockClientsClient) {
				realmScopes(m)
				linked(m, []string{"a"}, []string{"x", "b"})
				call(m, "RemoveOptionalClientScope", "x", nil)
				call(m, "RemoveOptionalClientScope", "b", nil)
			},
			wantStatus:  metav1.ConditionTrue,
			wantReason:  ReasonClientScopesSynced,
			wantMessage: synced,
		},
		{
			name:      "full: optional scope moves to default, unlink first",
			strategy:  keycloakApi.ReconciliationStrategyFull,
			defaults:  &[]string{"c"},
			optionals: &[]string{"x"},
			setup: func(m *keycloakapiMocks.MockClientsClient) {
				realmScopes(m)
				linked(m, nil, []string{"c", "x"})

				del := call(m, "RemoveOptionalClientScope", "c", nil)
				call(m, "AddDefaultClientScope", "c", nil).NotBefore(del)
			},
			wantStatus:  metav1.ConditionTrue,
			wantReason:  ReasonClientScopesSynced,
			wantMessage: synced,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			s := runtime.NewScheme()
			require.NoError(t, keycloakApi.AddToScheme(s))
			require.NoError(t, corev1.AddToScheme(s))

			cl := &keycloakApi.KeycloakClient{
				ObjectMeta: metav1.ObjectMeta{Name: testClientName, Namespace: testClientNamespace, Generation: 3},
				Spec: keycloakApi.KeycloakClientSpec{
					ClientId:               testClientID,
					ReconciliationStrategy: tt.strategy,
					DefaultClientScopes:    tt.defaults,
					OptionalClientScopes:   tt.optionals,
				},
			}
			k8sClient := fake.NewClientBuilder().
				WithScheme(s).
				WithStatusSubresource(&keycloakApi.KeycloakClient{}).
				WithObjects(cl).
				Build()

			clientsMock := keycloakapiMocks.NewMockClientsClient(t)
			tt.setup(clientsMock)

			h := NewPutClientScope(&keycloakapi.KeycloakClient{Clients: clientsMock}, k8sClient)
			err := h.Serve(
				ctrl.LoggerInto(context.Background(), logr.Discard()),
				cl,
				realm,
				&ClientContext{ClientUUID: clientUUID},
			)

			if tt.wantErr == "" {
				require.NoError(t, err)
			} else {
				require.ErrorContains(t, err, tt.wantErr)
			}

			cond := meta.FindStatusCondition(cl.Status.Conditions, ConditionClientScopesSynced)
			require.NotNil(t, cond, "condition not found")
			require.Equal(t, tt.wantStatus, cond.Status)
			require.Equal(t, tt.wantReason, cond.Reason)
			require.Equal(t, cl.Generation, cond.ObservedGeneration)

			if tt.wantMessage != "" {
				require.Equal(t, tt.wantMessage, cond.Message)
			}

			if tt.wantInMsg != "" {
				require.Contains(t, cond.Message, tt.wantInMsg)
			}
		})
	}
}
