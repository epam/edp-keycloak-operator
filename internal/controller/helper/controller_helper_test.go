package helper

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/go-logr/logr"
	"github.com/stretchr/testify/assert"
	testifymock "github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	k8sErrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	utilruntime "k8s.io/apimachinery/pkg/util/runtime"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"

	"github.com/epam/edp-keycloak-operator/api/common"
	keycloakApi "github.com/epam/edp-keycloak-operator/api/v1"
	keycloakApiAlpha "github.com/epam/edp-keycloak-operator/api/v1alpha1"
	"github.com/epam/edp-keycloak-operator/pkg/clusterref"
	"github.com/epam/edp-keycloak-operator/pkg/destination"
)

func TestHelper_GetOrCreateRealmOwnerRef(t *testing.T) {
	mc := K8SClientMock{}

	sch := runtime.NewScheme()
	utilruntime.Must(keycloakApi.AddToScheme(sch))

	helper, err := MakeHelper(&mc, sch, defaultNamespace, destination.AllowAll())
	require.NoError(t, err)

	kcGroup := keycloakApi.KeycloakRealmGroup{
		ObjectMeta: metav1.ObjectMeta{
			Namespace: testResourceName,
		},
		Spec: keycloakApi.KeycloakRealmGroupSpec{
			RealmRef: common.RealmRef{
				Kind: keycloakApi.KeycloakRealmKind,
				Name: "realm",
			},
		},
	}

	mc.On("Get", types.NamespacedName{
		Namespace: testResourceName,
		Name:      "realm",
	}, &keycloakApi.KeycloakRealm{}).Return(nil)
	mc.On("Update", testifymock.Anything, testifymock.Anything).Return(nil)

	err = helper.SetRealmOwnerRef(context.Background(), &kcGroup)
	require.NoError(t, err)

	kcGroup = keycloakApi.KeycloakRealmGroup{
		ObjectMeta: metav1.ObjectMeta{
			Namespace: testResourceName,
		},
		Spec: keycloakApi.KeycloakRealmGroupSpec{
			RealmRef: common.RealmRef{
				Kind: keycloakApi.KeycloakRealmKind,
				Name: "realm",
			},
		},
	}

	mc.On("Get", types.NamespacedName{
		Namespace: testResourceName,
		Name:      "foo13",
	}, &keycloakApi.KeycloakRealm{}).Return(nil)

	err = helper.SetRealmOwnerRef(context.Background(), &kcGroup)
	require.NoError(t, err)
}

func TestMakeHelper(t *testing.T) {
	h, err := MakeHelper(nil, nil, defaultNamespace, destination.AllowAll(), EnableOwnerRef(true))
	require.NoError(t, err)
	assert.True(t, h.enableOwnerRef)
}

type testTerminator struct {
	err error
	log logr.Logger
}

func (t *testTerminator) DeleteResource(ctx context.Context) error {
	return t.err
}
func (t *testTerminator) GetLogger() logr.Logger {
	return t.log
}

func TestHelper_TryToDelete(t *testing.T) {
	logger := logr.Discard()

	term := testTerminator{
		log: logger,
	}
	secret := corev1.Secret{ObjectMeta: metav1.ObjectMeta{Name: "test-secret1"}}
	fakeClient := fake.NewClientBuilder().WithRuntimeObjects(&secret).Build()
	h := Helper{client: fakeClient}

	_, err := h.TryToDelete(context.Background(), &secret, &term, "fin")
	require.NoError(t, err)

	term.err = errors.New("delete resource fatal")
	secret.DeletionTimestamp = &metav1.Time{Time: time.Now()}

	_, err = h.TryToDelete(context.Background(), &secret, &term, "fin")
	require.Error(t, err)

	if err.Error() != "error during keycloak resource deletion: delete resource fatal" {
		t.Fatalf("wrong error returned: %s", err.Error())
	}
}

func deletingGroup(realmKind, realmName string) *keycloakApi.KeycloakRealmGroup {
	return &keycloakApi.KeycloakRealmGroup{
		ObjectMeta: metav1.ObjectMeta{
			Namespace:         testResourceName,
			Name:              testGroupName,
			DeletionTimestamp: &metav1.Time{Time: time.Now()},
			Finalizers:        []string{"test-finalizer"},
		},
		Spec: keycloakApi.KeycloakRealmGroupSpec{
			RealmRef: common.RealmRef{Kind: realmKind, Name: realmName},
		},
	}
}

func TestHelper_SetRealmOwnerRef(t *testing.T) {
	scheme := runtime.NewScheme()
	require.NoError(t, keycloakApi.AddToScheme(scheme))
	require.NoError(t, keycloakApiAlpha.AddToScheme(scheme))

	type fields struct {
		client         func(t *testing.T) client.Client
		enableOwnerRef bool
	}

	type args struct {
		object ObjectWithRealmRef
	}

	tests := []struct {
		name    string
		fields  fields
		args    args
		wantErr require.ErrorAssertionFunc
		want    func(t *testing.T, k8sCl client.Client)
	}{
		{
			name: "set KeycloakRealm owner reference",
			fields: fields{
				client: func(t *testing.T) client.Client {
					realm := &keycloakApi.KeycloakRealm{
						ObjectMeta: metav1.ObjectMeta{
							Namespace: testResourceName,
							Name:      "realm",
						},
					}
					group := &keycloakApi.KeycloakRealmGroup{
						ObjectMeta: metav1.ObjectMeta{
							Namespace: testResourceName,
							Name:      testGroupName,
						},
						Spec: keycloakApi.KeycloakRealmGroupSpec{
							RealmRef: common.RealmRef{
								Kind: keycloakApi.KeycloakRealmKind,
								Name: "realm",
							},
						},
					}

					return fake.NewClientBuilder().WithScheme(scheme).WithObjects(realm, group).Build()
				},
				enableOwnerRef: true,
			},
			args: args{
				object: &keycloakApi.KeycloakRealmGroup{
					ObjectMeta: metav1.ObjectMeta{
						Namespace:       testResourceName,
						Name:            testGroupName,
						ResourceVersion: "999",
					},
					Spec: keycloakApi.KeycloakRealmGroupSpec{
						RealmRef: common.RealmRef{
							Kind: keycloakApi.KeycloakRealmKind,
							Name: "realm",
						},
					},
				},
			},
			wantErr: require.NoError,
			want: func(t *testing.T, k8sCl client.Client) {
				group := &keycloakApi.KeycloakRealmGroup{}
				err := k8sCl.Get(context.Background(), types.NamespacedName{
					Namespace: testResourceName,
					Name:      testGroupName,
				}, group)

				require.NoError(t, err)
				require.NotNil(t, metav1.GetControllerOf(group))
			},
		},
		{
			name: "set ClusterKeycloakRealm owner reference",
			fields: fields{
				client: func(t *testing.T) client.Client {
					realm := &keycloakApiAlpha.ClusterKeycloakRealm{
						ObjectMeta: metav1.ObjectMeta{
							Name: "realm",
						},
						Spec: keycloakApiAlpha.ClusterKeycloakRealmSpec{
							AllowedNamespaces: ptr.To([]common.NamespaceName{testResourceName}),
						},
					}
					group := &keycloakApi.KeycloakRealmGroup{
						ObjectMeta: metav1.ObjectMeta{
							Namespace: testResourceName,
							Name:      testGroupName,
						},
						Spec: keycloakApi.KeycloakRealmGroupSpec{
							RealmRef: common.RealmRef{
								Kind: keycloakApiAlpha.ClusterKeycloakRealmKind,
								Name: "realm",
							},
						},
					}

					return fake.NewClientBuilder().WithScheme(scheme).WithObjects(realm, group).Build()
				},
				enableOwnerRef: true,
			},
			args: args{
				object: &keycloakApi.KeycloakRealmGroup{
					ObjectMeta: metav1.ObjectMeta{
						Namespace:       testResourceName,
						Name:            testGroupName,
						ResourceVersion: "999",
					},
					Spec: keycloakApi.KeycloakRealmGroupSpec{
						RealmRef: common.RealmRef{
							Kind: keycloakApiAlpha.ClusterKeycloakRealmKind,
							Name: "realm",
						},
					},
				},
			},
			wantErr: require.NoError,
			want: func(t *testing.T, k8sCl client.Client) {
				group := &keycloakApi.KeycloakRealmGroup{}
				err := k8sCl.Get(context.Background(), types.NamespacedName{
					Namespace: testResourceName,
					Name:      testGroupName,
				}, group)

				require.NoError(t, err)
				require.NotNil(t, metav1.GetControllerOf(group))
			},
		},
		{
			name: "ClusterKeycloakRealm does not list the namespace: denied, no owner reference",
			fields: fields{
				client: func(t *testing.T) client.Client {
					realm := &keycloakApiAlpha.ClusterKeycloakRealm{
						ObjectMeta: metav1.ObjectMeta{Name: "realm"},
					}
					group := &keycloakApi.KeycloakRealmGroup{
						ObjectMeta: metav1.ObjectMeta{
							Namespace: testResourceName,
							Name:      testGroupName,
						},
						Spec: keycloakApi.KeycloakRealmGroupSpec{
							RealmRef: common.RealmRef{
								Kind: keycloakApiAlpha.ClusterKeycloakRealmKind,
								Name: "realm",
							},
						},
					}

					return fake.NewClientBuilder().WithScheme(scheme).WithObjects(realm, group).Build()
				},
				enableOwnerRef: true,
			},
			args: args{
				object: &keycloakApi.KeycloakRealmGroup{
					ObjectMeta: metav1.ObjectMeta{
						Namespace:       testResourceName,
						Name:            testGroupName,
						ResourceVersion: "999",
					},
					Spec: keycloakApi.KeycloakRealmGroupSpec{
						RealmRef: common.RealmRef{
							Kind: keycloakApiAlpha.ClusterKeycloakRealmKind,
							Name: "realm",
						},
					},
				},
			},
			wantErr: func(t require.TestingT, err error, _ ...any) {
				require.ErrorIs(t, err, clusterref.ErrNamespaceNotAllowed)
			},
			want: func(t *testing.T, k8sCl client.Client) {
				group := &keycloakApi.KeycloakRealmGroup{}
				require.NoError(t, k8sCl.Get(context.Background(), types.NamespacedName{
					Namespace: testResourceName,
					Name:      testGroupName,
				}, group))
				require.Nil(t, metav1.GetControllerOf(group))
			},
		},
		{
			name: "owner reference not set when enableOwnerRef is false",
			fields: fields{
				client: func(t *testing.T) client.Client {
					group := &keycloakApi.KeycloakRealmGroup{
						ObjectMeta: metav1.ObjectMeta{
							Namespace: testResourceName,
							Name:      testGroupName,
						},
						Spec: keycloakApi.KeycloakRealmGroupSpec{
							RealmRef: common.RealmRef{
								Kind: keycloakApi.KeycloakRealmKind,
								Name: "realm",
							},
						},
					}

					return fake.NewClientBuilder().WithScheme(scheme).WithObjects(group).Build()
				},
				enableOwnerRef: false,
			},
			args: args{
				object: &keycloakApi.KeycloakRealmGroup{
					ObjectMeta: metav1.ObjectMeta{
						Namespace: testResourceName,
						Name:      testGroupName,
					},
					Spec: keycloakApi.KeycloakRealmGroupSpec{
						RealmRef: common.RealmRef{
							Kind: keycloakApi.KeycloakRealmKind,
							Name: "realm",
						},
					},
				},
			},
			wantErr: require.NoError,
			want: func(t *testing.T, k8sCl client.Client) {
				group := &keycloakApi.KeycloakRealmGroup{}
				err := k8sCl.Get(context.Background(), types.NamespacedName{
					Namespace: testResourceName,
					Name:      testGroupName,
				}, group)
				require.NoError(t, err)
				require.Nil(t, metav1.GetControllerOf(group))
			},
		},
		{
			name: "deleting object, KeycloakRealm not found: no error",
			fields: fields{
				client: func(t *testing.T) client.Client {
					return fake.NewClientBuilder().WithScheme(scheme).Build()
				},
				enableOwnerRef: true,
			},
			args: args{
				object: deletingGroup(keycloakApi.KeycloakRealmKind, "nonexistent"),
			},
			wantErr: require.NoError,
			want:    func(t *testing.T, k8sCl client.Client) {},
		},
		{
			name: "deleting object, ClusterKeycloakRealm not found: no error",
			fields: fields{
				client: func(t *testing.T) client.Client {
					return fake.NewClientBuilder().WithScheme(scheme).Build()
				},
				enableOwnerRef: true,
			},
			args: args{
				object: deletingGroup(keycloakApiAlpha.ClusterKeycloakRealmKind, "nonexistent"),
			},
			wantErr: require.NoError,
			want:    func(t *testing.T, k8sCl client.Client) {},
		},
		{
			name: "deleting object, realm present: no owner reference written",
			fields: fields{
				client: func(t *testing.T) client.Client {
					realm := &keycloakApi.KeycloakRealm{
						ObjectMeta: metav1.ObjectMeta{
							Namespace: testResourceName,
							Name:      "realm",
						},
					}

					return fake.NewClientBuilder().
						WithScheme(scheme).
						WithObjects(realm, deletingGroup(keycloakApi.KeycloakRealmKind, "realm")).
						Build()
				},
				enableOwnerRef: true,
			},
			args: args{
				object: deletingGroup(keycloakApi.KeycloakRealmKind, "realm"),
			},
			wantErr: require.NoError,
			want: func(t *testing.T, k8sCl client.Client) {
				group := &keycloakApi.KeycloakRealmGroup{}
				require.NoError(t, k8sCl.Get(context.Background(), types.NamespacedName{
					Namespace: testResourceName,
					Name:      testGroupName,
				}, group))
				require.Nil(t, metav1.GetControllerOf(group))
			},
		},
		{
			name: "error when KeycloakRealm not found",
			fields: fields{
				client: func(t *testing.T) client.Client {
					return fake.NewClientBuilder().WithScheme(scheme).Build()
				},
				enableOwnerRef: true,
			},
			args: args{
				object: &keycloakApi.KeycloakRealmGroup{
					ObjectMeta: metav1.ObjectMeta{
						Namespace: testResourceName,
						Name:      testGroupName,
					},
					Spec: keycloakApi.KeycloakRealmGroupSpec{
						RealmRef: common.RealmRef{
							Kind: keycloakApi.KeycloakRealmKind,
							Name: "nonexistent",
						},
					},
				},
			},
			wantErr: require.Error,
			want:    func(t *testing.T, k8sCl client.Client) {},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			k8sCl := tt.fields.client(t)
			h := &Helper{
				client:         k8sCl,
				scheme:         scheme,
				enableOwnerRef: tt.fields.enableOwnerRef,
				clusterMode:    true,
			}
			err := h.SetRealmOwnerRef(context.Background(), tt.args.object)

			tt.wantErr(t, err)

			if tt.want != nil {
				tt.want(t, k8sCl)
			}
		})
	}
}

func TestRemoveFinalizersOnRealmNotFound(t *testing.T) {
	scheme := runtime.NewScheme()
	require.NoError(t, keycloakApi.AddToScheme(scheme))

	tests := []struct {
		name       string
		client     func(t *testing.T) client.Client
		obj        func() *keycloakApi.KeycloakRealmGroup
		finalizers []string
		wantStop   bool
		wantErr    require.ErrorAssertionFunc
		want       func(t *testing.T, k8sCl client.Client)
	}{
		{
			name: "removes multiple finalizers and returns stop=true",
			client: func(t *testing.T) client.Client {
				obj := &keycloakApi.KeycloakRealmGroup{
					ObjectMeta: metav1.ObjectMeta{
						Name:       testGroupName,
						Namespace:  testResourceName,
						Finalizers: []string{"finalizer-a", "finalizer-b"},
					},
				}

				return fake.NewClientBuilder().WithScheme(scheme).WithObjects(obj).Build()
			},
			obj: func() *keycloakApi.KeycloakRealmGroup {
				return &keycloakApi.KeycloakRealmGroup{
					ObjectMeta: metav1.ObjectMeta{
						Name:            testGroupName,
						Namespace:       testResourceName,
						ResourceVersion: "999",
						Finalizers:      []string{"finalizer-a", "finalizer-b"},
					},
				}
			},
			finalizers: []string{"finalizer-a", "finalizer-b"},
			wantStop:   true,
			wantErr:    require.NoError,
			want: func(t *testing.T, k8sCl client.Client) {
				obj := &keycloakApi.KeycloakRealmGroup{}
				require.NoError(t, k8sCl.Get(context.Background(), types.NamespacedName{
					Name:      testGroupName,
					Namespace: testResourceName,
				}, obj))
				assert.Empty(t, obj.Finalizers)
			},
		},
		{
			name: "removes single finalizer and returns stop=true",
			client: func(t *testing.T) client.Client {
				obj := &keycloakApi.KeycloakRealmGroup{
					ObjectMeta: metav1.ObjectMeta{
						Name:       testGroupName,
						Namespace:  testResourceName,
						Finalizers: []string{"finalizer-a"},
					},
				}

				return fake.NewClientBuilder().WithScheme(scheme).WithObjects(obj).Build()
			},
			obj: func() *keycloakApi.KeycloakRealmGroup {
				return &keycloakApi.KeycloakRealmGroup{
					ObjectMeta: metav1.ObjectMeta{
						Name:            testGroupName,
						Namespace:       testResourceName,
						ResourceVersion: "999",
						Finalizers:      []string{"finalizer-a"},
					},
				}
			},
			finalizers: []string{"finalizer-a"},
			wantStop:   true,
			wantErr:    require.NoError,
			want: func(t *testing.T, k8sCl client.Client) {
				obj := &keycloakApi.KeycloakRealmGroup{}
				require.NoError(t, k8sCl.Get(context.Background(), types.NamespacedName{
					Name:      testGroupName,
					Namespace: testResourceName,
				}, obj))
				assert.Empty(t, obj.Finalizers)
			},
		},
		{
			name: "no finalizers present — skips update and returns stop=true",
			client: func(t *testing.T) client.Client {
				obj := &keycloakApi.KeycloakRealmGroup{
					ObjectMeta: metav1.ObjectMeta{
						Name:      testGroupName,
						Namespace: testResourceName,
					},
				}

				return fake.NewClientBuilder().WithScheme(scheme).WithObjects(obj).Build()
			},
			obj: func() *keycloakApi.KeycloakRealmGroup {
				return &keycloakApi.KeycloakRealmGroup{
					ObjectMeta: metav1.ObjectMeta{
						Name:      testGroupName,
						Namespace: testResourceName,
					},
				}
			},
			finalizers: []string{"finalizer-a"},
			wantStop:   true,
			wantErr:    require.NoError,
			want:       func(t *testing.T, k8sCl client.Client) {},
		},
		{
			name: "patch fails — returns error",
			client: func(t *testing.T) client.Client {
				mc := &K8SClientMock{}
				mc.On("Patch", testifymock.Anything, testifymock.Anything, testifymock.Anything).Return(errors.New("patch failed"))

				return mc
			},
			obj: func() *keycloakApi.KeycloakRealmGroup {
				return &keycloakApi.KeycloakRealmGroup{
					ObjectMeta: metav1.ObjectMeta{
						Name:       testGroupName,
						Namespace:  testResourceName,
						Finalizers: []string{"finalizer-a"},
					},
				}
			},
			finalizers: []string{"finalizer-a"},
			wantStop:   false,
			wantErr:    require.Error,
			want:       func(t *testing.T, k8sCl client.Client) {},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			k8sCl := tt.client(t)
			obj := tt.obj()

			stop, err := RemoveFinalizersOnRealmNotFound(context.Background(), k8sCl, obj, tt.finalizers...)

			tt.wantErr(t, err)
			assert.Equal(t, tt.wantStop, stop)
			tt.want(t, k8sCl)
		})
	}
}

func TestMergePatchPreservesZeroValuedSpecFields(t *testing.T) {
	t.Run("KeycloakRealmRole", func(t *testing.T) {
		role := &keycloakApi.KeycloakRealmRole{
			ObjectMeta: metav1.ObjectMeta{
				Name:            "test-role",
				Namespace:       testResourceName,
				ResourceVersion: "1",
			},
			Spec: keycloakApi.KeycloakRealmRoleSpec{
				Name:        "test-role",
				Description: "",
				Attributes:  map[string][]string{},
				Composite:   false,
			},
		}

		original := role.DeepCopy()
		require.True(t, controllerutil.AddFinalizer(role, common.FinalizerName))

		data, err := client.MergeFromWithOptions(original, client.MergeFromWithOptimisticLock{}).Data(role)
		require.NoError(t, err)

		var patch map[string]any

		require.NoError(t, json.Unmarshal(data, &patch))
		_, hasSpec := patch["spec"]
		assert.False(t, hasSpec, "merge patch must not rewrite spec when only finalizers change")

		metadata, ok := patch["metadata"].(map[string]any)
		require.True(t, ok)
		assert.Equal(t, "1", metadata["resourceVersion"])
	})

	t.Run("KeycloakAuthFlow", func(t *testing.T) {
		flow := &keycloakApi.KeycloakAuthFlow{
			ObjectMeta: metav1.ObjectMeta{
				Name:            "test-flow",
				Namespace:       testResourceName,
				ResourceVersion: "1",
			},
			Spec: keycloakApi.KeycloakAuthFlowSpec{
				Alias:       "test-flow",
				Description: "",
				AuthenticationExecutions: []keycloakApi.AuthenticationExecution{
					{
						Authenticator:     "auth-cookie",
						AuthenticatorFlow: false,
						Priority:          0,
					},
				},
			},
		}

		original := flow.DeepCopy()
		require.True(t, controllerutil.AddFinalizer(flow, common.FinalizerName))

		data, err := client.MergeFromWithOptions(original, client.MergeFromWithOptimisticLock{}).Data(flow)
		require.NoError(t, err)

		var patch map[string]any

		require.NoError(t, json.Unmarshal(data, &patch))
		_, hasSpec := patch["spec"]
		assert.False(t, hasSpec, "merge patch must not rewrite spec when only finalizers change")

		metadata, ok := patch["metadata"].(map[string]any)
		require.True(t, ok)
		assert.Equal(t, "1", metadata["resourceVersion"])
	})
}

func TestTryToDelete_preservesZeroValuedSpecFields(t *testing.T) {
	scheme := runtime.NewScheme()
	require.NoError(t, keycloakApi.AddToScheme(scheme))

	role := &keycloakApi.KeycloakRealmRole{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "test-role",
			Namespace: testResourceName,
		},
		Spec: keycloakApi.KeycloakRealmRoleSpec{
			Name:        "test-role",
			Description: "",
			Attributes:  map[string][]string{},
			Composite:   false,
		},
	}

	fakeClient := fake.NewClientBuilder().WithScheme(scheme).WithObjects(role).Build()
	h := Helper{client: fakeClient}

	stored := &keycloakApi.KeycloakRealmRole{}
	require.NoError(t, fakeClient.Get(context.Background(), types.NamespacedName{
		Name:      "test-role",
		Namespace: testResourceName,
	}, stored))

	deleted, err := h.TryToDelete(context.Background(), stored, &testTerminator{log: logr.Discard()}, common.FinalizerName)
	require.NoError(t, err)
	assert.False(t, deleted)

	got := &keycloakApi.KeycloakRealmRole{}
	require.NoError(t, fakeClient.Get(context.Background(), types.NamespacedName{
		Name:      "test-role",
		Namespace: testResourceName,
	}, got))
	assert.Contains(t, got.Finalizers, common.FinalizerName)
	assert.Empty(t, got.Spec.Description)
	assert.Empty(t, got.Spec.Attributes)
	assert.False(t, got.Spec.Composite)
}

func TestHelper_SetKeycloakOwnerRef(t *testing.T) {
	scheme := runtime.NewScheme()
	require.NoError(t, keycloakApi.AddToScheme(scheme))
	require.NoError(t, keycloakApiAlpha.AddToScheme(scheme))

	type fields struct {
		client         func(t *testing.T) client.Client
		enableOwnerRef bool
	}

	type args struct {
		object ObjectWithKeycloakRef
	}

	tests := []struct {
		name    string
		fields  fields
		args    args
		wantErr require.ErrorAssertionFunc
		want    func(t *testing.T, k8sCl client.Client)
	}{
		{
			name: "set Keycloak owner reference",
			fields: fields{
				client: func(t *testing.T) client.Client {
					keycloak := &keycloakApi.Keycloak{
						ObjectMeta: metav1.ObjectMeta{
							Namespace: testResourceName,
							Name:      "keycloak",
						},
					}
					realm := &keycloakApi.KeycloakRealm{
						ObjectMeta: metav1.ObjectMeta{
							Namespace: testResourceName,
							Name:      testRealmName,
						},
						Spec: keycloakApi.KeycloakRealmSpec{
							KeycloakRef: common.KeycloakRef{
								Kind: keycloakApi.KeycloakKind,
								Name: "keycloak",
							},
						},
					}

					return fake.NewClientBuilder().WithScheme(scheme).WithObjects(keycloak, realm).Build()
				},
				enableOwnerRef: true,
			},
			args: args{
				object: &keycloakApi.KeycloakRealm{
					ObjectMeta: metav1.ObjectMeta{
						Namespace:       testResourceName,
						Name:            testRealmName,
						ResourceVersion: "999",
					},
					Spec: keycloakApi.KeycloakRealmSpec{
						KeycloakRef: common.KeycloakRef{
							Kind: keycloakApi.KeycloakKind,
							Name: "keycloak",
						},
					},
				},
			},
			wantErr: require.NoError,
			want: func(t *testing.T, k8sCl client.Client) {
				realm := &keycloakApi.KeycloakRealm{}
				err := k8sCl.Get(context.Background(), types.NamespacedName{
					Namespace: testResourceName,
					Name:      testRealmName,
				}, realm)

				require.NoError(t, err)
				require.NotNil(t, metav1.GetControllerOf(realm))
			},
		},
		{
			name: "set ClusterKeycloak owner reference",
			fields: fields{
				client: func(t *testing.T) client.Client {
					clusterKeycloak := &keycloakApiAlpha.ClusterKeycloak{
						ObjectMeta: metav1.ObjectMeta{
							Name: "cluster-keycloak",
						},
						Spec: keycloakApiAlpha.ClusterKeycloakSpec{
							AllowedNamespaces: ptr.To([]common.NamespaceName{testResourceName}),
						},
					}
					realm := &keycloakApi.KeycloakRealm{
						ObjectMeta: metav1.ObjectMeta{
							Namespace: testResourceName,
							Name:      testRealmName,
						},
						Spec: keycloakApi.KeycloakRealmSpec{
							KeycloakRef: common.KeycloakRef{
								Kind: keycloakApiAlpha.ClusterKeycloakKind,
								Name: "cluster-keycloak",
							},
						},
					}

					return fake.NewClientBuilder().WithScheme(scheme).WithObjects(clusterKeycloak, realm).Build()
				},
				enableOwnerRef: true,
			},
			args: args{
				object: &keycloakApi.KeycloakRealm{
					ObjectMeta: metav1.ObjectMeta{
						Namespace:       testResourceName,
						Name:            testRealmName,
						ResourceVersion: "999",
					},
					Spec: keycloakApi.KeycloakRealmSpec{
						KeycloakRef: common.KeycloakRef{
							Kind: keycloakApiAlpha.ClusterKeycloakKind,
							Name: "cluster-keycloak",
						},
					},
				},
			},
			wantErr: require.NoError,
			want: func(t *testing.T, k8sCl client.Client) {
				realm := &keycloakApi.KeycloakRealm{}
				err := k8sCl.Get(context.Background(), types.NamespacedName{
					Namespace: testResourceName,
					Name:      testRealmName,
				}, realm)

				require.NoError(t, err)
				require.NotNil(t, metav1.GetControllerOf(realm))
			},
		},
		{
			name: "ClusterKeycloak does not list the namespace: denied, no owner reference",
			fields: fields{
				client: func(t *testing.T) client.Client {
					clusterKeycloak := &keycloakApiAlpha.ClusterKeycloak{
						ObjectMeta: metav1.ObjectMeta{Name: "cluster-keycloak"},
					}
					realm := &keycloakApi.KeycloakRealm{
						ObjectMeta: metav1.ObjectMeta{
							Namespace: testResourceName,
							Name:      testRealmName,
						},
						Spec: keycloakApi.KeycloakRealmSpec{
							KeycloakRef: common.KeycloakRef{
								Kind: keycloakApiAlpha.ClusterKeycloakKind,
								Name: "cluster-keycloak",
							},
						},
					}

					return fake.NewClientBuilder().WithScheme(scheme).WithObjects(clusterKeycloak, realm).Build()
				},
				enableOwnerRef: true,
			},
			args: args{
				object: &keycloakApi.KeycloakRealm{
					ObjectMeta: metav1.ObjectMeta{
						Namespace:       testResourceName,
						Name:            testRealmName,
						ResourceVersion: "999",
					},
					Spec: keycloakApi.KeycloakRealmSpec{
						KeycloakRef: common.KeycloakRef{
							Kind: keycloakApiAlpha.ClusterKeycloakKind,
							Name: "cluster-keycloak",
						},
					},
				},
			},
			wantErr: func(t require.TestingT, err error, _ ...any) {
				require.ErrorIs(t, err, clusterref.ErrNamespaceNotAllowed)
			},
			want: func(t *testing.T, k8sCl client.Client) {
				realm := &keycloakApi.KeycloakRealm{}
				require.NoError(t, k8sCl.Get(context.Background(), types.NamespacedName{
					Namespace: testResourceName,
					Name:      testRealmName,
				}, realm))
				require.Nil(t, metav1.GetControllerOf(realm))
			},
		},
		{
			name: "ClusterKeycloakRealm is not checked against the ClusterKeycloak list",
			fields: fields{
				client: func(t *testing.T) client.Client {
					clusterKeycloak := &keycloakApiAlpha.ClusterKeycloak{
						ObjectMeta: metav1.ObjectMeta{Name: "cluster-keycloak"},
						Spec: keycloakApiAlpha.ClusterKeycloakSpec{
							AllowedNamespaces: ptr.To([]common.NamespaceName{}),
						},
					}
					clusterRealm := &keycloakApiAlpha.ClusterKeycloakRealm{
						ObjectMeta: metav1.ObjectMeta{Name: "cluster-realm"},
						Spec:       keycloakApiAlpha.ClusterKeycloakRealmSpec{ClusterKeycloakRef: "cluster-keycloak"},
					}

					return fake.NewClientBuilder().WithScheme(scheme).WithObjects(clusterKeycloak, clusterRealm).Build()
				},
				enableOwnerRef: true,
			},
			args: args{
				object: &keycloakApiAlpha.ClusterKeycloakRealm{
					ObjectMeta: metav1.ObjectMeta{Name: "cluster-realm", ResourceVersion: "999"},
					Spec:       keycloakApiAlpha.ClusterKeycloakRealmSpec{ClusterKeycloakRef: "cluster-keycloak"},
				},
			},
			wantErr: require.NoError,
			want: func(t *testing.T, k8sCl client.Client) {
				realm := &keycloakApiAlpha.ClusterKeycloakRealm{}
				require.NoError(t, k8sCl.Get(context.Background(), types.NamespacedName{Name: "cluster-realm"}, realm))
				require.NotNil(t, metav1.GetControllerOf(realm))
			},
		},
		{
			name: "owner reference not set when enableOwnerRef is false",
			fields: fields{
				client: func(t *testing.T) client.Client {
					return fake.NewClientBuilder().Build()
				},
				enableOwnerRef: false,
			},
			args: args{
				object: &keycloakApi.KeycloakRealm{
					ObjectMeta: metav1.ObjectMeta{
						Namespace: testResourceName,
						Name:      testRealmName,
					},
					Spec: keycloakApi.KeycloakRealmSpec{
						KeycloakRef: common.KeycloakRef{
							Kind: keycloakApi.KeycloakKind,
							Name: testResourceName,
						},
					},
				},
			},
			wantErr: require.NoError,
			want:    func(t *testing.T, k8sCl client.Client) {},
		},
		{
			name: "error when Keycloak not found",
			fields: fields{
				client: func(t *testing.T) client.Client {
					return fake.NewClientBuilder().WithScheme(scheme).Build()
				},
				enableOwnerRef: true,
			},
			args: args{
				object: &keycloakApi.KeycloakRealm{
					ObjectMeta: metav1.ObjectMeta{
						Namespace: testResourceName,
						Name:      testRealmName,
					},
					Spec: keycloakApi.KeycloakRealmSpec{
						KeycloakRef: common.KeycloakRef{
							Kind: keycloakApi.KeycloakKind,
							Name: "nonexistent",
						},
					},
				},
			},
			wantErr: require.Error,
			want:    func(t *testing.T, k8sCl client.Client) {},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			k8sCl := tt.fields.client(t)
			h := &Helper{
				client:         k8sCl,
				scheme:         scheme,
				enableOwnerRef: tt.fields.enableOwnerRef,
				clusterMode:    true,
			}
			err := h.SetKeycloakOwnerRef(context.Background(), tt.args.object)

			tt.wantErr(t, err)

			if tt.want != nil {
				tt.want(t, k8sCl)
			}
		})
	}
}

func TestMakeHelper_RejectsNilGuard(t *testing.T) {
	t.Parallel()

	_, err := MakeHelper(nil, nil, "ns", nil)

	require.ErrorIs(t, err, destination.ErrGuardRequired,
		"a nil guard must fail at wiring time, not fail open at runtime")
}

func TestHelper_TryToDelete_PatchError(t *testing.T) {
	t.Parallel()

	gr := corev1.Resource("secrets")

	tests := []struct {
		name     string
		deleting bool
		patchErr error
		wantMsg  string
		wantType func(error) bool
	}{
		{
			name:     "finalizer add refused",
			patchErr: k8sErrors.NewForbidden(gr, "s", errors.New("patch denied")),
			wantMsg:  "failed to add finalizer: unable to patch object: ",
			wantType: k8sErrors.IsForbidden,
		},
		{
			name:     "finalizer add conflict",
			patchErr: k8sErrors.NewConflict(gr, "s", errors.New("stale")),
			wantMsg:  "failed to add finalizer: unable to patch object: ",
			wantType: k8sErrors.IsConflict,
		},
		{
			name:     "finalizer removal refused",
			deleting: true,
			patchErr: k8sErrors.NewForbidden(gr, "s", errors.New("patch denied")),
			wantMsg:  "failed to remove finalizer: unable to patch object: ",
			wantType: k8sErrors.IsForbidden,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			secret := &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Name: "s", Namespace: "default"}}

			if tt.deleting {
				secret.Finalizers = []string{"fin"}
				secret.DeletionTimestamp = &metav1.Time{Time: time.Now()}
			}

			h := Helper{client: fake.NewClientBuilder().
				WithInterceptorFuncs(interceptor.Funcs{
					Patch: func(context.Context, client.WithWatch, client.Object, client.Patch, ...client.PatchOption) error {
						return tt.patchErr
					},
				}).
				Build()}

			isDeleted, err := h.TryToDelete(context.Background(), secret, &testTerminator{log: logr.Discard()}, "fin")

			require.EqualError(t, err, tt.wantMsg+tt.patchErr.Error())
			assert.True(t, tt.wantType(err))
			assert.False(t, isDeleted)
		})
	}
}
