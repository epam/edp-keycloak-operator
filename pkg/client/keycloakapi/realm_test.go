package keycloakapi_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"k8s.io/utils/ptr"

	"github.com/epam/edp-keycloak-operator/pkg/client/keycloakapi"
	"github.com/epam/edp-keycloak-operator/pkg/fakehttp"
	"github.com/epam/edp-keycloak-operator/pkg/testutils"
)

func TestRealmClient_CRUD(t *testing.T) {
	keycloakURL := testutils.GetKeycloakURLOrSkip(t)
	t.Parallel()

	c, err := keycloakapi.NewKeycloakClient(
		context.Background(),
		keycloakURL,
		keycloakapi.DefaultAdminClientID,
		keycloakapi.WithPasswordGrant(keycloakapi.DefaultAdminUsername, keycloakapi.DefaultAdminPassword),
	)
	require.NoError(t, err)

	ctx := context.Background()

	// Generate unique realm name to avoid conflicts
	realmName := testutils.UniqueName("test-realm-realm-crud")
	displayName := "Test Realm for CRUD"
	enabled := true

	// Ensure cleanup happens even if test fails
	t.Cleanup(func() {
		_, _ = c.Realms.DeleteRealm(context.Background(), realmName)
	})

	// 1. Create test realm
	realm := keycloakapi.RealmRepresentation{
		Realm:       &realmName,
		DisplayName: &displayName,
		Enabled:     &enabled,
	}

	resp, err := c.Realms.CreateRealm(ctx, realm)
	require.NoError(t, err)
	require.NotNil(t, resp)
	require.NotNil(t, resp.HTTPResponse)

	// 2. Get realm and verify
	retrievedRealm, resp, err := c.Realms.GetRealm(ctx, realmName)
	require.NoError(t, err)
	require.NotNil(t, resp)
	require.NotNil(t, resp.HTTPResponse)
	require.NotNil(t, retrievedRealm)
	require.Equal(t, realmName, *retrievedRealm.Realm)
	require.Equal(t, displayName, *retrievedRealm.DisplayName)
	require.Equal(t, enabled, *retrievedRealm.Enabled)

	// 3. Update realm settings
	updatedDisplayName := "Updated Test Realm"
	realm = keycloakapi.RealmRepresentation{
		Realm:       &realmName,
		DisplayName: &updatedDisplayName,
		Enabled:     &enabled,
	}

	resp, err = c.Realms.UpdateRealm(ctx, realmName, realm)
	require.NoError(t, err)
	require.NotNil(t, resp)
	require.NotNil(t, resp.HTTPResponse)

	// 4. Get realm and verify update
	updatedRealm, resp, err := c.Realms.GetRealm(ctx, realmName)
	require.NoError(t, err)
	require.NotNil(t, resp)
	require.NotNil(t, updatedRealm)
	require.Equal(t, updatedDisplayName, *updatedRealm.DisplayName, "DisplayName should be updated")

	// 5. Delete realm
	resp, err = c.Realms.DeleteRealm(ctx, realmName)
	require.NoError(t, err)
	require.NotNil(t, resp)
	require.NotNil(t, resp.HTTPResponse)

	// 6. Verify deletion (Get should fail with 404)
	_, _, err = c.Realms.GetRealm(ctx, realmName)
	require.Error(t, err)

	require.True(t, keycloakapi.IsNotFound(err), "Expected 404 Not Found error")
}

func TestRealmClient_GetRealm(t *testing.T) {
	keycloakURL := testutils.GetKeycloakURLOrSkip(t)
	t.Parallel()

	c, err := keycloakapi.NewKeycloakClient(
		context.Background(),
		keycloakURL,
		keycloakapi.DefaultAdminClientID,
		keycloakapi.WithPasswordGrant(keycloakapi.DefaultAdminUsername, keycloakapi.DefaultAdminPassword),
	)
	require.NoError(t, err)

	ctx := context.Background()

	// Test getting the master realm (should always exist)
	realm, resp, err := c.Realms.GetRealm(ctx, keycloakapi.MasterRealm)
	require.NoError(t, err)
	require.NotNil(t, resp)
	require.NotNil(t, resp.HTTPResponse)
	require.NotNil(t, realm)
	require.Equal(t, keycloakapi.MasterRealm, *realm.Realm)
	require.NotNil(t, realm.Enabled)
	require.True(t, *realm.Enabled)
}

func TestRealmClient_GetRealm_NotFound(t *testing.T) {
	keycloakURL := testutils.GetKeycloakURLOrSkip(t)
	ctx := context.Background()

	t.Parallel()

	c, err := keycloakapi.NewKeycloakClient(
		ctx,
		keycloakURL,
		keycloakapi.DefaultAdminClientID,
		keycloakapi.WithPasswordGrant(keycloakapi.DefaultAdminUsername, keycloakapi.DefaultAdminPassword),
	)
	require.NoError(t, err)

	// Test getting a non-existent realm
	realm, resp, err := c.Realms.GetRealm(ctx, "nonexistent-realm-12345")
	require.Error(t, err)

	require.True(t, keycloakapi.IsNotFound(err), "Should return 404 error for non-existent realm")
	require.Nil(t, realm, "Realm should be nil for error response")
	require.NotNil(t, resp, "Response should be present even for error")
}

func TestRealmClient_DeleteRealm_NotFound(t *testing.T) {
	keycloakURL := testutils.GetKeycloakURLOrSkip(t)
	ctx := context.Background()

	t.Parallel()

	c, err := keycloakapi.NewKeycloakClient(
		ctx,
		keycloakURL,
		keycloakapi.DefaultAdminClientID,
		keycloakapi.WithPasswordGrant(keycloakapi.DefaultAdminUsername, keycloakapi.DefaultAdminPassword),
	)
	require.NoError(t, err)

	// Test deleting a non-existent realm
	resp, err := c.Realms.DeleteRealm(ctx, "nonexistent-realm-12345")
	require.Error(t, err)

	require.True(t, keycloakapi.IsNotFound(err), "Should return 404 error for non-existent realm")
	require.NotNil(t, resp, "Response should be present even for error")
	require.NotNil(t, resp.HTTPResponse, "HTTPResponse should be present even for error")
}

func TestRealmClient_SetRealmBrowserFlow(t *testing.T) {
	keycloakURL := testutils.GetKeycloakURLOrSkip(t)
	t.Parallel()

	c, err := keycloakapi.NewKeycloakClient(
		context.Background(),
		keycloakURL,
		keycloakapi.DefaultAdminClientID,
		keycloakapi.WithPasswordGrant(keycloakapi.DefaultAdminUsername, keycloakapi.DefaultAdminPassword),
	)
	require.NoError(t, err)

	ctx := context.Background()

	realmName := testutils.UniqueName("test-realm-browser-flow")
	enabled := true

	t.Cleanup(func() {
		_, _ = c.Realms.DeleteRealm(context.Background(), realmName)
	})

	resp, err := c.Realms.CreateRealm(ctx, keycloakapi.RealmRepresentation{
		Realm:   &realmName,
		Enabled: &enabled,
	})
	require.NoError(t, err)
	require.NotNil(t, resp)

	// "browser" is the default flow that always exists in every Keycloak realm
	resp, err = c.Realms.SetRealmBrowserFlow(ctx, realmName, "browser") //nolint:staticcheck // deprecated method under test
	require.NoError(t, err)
	require.NotNil(t, resp)
	require.NotNil(t, resp.HTTPResponse)

	// Verify the browser flow was set
	realm, _, err := c.Realms.GetRealm(ctx, realmName)
	require.NoError(t, err)
	require.NotNil(t, realm)
	require.NotNil(t, realm.BrowserFlow)
	require.Equal(t, "browser", *realm.BrowserFlow)
}

func TestRealmClient_SetRealmBrowserFlow_RealmNotFound(t *testing.T) {
	keycloakURL := testutils.GetKeycloakURLOrSkip(t)
	t.Parallel()

	c, err := keycloakapi.NewKeycloakClient(
		context.Background(),
		keycloakURL,
		keycloakapi.DefaultAdminClientID,
		keycloakapi.WithPasswordGrant(keycloakapi.DefaultAdminUsername, keycloakapi.DefaultAdminPassword),
	)
	require.NoError(t, err)

	resp, err := c.Realms.SetRealmBrowserFlow( //nolint:staticcheck // deprecated method under test
		context.Background(), "nonexistent-realm-12345", "browser",
	)
	require.Error(t, err)
	require.True(t, keycloakapi.IsNotFound(err))
	require.NotNil(t, resp)
}

func TestRealmClient_GetAuthenticationFlows(t *testing.T) {
	keycloakURL := testutils.GetKeycloakURLOrSkip(t)
	t.Parallel()

	c, err := keycloakapi.NewKeycloakClient(
		context.Background(),
		keycloakURL,
		keycloakapi.DefaultAdminClientID,
		keycloakapi.WithPasswordGrant(keycloakapi.DefaultAdminUsername, keycloakapi.DefaultAdminPassword),
	)
	require.NoError(t, err)

	ctx := context.Background()

	realmName := testutils.UniqueName("test-realm-auth-flows")
	enabled := true

	t.Cleanup(func() {
		_, _ = c.Realms.DeleteRealm(context.Background(), realmName)
	})

	_, err = c.Realms.CreateRealm(ctx, keycloakapi.RealmRepresentation{
		Realm:   &realmName,
		Enabled: &enabled,
	})
	require.NoError(t, err)

	flows, resp, err := c.Realms.GetAuthenticationFlows(ctx, realmName)
	require.NoError(t, err)
	require.NotNil(t, resp)
	require.Greater(t, len(flows), 0, "realm should have built-in authentication flows")

	// "browser" flow is always present in every Keycloak realm
	found := false

	for _, f := range flows {
		if f.Alias != nil && *f.Alias == "browser" {
			found = true
			break
		}
	}

	require.True(t, found, "browser flow should exist in every realm")
}

func TestRealmClient_GetAuthenticationFlows_RealmNotFound(t *testing.T) {
	keycloakURL := testutils.GetKeycloakURLOrSkip(t)
	t.Parallel()

	c, err := keycloakapi.NewKeycloakClient(
		context.Background(),
		keycloakURL,
		keycloakapi.DefaultAdminClientID,
		keycloakapi.WithPasswordGrant(keycloakapi.DefaultAdminUsername, keycloakapi.DefaultAdminPassword),
	)
	require.NoError(t, err)

	_, resp, err := c.Realms.GetAuthenticationFlows(context.Background(), "nonexistent-realm-12345")
	require.Error(t, err)
	require.True(t, keycloakapi.IsNotFound(err))
	require.NotNil(t, resp)
}

func TestRealmClient_GetRealms(t *testing.T) {
	keycloakURL := testutils.GetKeycloakURLOrSkip(t)
	t.Parallel()

	c, err := keycloakapi.NewKeycloakClient(
		context.Background(),
		keycloakURL,
		keycloakapi.DefaultAdminClientID,
		keycloakapi.WithPasswordGrant(keycloakapi.DefaultAdminUsername, keycloakapi.DefaultAdminPassword),
	)
	require.NoError(t, err)

	ctx := context.Background()

	// Keycloak streams GET /admin/realms. A realm deleted by a parallel suite
	// mid-stream truncates the body and appends an error object under HTTP 200,
	// which fails JSON decoding. Retry until a full body arrives.
	var realms []keycloakapi.RealmRepresentation

	require.EventuallyWithT(t, func(ct *assert.CollectT) {
		var (
			resp *keycloakapi.Response
			err  error
		)

		realms, resp, err = c.Realms.GetRealms(ctx)
		assert.NoError(ct, err)
		assert.NotNil(ct, resp)
	}, 10*time.Second, time.Second)

	require.Greater(t, len(realms), 0, "at least the master realm should exist")

	found := false

	for _, r := range realms {
		if r.Realm != nil && *r.Realm == keycloakapi.MasterRealm {
			found = true

			break
		}
	}

	require.True(t, found, "master realm should be in the list")
}

func TestRealmClient_GetRealmKeys(t *testing.T) {
	keycloakURL := testutils.GetKeycloakURLOrSkip(t)
	t.Parallel()

	c, err := keycloakapi.NewKeycloakClient(
		context.Background(),
		keycloakURL,
		keycloakapi.DefaultAdminClientID,
		keycloakapi.WithPasswordGrant(keycloakapi.DefaultAdminUsername, keycloakapi.DefaultAdminPassword),
	)
	require.NoError(t, err)

	ctx := context.Background()

	realmName := testutils.UniqueName("test-realm-keys")

	t.Cleanup(func() {
		_, _ = c.Realms.DeleteRealm(context.Background(), realmName)
	})

	_, err = c.Realms.CreateRealm(ctx, keycloakapi.RealmRepresentation{
		Realm:   &realmName,
		Enabled: ptr.To(true),
	})
	require.NoError(t, err)

	keys, resp, err := c.Realms.GetRealmKeys(ctx, realmName)
	require.NoError(t, err)
	require.NotNil(t, resp)
	require.NotNil(t, keys)
	require.NotNil(t, keys.Keys)
	require.Greater(t, len(*keys.Keys), 0, "realm should have at least one key")
}

func TestRealmClient_GetRealmLocalization(t *testing.T) {
	keycloakURL := testutils.GetKeycloakURLOrSkip(t)
	t.Parallel()

	c, err := keycloakapi.NewKeycloakClient(
		context.Background(),
		keycloakURL,
		keycloakapi.DefaultAdminClientID,
		keycloakapi.WithPasswordGrant(keycloakapi.DefaultAdminUsername, keycloakapi.DefaultAdminPassword),
	)
	require.NoError(t, err)

	ctx := context.Background()

	realmName := testutils.UniqueName("test-realm-localization")

	t.Cleanup(func() {
		_, _ = c.Realms.DeleteRealm(context.Background(), realmName)
	})

	_, err = c.Realms.CreateRealm(ctx, keycloakapi.RealmRepresentation{
		Realm:   &realmName,
		Enabled: ptr.To(true),
	})
	require.NoError(t, err)

	// A fresh realm may have no localization entries for "en" — that is valid.
	localization, resp, err := c.Realms.GetRealmLocalization(ctx, realmName, "en")
	require.NoError(t, err)
	require.NotNil(t, resp)
	// localization can be nil when no entries exist for the locale.
	_ = localization
}

func TestRealmClient_PostRealmLocalization(t *testing.T) {
	keycloakURL := testutils.GetKeycloakURLOrSkip(t)
	t.Parallel()

	c, err := keycloakapi.NewKeycloakClient(
		context.Background(),
		keycloakURL,
		keycloakapi.DefaultAdminClientID,
		keycloakapi.WithPasswordGrant(keycloakapi.DefaultAdminUsername, keycloakapi.DefaultAdminPassword),
	)
	require.NoError(t, err)

	ctx := context.Background()

	realmName := testutils.UniqueName("test-realm-localization-post")

	t.Cleanup(func() {
		_, _ = c.Realms.DeleteRealm(context.Background(), realmName)
	})

	_, err = c.Realms.CreateRealm(ctx, keycloakapi.RealmRepresentation{
		Realm:   &realmName,
		Enabled: ptr.To(true),
	})
	require.NoError(t, err)

	_, err = c.Realms.PostRealmLocalization(ctx, realmName, "en", map[string]string{
		"customTestKey": "customTestValue",
	})
	require.NoError(t, err)

	got, resp, err := c.Realms.GetRealmLocalization(ctx, realmName, "en")
	require.NoError(t, err)
	require.NotNil(t, resp)
	require.NotNil(t, got)
	assert.Equal(t, "customTestValue", got["customTestKey"])
}

func TestRealmClient_SetRealmBrowserFlow_NonJSONBody(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		build func() *fakehttp.ServerBuilder
	}{
		{
			name: "200 html body",
			build: func() *fakehttp.ServerBuilder {
				return fakehttp.NewServerBuilder().
					AddKeycloakAuthResponders().
					AddStringResponder("/admin/realms/test-realm", "<html>proxy</html>")
			},
		},
		{
			name: "204 empty",
			build: func() *fakehttp.ServerBuilder {
				return fakehttp.NewServerBuilder().
					AddKeycloakAuthResponders().
					AddStringResponderWithCode(http.StatusNoContent, "/admin/realms/test-realm", "")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			server := tt.build().BuildAndStart()
			t.Cleanup(server.Close)

			ctx := context.Background()

			kc, err := keycloakapi.NewKeycloakClient(ctx, server.GetURL(), "admin-cli", keycloakapi.WithClientSecret("secret"))
			require.NoError(t, err)

			resp, err := kc.Realms.SetRealmBrowserFlow(ctx, "test-realm", "browser") //nolint:staticcheck // deprecated method under test
			require.ErrorIs(t, err, keycloakapi.ErrNilRealmRepresentation)
			require.NotNil(t, resp)
		})
	}
}
