package clusterref

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	k8sErrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	"github.com/epam/edp-keycloak-operator/api/common"
	keycloakAlpha "github.com/epam/edp-keycloak-operator/api/v1alpha1"
)

const (
	operatorNamespace = "operator-ns"
	clusterObjectName = "shared"
)

var errUnexpectedGet = errors.New("unexpected Get")

func newScheme(t *testing.T) *runtime.Scheme {
	t.Helper()

	scheme := runtime.NewScheme()
	require.NoError(t, keycloakAlpha.AddToScheme(scheme))

	return scheme
}

func TestResolver(t *testing.T) {
	t.Parallel()

	scheme := newScheme(t)

	tests := []struct {
		name              string
		list              *[]common.NamespaceName
		operatorNamespace string
		namespace         string
		wantErr           bool
		wantText          string
		wantNotText       string
	}{
		{
			name:              "list unset, operator namespace: allowed",
			operatorNamespace: operatorNamespace,
			namespace:         operatorNamespace,
		},
		{
			name:              "list set, listed namespace: allowed",
			list:              ptr.To([]common.NamespaceName{"team"}),
			operatorNamespace: operatorNamespace,
			namespace:         "team",
		},
		{
			name:              `list ["*"], other namespace: allowed`,
			list:              ptr.To([]common.NamespaceName{common.AllNamespaces}),
			operatorNamespace: operatorNamespace,
			namespace:         "team",
		},
		{
			name:              "list unset, other namespace: denied with the operator-namespace default",
			operatorNamespace: operatorNamespace,
			namespace:         "team",
			wantErr:           true,
			wantText:          "has spec.allowedNamespaces unset, which allows only the operator namespace",
		},
		{
			name:              "list set, unlisted namespace: denied with the list text",
			list:              ptr.To([]common.NamespaceName{"team"}),
			operatorNamespace: operatorNamespace,
			namespace:         operatorNamespace,
			wantErr:           true,
			wantText:          "does not list namespace",
		},
		{
			name:              "list empty, operator namespace: denied with the list text",
			list:              ptr.To([]common.NamespaceName{}),
			operatorNamespace: operatorNamespace,
			namespace:         operatorNamespace,
			wantErr:           true,
			wantText:          "does not list namespace",
			wantNotText:       "unset",
		},
		{
			name:              "list unset, empty operator namespace, empty referrer namespace: denied",
			operatorNamespace: "",
			namespace:         "",
			wantErr:           true,
			wantText:          "has spec.allowedNamespaces unset",
		},
	}

	kinds := []struct {
		kind    string
		object  func(list *[]common.NamespaceName) client.Object
		resolve func(t *testing.T, r *Resolver, name, namespace string) error
	}{
		{
			kind: keycloakAlpha.ClusterKeycloakKind,
			object: func(list *[]common.NamespaceName) client.Object {
				return &keycloakAlpha.ClusterKeycloak{
					ObjectMeta: metav1.ObjectMeta{Name: clusterObjectName},
					Spec:       keycloakAlpha.ClusterKeycloakSpec{AllowedNamespaces: list},
				}
			},
			resolve: func(t *testing.T, r *Resolver, name, namespace string) error {
				t.Helper()

				got, err := r.ClusterKeycloak(context.Background(), name, namespace)
				if err == nil {
					assert.Equal(t, name, got.Name)
				}

				return err
			},
		},
		{
			kind: keycloakAlpha.ClusterKeycloakRealmKind,
			object: func(list *[]common.NamespaceName) client.Object {
				return &keycloakAlpha.ClusterKeycloakRealm{
					ObjectMeta: metav1.ObjectMeta{Name: clusterObjectName},
					Spec:       keycloakAlpha.ClusterKeycloakRealmSpec{AllowedNamespaces: list},
				}
			},
			resolve: func(t *testing.T, r *Resolver, name, namespace string) error {
				t.Helper()

				got, err := r.ClusterKeycloakRealm(context.Background(), name, namespace)
				if err == nil {
					assert.Equal(t, name, got.Name)
				}

				return err
			},
		},
	}

	for _, k := range kinds {
		for _, tt := range tests {
			t.Run(k.kind+"/"+tt.name, func(t *testing.T) {
				t.Parallel()

				c := fake.NewClientBuilder().WithScheme(scheme).WithObjects(k.object(tt.list)).Build()
				r := New(c, tt.operatorNamespace, EnableClusterMode(true))

				err := k.resolve(t, r, clusterObjectName, tt.namespace)
				if !tt.wantErr {
					require.NoError(t, err)

					return
				}

				require.ErrorIs(t, err, ErrNamespaceNotAllowed)
				assert.Contains(t, err.Error(), k.kind)
				assert.Contains(t, err.Error(), `"`+clusterObjectName+`"`)
				assert.Contains(t, err.Error(), `namespace "`+tt.namespace+`"`)
				assert.Contains(t, err.Error(), tt.wantText)

				if tt.wantNotText != "" {
					assert.NotContains(t, err.Error(), tt.wantNotText)
				}
			})
		}

		t.Run(k.kind+"/not found keeps IsNotFound", func(t *testing.T) {
			t.Parallel()

			r := New(fake.NewClientBuilder().WithScheme(scheme).Build(), operatorNamespace, EnableClusterMode(true))

			err := k.resolve(t, r, "missing", operatorNamespace)
			require.Error(t, err)
			assert.True(t, k8sErrors.IsNotFound(err), "got %v", err)
			assert.NotErrorIs(t, err, ErrNamespaceNotAllowed)
			assert.Contains(t, err.Error(), k.kind)
			assert.Contains(t, err.Error(), `"missing"`)
		})

		for _, opts := range [][]Option{nil, {EnableClusterMode(false)}} {
			t.Run(k.kind+"/cluster mode off denies without a read", func(t *testing.T) {
				t.Parallel()

				// A list of every namespace must not matter: the mode check precedes the read.
				c := fake.NewClientBuilder().
					WithScheme(scheme).
					WithObjects(k.object(ptr.To([]common.NamespaceName{common.AllNamespaces}))).
					WithInterceptorFuncs(interceptor.Funcs{
						Get: func(context.Context, client.WithWatch, client.ObjectKey, client.Object, ...client.GetOption) error {
							return errUnexpectedGet
						},
					}).
					Build()
				r := New(c, operatorNamespace, opts...)

				err := k.resolve(t, r, clusterObjectName, "team")
				require.ErrorIs(t, err, ErrClusterModeDisabled)
				assert.NotErrorIs(t, err, ErrNamespaceNotAllowed)
				assert.NotErrorIs(t, err, errUnexpectedGet)
				assert.False(t, k8sErrors.IsNotFound(err), "got %v", err)
				assert.Contains(t, err.Error(), k.kind)
				assert.Contains(t, err.Error(), `"`+clusterObjectName+`"`)
			})
		}
	}
}
