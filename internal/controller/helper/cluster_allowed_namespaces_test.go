package helper

import (
	"context"
	"errors"
	"testing"

	"github.com/go-logr/logr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	k8sErrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	"github.com/epam/edp-keycloak-operator/api/common"
	keycloakApi "github.com/epam/edp-keycloak-operator/api/v1"
	keycloakAlpha "github.com/epam/edp-keycloak-operator/api/v1alpha1"
	"github.com/epam/edp-keycloak-operator/pkg/client/keycloakapi"
	"github.com/epam/edp-keycloak-operator/pkg/clusterref"
	"github.com/epam/edp-keycloak-operator/pkg/destination"
	"github.com/epam/edp-keycloak-operator/pkg/fakehttp"
)

const (
	allowlistOperatorNS = "operator-ns"
	allowlistTenantNS   = "team"
	allowlistClusterKC  = "shared-keycloak"
	allowlistClusterRlm = "shared-realm"
	allowlistRealmCR    = "tenant-realm"
)

func allowlistScheme(t *testing.T) *runtime.Scheme {
	t.Helper()

	s := runtime.NewScheme()
	require.NoError(t, keycloakApi.AddToScheme(s))
	require.NoError(t, keycloakAlpha.AddToScheme(s))
	require.NoError(t, corev1.AddToScheme(s))

	return s
}

func allowlistClusterKeycloak(url string, connected bool, list *[]common.NamespaceName) *keycloakAlpha.ClusterKeycloak {
	return &keycloakAlpha.ClusterKeycloak{
		ObjectMeta: metav1.ObjectMeta{Name: allowlistClusterKC},
		Spec: keycloakAlpha.ClusterKeycloakSpec{
			Url:               url,
			Secret:            testKeycloakSecretName,
			AllowedNamespaces: list,
		},
		Status: keycloakAlpha.ClusterKeycloakStatus{Connected: connected},
	}
}

func allowlistClusterRealm(list *[]common.NamespaceName) *keycloakAlpha.ClusterKeycloakRealm {
	return &keycloakAlpha.ClusterKeycloakRealm{
		ObjectMeta: metav1.ObjectMeta{Name: allowlistClusterRlm},
		Spec: keycloakAlpha.ClusterKeycloakRealmSpec{
			RealmName:          "realm-a",
			ClusterKeycloakRef: allowlistClusterKC,
			AllowedNamespaces:  list,
		},
	}
}

func allowlistTenantRealm(namespace string) *keycloakApi.KeycloakRealm {
	return &keycloakApi.KeycloakRealm{
		ObjectMeta: metav1.ObjectMeta{Name: allowlistRealmCR, Namespace: namespace},
		Spec: keycloakApi.KeycloakRealmSpec{
			RealmName:   "realm-b",
			KeycloakRef: common.KeycloakRef{Kind: keycloakAlpha.ClusterKeycloakKind, Name: allowlistClusterKC},
		},
	}
}

func allowlistTenantGroup(realmKind, realmName string) *keycloakApi.KeycloakRealmGroup {
	return &keycloakApi.KeycloakRealmGroup{
		ObjectMeta: metav1.ObjectMeta{Name: testGroupName, Namespace: allowlistTenantNS},
		Spec: keycloakApi.KeycloakRealmGroupSpec{
			RealmRef: common.RealmRef{Kind: realmKind, Name: realmName},
		},
	}
}

func allowlistHelper(t *testing.T, objects ...client.Object) *Helper {
	t.Helper()

	s := allowlistScheme(t)
	h, err := MakeHelper(
		fake.NewClientBuilder().WithScheme(s).WithObjects(objects...).Build(),
		s,
		allowlistOperatorNS,
		destination.AllowAll(),
		EnableClusterMode(true),
	)
	require.NoError(t, err)

	return h
}

var errUnexpectedClusterGet = errors.New("unexpected Get of a cluster kind")

// A helper without EnableClusterMode reads no cluster kind: the Get of either kind fails the test client.
func TestHelper_ClusterModeOff(t *testing.T) {
	t.Parallel()

	listTeam := ptr.To([]common.NamespaceName{allowlistTenantNS})

	tests := []struct {
		name string
		call func(ctx context.Context, h *Helper) error
	}{
		{
			name: "realmRef to ClusterKeycloakRealm",
			call: func(ctx context.Context, h *Helper) error {
				_, _, err := h.CreateKeycloakClientFromRealmRef(
					ctx, allowlistTenantGroup(keycloakAlpha.ClusterKeycloakRealmKind, allowlistClusterRlm))

				return err
			},
		},
		{
			name: "KeycloakRealm keycloakRef to ClusterKeycloak",
			call: func(ctx context.Context, h *Helper) error {
				_, err := h.CreateKeycloakClientFromRealm(ctx, allowlistTenantRealm(allowlistTenantNS))

				return err
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			s := allowlistScheme(t)
			cl := fake.NewClientBuilder().
				WithScheme(s).
				WithObjects(allowlistClusterKeycloak("https://keycloak.example.com", true, listTeam), allowlistClusterRealm(listTeam)).
				WithInterceptorFuncs(interceptor.Funcs{
					Get: func(ctx context.Context, c client.WithWatch, key client.ObjectKey, obj client.Object, opts ...client.GetOption) error {
						switch obj.(type) {
						case *keycloakAlpha.ClusterKeycloak, *keycloakAlpha.ClusterKeycloakRealm:
							return errUnexpectedClusterGet
						}

						return c.Get(ctx, key, obj, opts...)
					},
				}).
				Build()

			h, err := MakeHelper(cl, s, allowlistOperatorNS, destination.AllowAll())
			require.NoError(t, err)

			err = tt.call(ctrl.LoggerInto(context.Background(), logr.Discard()), h)

			require.ErrorIs(t, err, clusterref.ErrClusterModeDisabled)
			assert.NotErrorIs(t, err, clusterref.ErrNamespaceNotAllowed)
			assert.NotErrorIs(t, err, errUnexpectedClusterGet)
			assert.NotErrorIs(t, err, ErrKeycloakIsNotAvailable)
		})
	}
}

// Every client path to a cluster kind checks the referrer namespace first.
// An unconnected ClusterKeycloak returns the denial, not ErrKeycloakIsNotAvailable.
func TestHelper_ClusterKindNamespaceAllowlist(t *testing.T) {
	t.Parallel()

	const url = "https://keycloak.example.com"

	listTeam := ptr.To([]common.NamespaceName{allowlistTenantNS})
	listNone := ptr.To([]common.NamespaceName{})
	listOther := ptr.To([]common.NamespaceName{"other"})

	tests := []struct {
		name    string
		objects []client.Object
		call    func(ctx context.Context, h *Helper) error
		wantErr error
	}{
		{
			name:    "KeycloakRealm in the operator namespace, list unset: allowed",
			objects: []client.Object{allowlistClusterKeycloak(url, false, nil)},
			call: func(ctx context.Context, h *Helper) error {
				_, err := h.CreateKeycloakClientFromRealm(ctx, allowlistTenantRealm(allowlistOperatorNS))
				return err
			},
			wantErr: ErrKeycloakIsNotAvailable,
		},
		{
			name:    "KeycloakRealm in another namespace, list unset, not connected: denied",
			objects: []client.Object{allowlistClusterKeycloak(url, false, nil)},
			call: func(ctx context.Context, h *Helper) error {
				_, err := h.CreateKeycloakClientFromRealm(ctx, allowlistTenantRealm(allowlistTenantNS))
				return err
			},
			wantErr: clusterref.ErrNamespaceNotAllowed,
		},
		{
			name:    "KeycloakRealm in a listed namespace: allowed",
			objects: []client.Object{allowlistClusterKeycloak(url, false, listTeam)},
			call: func(ctx context.Context, h *Helper) error {
				_, err := h.CreateKeycloakClientFromRealm(ctx, allowlistTenantRealm(allowlistTenantNS))
				return err
			},
			wantErr: ErrKeycloakIsNotAvailable,
		},
		{
			name:    "KeycloakRealm in the operator namespace, list without it: denied",
			objects: []client.Object{allowlistClusterKeycloak(url, false, listTeam)},
			call: func(ctx context.Context, h *Helper) error {
				_, err := h.CreateKeycloakClientFromRealm(ctx, allowlistTenantRealm(allowlistOperatorNS))
				return err
			},
			wantErr: clusterref.ErrNamespaceNotAllowed,
		},
		{
			name: "realmRef to ClusterKeycloakRealm, list unset: denied",
			objects: []client.Object{
				allowlistClusterKeycloak(url, false, listTeam),
				allowlistClusterRealm(nil),
			},
			call: func(ctx context.Context, h *Helper) error {
				_, _, err := h.CreateKeycloakClientFromRealmRef(
					ctx, allowlistTenantGroup(keycloakAlpha.ClusterKeycloakRealmKind, allowlistClusterRlm))
				return err
			},
			wantErr: clusterref.ErrNamespaceNotAllowed,
		},
		{
			name: "realmRef to ClusterKeycloakRealm: realm list governs: ClusterKeycloak list is not checked",
			objects: []client.Object{
				allowlistClusterKeycloak(url, false, listNone),
				allowlistClusterRealm(listTeam),
			},
			call: func(ctx context.Context, h *Helper) error {
				_, _, err := h.CreateKeycloakClientFromRealmRef(
					ctx, allowlistTenantGroup(keycloakAlpha.ClusterKeycloakRealmKind, allowlistClusterRlm))
				return err
			},
			wantErr: ErrKeycloakIsNotAvailable,
		},
		{
			name: "realmRef to ClusterKeycloakRealm: realm list unset, ClusterKeycloak list names the namespace: denied",
			objects: []client.Object{
				allowlistClusterKeycloak(url, false, listTeam),
				allowlistClusterRealm(nil),
			},
			call: func(ctx context.Context, h *Helper) error {
				_, _, err := h.CreateKeycloakClientFromRealmRef(
					ctx, allowlistTenantGroup(keycloakAlpha.ClusterKeycloakRealmKind, allowlistClusterRlm))
				return err
			},
			wantErr: clusterref.ErrNamespaceNotAllowed,
		},
		{
			name: "realmRef to KeycloakRealm that uses a ClusterKeycloak without the namespace: denied",
			objects: []client.Object{
				allowlistClusterKeycloak(url, false, listOther),
				allowlistTenantRealm(allowlistTenantNS),
			},
			call: func(ctx context.Context, h *Helper) error {
				_, _, err := h.CreateKeycloakClientFromRealmRef(
					ctx, allowlistTenantGroup(keycloakApi.KeycloakRealmKind, allowlistRealmCR))
				return err
			},
			wantErr: clusterref.ErrNamespaceNotAllowed,
		},
		{
			name: "ClusterKeycloakRealm is not checked against the ClusterKeycloak list",
			objects: []client.Object{
				allowlistClusterKeycloak(url, false, listNone),
				allowlistClusterRealm(nil),
			},
			call: func(ctx context.Context, h *Helper) error {
				_, err := h.CreateKeycloakClientFromClusterRealm(ctx, allowlistClusterRealm(nil))
				return err
			},
			wantErr: ErrKeycloakIsNotAvailable,
		},
		{
			name: "tenant already owned by the cluster kind is still denied",
			objects: []client.Object{
				allowlistClusterKeycloak(url, false, listTeam),
				allowlistClusterRealm(nil),
			},
			call: func(ctx context.Context, h *Helper) error {
				group := allowlistTenantGroup(keycloakAlpha.ClusterKeycloakRealmKind, allowlistClusterRlm)
				group.OwnerReferences = []metav1.OwnerReference{{
					APIVersion: keycloakAlpha.GroupVersion.String(),
					Kind:       keycloakAlpha.ClusterKeycloakRealmKind,
					Name:       allowlistClusterRlm,
					Controller: ptr.To(true),
				}}

				_, _, err := h.CreateKeycloakClientFromRealmRef(ctx, group)

				return err
			},
			wantErr: clusterref.ErrNamespaceNotAllowed,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			h := allowlistHelper(t, tt.objects...)
			ctx := ctrl.LoggerInto(context.Background(), logr.Discard())

			err := tt.call(ctx, h)

			require.ErrorIs(t, err, tt.wantErr)

			if tt.wantErr == clusterref.ErrNamespaceNotAllowed {
				assert.NotErrorIs(t, err, ErrKeycloakIsNotAvailable)
			}
		})
	}
}

// A missing ClusterKeycloakRealm still releases the finalizers of a deleting tenant.
func TestHelper_CreateKeycloakClientFromRealmRef_MissingClusterRealmWhileDeleting(t *testing.T) {
	t.Parallel()

	h := allowlistHelper(t)
	group := allowlistTenantGroup(keycloakAlpha.ClusterKeycloakRealmKind, allowlistClusterRlm)
	group.DeletionTimestamp = &metav1.Time{Time: metav1.Now().Time}

	_, _, err := h.CreateKeycloakClientFromRealmRef(context.Background(), group)

	require.ErrorIs(t, err, ErrKeycloakRealmNotFound)
}

// Deleting a denied tenant keeps its finalizers and never calls Keycloak; listing the namespace lets
// the next retry delete the Keycloak object and release the finalizers.
func TestReconcileRealmRef_DeniedNamespaceKeepsFinalizers(t *testing.T) {
	t.Parallel()

	mockServer := fakehttp.NewServerBuilder().AddKeycloakAuthResponders().BuildAndStart()
	t.Cleanup(mockServer.Close)

	s := allowlistScheme(t)
	key := client.ObjectKey{Namespace: allowlistTenantNS, Name: "scope"}

	now := metav1.Now()
	scope := &keycloakApi.KeycloakClientScope{
		ObjectMeta: metav1.ObjectMeta{
			Namespace:         key.Namespace,
			Name:              key.Name,
			Finalizers:        []string{common.FinalizerName},
			DeletionTimestamp: &now,
		},
		Spec: keycloakApi.KeycloakClientScopeSpec{
			RealmRef: common.RealmRef{Kind: keycloakAlpha.ClusterKeycloakRealmKind, Name: allowlistClusterRlm},
		},
	}

	secret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: testKeycloakSecretName, Namespace: allowlistOperatorNS},
		Data:       map[string][]byte{"username": []byte("admin"), testPasswordKey: []byte("admin123")},
	}

	cl := fake.NewClientBuilder().
		WithScheme(s).
		WithStatusSubresource(&keycloakApi.KeycloakClientScope{}).
		WithObjects(scope, secret, allowlistClusterKeycloak(mockServer.GetURL(), true, nil), allowlistClusterRealm(nil)).
		Build()

	h, err := MakeHelper(cl, s, allowlistOperatorNS, destination.AllowAll(), EnableClusterMode(true))
	require.NoError(t, err)

	removed := 0
	cfg := RealmRefReconcile[*keycloakApi.KeycloakClientScope]{
		Kind:       testKind,
		Helper:     h,
		Finalizers: []string{common.FinalizerName},
		Remove: func(context.Context, *keycloakApi.KeycloakClientScope, *keycloakapi.KeycloakClient, string) error {
			removed++

			return nil
		},
		HandleReconciliation: func(context.Context, *keycloakApi.KeycloakClientScope, *keycloakapi.KeycloakClient, string) (reconcile.Result, error) {
			return reconcile.Result{}, nil
		},
	}

	ctx := ctrl.LoggerInto(context.Background(), logr.Discard())
	reconcileOnce := func() error {
		_, err := ReconcileRealmRef(ctx, cl, reconcile.Request{NamespacedName: key}, &keycloakApi.KeycloakClientScope{}, cfg)

		return err
	}

	// Denied: finalizers stay and the status carries the denial.
	err = reconcileOnce()
	require.ErrorIs(t, err, clusterref.ErrNamespaceNotAllowed)
	assert.Zero(t, removed, "no Keycloak call for a denied tenant")

	got := &keycloakApi.KeycloakClientScope{}
	require.NoError(t, cl.Get(ctx, key, got))
	assert.Equal(t, []string{common.FinalizerName}, got.Finalizers)
	assert.Contains(t, got.Status.Value, "namespace not allowed")
	assert.Contains(t, got.Status.Value, allowlistClusterRlm)

	// Namespace listed: the next reconcile removes the object and releases the finalizers.
	realm := &keycloakAlpha.ClusterKeycloakRealm{}
	require.NoError(t, cl.Get(ctx, client.ObjectKey{Name: allowlistClusterRlm}, realm))

	realm.Spec.AllowedNamespaces = ptr.To([]common.NamespaceName{allowlistTenantNS})
	require.NoError(t, cl.Update(ctx, realm))

	require.NoError(t, reconcileOnce())
	assert.Equal(t, 1, removed)

	getErr := cl.Get(ctx, key, &keycloakApi.KeycloakClientScope{})
	assert.True(t, k8sErrors.IsNotFound(getErr), "finalizer released after the namespace is listed: %v", getErr)
}
