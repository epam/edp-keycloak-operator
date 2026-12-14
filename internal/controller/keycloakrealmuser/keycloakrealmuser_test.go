package keycloakrealmuser

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/go-logr/logr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	k8sErrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	"github.com/epam/edp-keycloak-operator/api/common"
	keycloakApi "github.com/epam/edp-keycloak-operator/api/v1"
	"github.com/epam/edp-keycloak-operator/internal/controller/helper"
	helpermock "github.com/epam/edp-keycloak-operator/internal/controller/helper/mocks"
	"github.com/epam/edp-keycloak-operator/internal/controller/keycloakrealmuser/chain"
	"github.com/epam/edp-keycloak-operator/pkg/client/keycloakapi"
	v2mocks "github.com/epam/edp-keycloak-operator/pkg/client/keycloakapi/mocks"
	"github.com/epam/edp-keycloak-operator/pkg/destination"
)

func TestReconcileKeycloakRealmUser_migrateAttributes(t *testing.T) {
	tests := []struct {
		name              string
		keycloakRealmUser *keycloakApi.KeycloakRealmUser
		expectedAttrs     map[string][]string
		shouldMigrate     bool
	}{
		{
			name: "should migrate Attributes to AttributesV2",
			keycloakRealmUser: &keycloakApi.KeycloakRealmUser{
				Spec: keycloakApi.KeycloakRealmUserSpec{
					Attributes: map[string]string{
						"foo": "bar",
					},
				},
			},
			expectedAttrs: map[string][]string{
				"foo": {"bar"},
			},
			shouldMigrate: true,
		},
		{
			name: "should not migrate when AttributesV2 is already populated",
			keycloakRealmUser: &keycloakApi.KeycloakRealmUser{
				Spec: keycloakApi.KeycloakRealmUserSpec{
					Attributes: map[string]string{
						"attr1": "test-value-1",
					},
					AttributesV2: map[string][]string{
						"attr2": {"test-value-2"},
					},
				},
			},
			expectedAttrs: map[string][]string{
				"attr2": {"test-value-2"},
			},
			shouldMigrate: false,
		},
		{
			name: "should not migrate when Attributes is empty",
			keycloakRealmUser: &keycloakApi.KeycloakRealmUser{
				Spec: keycloakApi.KeycloakRealmUserSpec{
					Attributes: map[string]string{},
				},
			},
			expectedAttrs: nil,
			shouldMigrate: false,
		},
		{
			name: "should not migrate when both fields are empty",
			keycloakRealmUser: &keycloakApi.KeycloakRealmUser{
				Spec: keycloakApi.KeycloakRealmUserSpec{
					Attributes:   map[string]string{},
					AttributesV2: map[string][]string{},
				},
			},
			expectedAttrs: map[string][]string{},
			shouldMigrate: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create a controller instance
			controller := &Reconcile{}

			// Perform migration
			migrated := controller.migrateAttributes(tt.keycloakRealmUser)

			// Assert migration result
			assert.Equal(t, tt.shouldMigrate, migrated)

			// Assert Attributes contains expected roles
			assert.Equal(t, tt.expectedAttrs, tt.keycloakRealmUser.Spec.AttributesV2)

			// If migration occurred, Attributes should remain unchanged for backward compatibility
			if tt.shouldMigrate {
				assert.NotNil(t, tt.keycloakRealmUser.Spec.Attributes)
			}
		})
	}
}

func TestMigratePasswordSecret(t *testing.T) {
	tests := []struct {
		name           string
		passwordSecret *keycloakApi.PasswordSecret
		wantMigrate    bool
		wantSecret     *keycloakApi.PasswordSecret
	}{
		{
			name: "nil",
		},
		{
			name:           "legacy stub",
			passwordSecret: &keycloakApi.PasswordSecret{},
			wantMigrate:    true,
		},
		{
			name:           "empty name and key with temporary",
			passwordSecret: &keycloakApi.PasswordSecret{Temporary: true},
			wantSecret:     &keycloakApi.PasswordSecret{Temporary: true},
		},
		{
			name:           "name only",
			passwordSecret: &keycloakApi.PasswordSecret{Name: "secret"},
			wantSecret:     &keycloakApi.PasswordSecret{Name: "secret"},
		},
		{
			name:           "key only",
			passwordSecret: &keycloakApi.PasswordSecret{Key: "password"},
			wantSecret:     &keycloakApi.PasswordSecret{Key: "password"},
		},
		{
			name:           "valid reference",
			passwordSecret: &keycloakApi.PasswordSecret{Name: "secret", Key: "password"},
			wantSecret:     &keycloakApi.PasswordSecret{Name: "secret", Key: "password"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			user := &keycloakApi.KeycloakRealmUser{
				Spec: keycloakApi.KeycloakRealmUserSpec{PasswordSecret: tt.passwordSecret},
			}

			assert.Equal(t, tt.wantMigrate, migratePasswordSecret(user))
			assert.Equal(t, tt.wantSecret, user.Spec.PasswordSecret)
		})
	}
}

func TestAwaitsEmailActions(t *testing.T) {
	invitation := &keycloakApi.ActionsEmail{RequestID: "2", Actions: []string{"VERIFY_EMAIL", "UPDATE_PASSWORD"}}
	sent := &keycloakApi.ActionsEmailStatus{RequestID: "2"}

	tests := []struct {
		name   string
		spec   *keycloakApi.ActionsEmail
		status keycloakApi.KeycloakRealmUserStatus
		want   bool
	}{
		{
			name:   "no actions e-mail",
			status: keycloakApi.KeycloakRealmUserStatus{ActionsEmail: sent},
		},
		{
			name:   "current request not sent yet",
			spec:   invitation,
			status: keycloakApi.KeycloakRealmUserStatus{ActionsEmail: &keycloakApi.ActionsEmailStatus{RequestID: "1"}},
		},
		{
			name:   "invited user without password",
			spec:   invitation,
			status: keycloakApi.KeycloakRealmUserStatus{ActionsEmail: sent, EmailVerified: true},
			want:   true,
		},
		{
			name:   "invited user with unverified e-mail address",
			spec:   invitation,
			status: keycloakApi.KeycloakRealmUserStatus{ActionsEmail: sent, HasPassword: true},
			want:   true,
		},
		{
			name: "requested action still stored on the user",
			spec: invitation,
			status: keycloakApi.KeycloakRealmUserStatus{
				ActionsEmail: sent, EmailVerified: true, HasPassword: true, RequiredActions: []string{"UPDATE_PASSWORD"},
			},
			want: true,
		},
		{
			name:   "user who completed the invitation",
			spec:   invitation,
			status: keycloakApi.KeycloakRealmUserStatus{ActionsEmail: sent, EmailVerified: true, HasPassword: true},
		},
		{
			name:   "password reset of a user with an unverified e-mail address",
			spec:   &keycloakApi.ActionsEmail{RequestID: "2", Actions: []string{"UPDATE_PASSWORD"}},
			status: keycloakApi.KeycloakRealmUserStatus{ActionsEmail: sent, HasPassword: true},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			user := &keycloakApi.KeycloakRealmUser{
				Spec:   keycloakApi.KeycloakRealmUserSpec{ActionsEmail: tt.spec},
				Status: tt.status,
			}

			assert.Equal(t, tt.want, awaitsEmailActions(user))
		})
	}
}

func TestReconcile_RequeueWhileRequiredActionsAreOpen(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name            string
		actionsEmail    *keycloakApi.ActionsEmail
		status          keycloakApi.KeycloakRealmUserStatus
		requiredActions *[]string
		wantRequeue     time.Duration
	}{
		{
			name:            "adopted user with a temporary password and no actions e-mail",
			requiredActions: &[]string{"UPDATE_PASSWORD"},
			wantRequeue:     userActionsRequeuePeriod,
		},
		{
			name:            "user without required actions and without actions e-mail",
			requiredActions: &[]string{},
		},
		{
			name:         "invited user who has not verified the e-mail address yet",
			actionsEmail: &keycloakApi.ActionsEmail{RequestID: "1", Actions: []string{"VERIFY_EMAIL"}},
			status:       keycloakApi.KeycloakRealmUserStatus{ActionsEmail: &keycloakApi.ActionsEmailStatus{RequestID: "1"}},
			wantRequeue:  userActionsRequeuePeriod,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			scheme := runtime.NewScheme()
			require.NoError(t, keycloakApi.AddToScheme(scheme))

			key := client.ObjectKey{Namespace: "default", Name: "user"}
			user := &keycloakApi.KeycloakRealmUser{
				ObjectMeta: metav1.ObjectMeta{Namespace: key.Namespace, Name: key.Name, Generation: 1},
				Spec: keycloakApi.KeycloakRealmUserSpec{
					Username: "user", KeepResource: true, ActionsEmail: tt.actionsEmail,
				},
				Status: tt.status,
			}

			cl := fake.NewClientBuilder().
				WithScheme(scheme).
				WithStatusSubresource(&keycloakApi.KeycloakRealmUser{}).
				WithObjects(user).
				Build()

			users := v2mocks.NewMockUsersClient(t)
			users.EXPECT().FindUserByUsername(mock.Anything, "realm", "user").
				Return(&keycloakapi.UserRepresentation{Id: ptr.To("user-id")}, nil, nil)
			users.EXPECT().UpdateUser(mock.Anything, "realm", "user-id", mock.Anything).Return(nil, nil)
			users.EXPECT().GetUser(mock.Anything, "realm", "user-id").
				Return(&keycloakapi.UserRepresentation{Id: ptr.To("user-id"), RequiredActions: tt.requiredActions}, nil, nil)
			users.EXPECT().GetUserCredentials(mock.Anything, "realm", "user-id").
				Return([]keycloakapi.CredentialRepresentation{{Type: ptr.To("password")}}, nil, nil)

			h := helpermock.NewMockControllerHelper(t)
			h.EXPECT().SetRealmOwnerRef(mock.Anything, mock.Anything).Return(nil)
			h.EXPECT().CreateKeycloakClientFromRealmRef(mock.Anything, mock.Anything).
				Return(&keycloakapi.KeycloakClient{Users: users}, "realm", nil)

			ctx := ctrl.LoggerInto(context.Background(), logr.Discard())

			res, err := NewReconcile(cl, h).Reconcile(ctx, ctrl.Request{NamespacedName: key})
			require.NoError(t, err)
			assert.Equal(t, tt.wantRequeue, res.RequeueAfter)

			got := &keycloakApi.KeycloakRealmUser{}
			require.NoError(t, cl.Get(ctx, key, got))
			assert.Equal(t, common.StatusOK, got.Status.Value)
		})
	}
}

func TestReconcile_applyDefaults_passwordSecret(t *testing.T) {
	tests := []struct {
		name           string
		passwordSecret *keycloakApi.PasswordSecret
		wantUpdated    bool
		wantSecret     *keycloakApi.PasswordSecret
	}{
		{
			name:           "stub is removed from the stored object",
			passwordSecret: &keycloakApi.PasswordSecret{},
			wantUpdated:    true,
		},
		{
			name:           "valid reference is kept",
			passwordSecret: &keycloakApi.PasswordSecret{Name: "secret", Key: "password"},
			wantSecret:     &keycloakApi.PasswordSecret{Name: "secret", Key: "password"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			scheme := runtime.NewScheme()
			require.NoError(t, keycloakApi.AddToScheme(scheme))

			user := &keycloakApi.KeycloakRealmUser{
				ObjectMeta: metav1.ObjectMeta{Name: "user", Namespace: "default"},
				Spec:       keycloakApi.KeycloakRealmUserSpec{PasswordSecret: tt.passwordSecret},
			}
			k8sClient := fake.NewClientBuilder().WithScheme(scheme).WithObjects(user).Build()

			updated, err := NewReconcile(k8sClient, nil).applyDefaults(context.Background(), user)
			require.NoError(t, err)
			assert.Equal(t, tt.wantUpdated, updated)

			got := &keycloakApi.KeycloakRealmUser{}
			require.NoError(t, k8sClient.Get(context.Background(), types.NamespacedName{Name: "user", Namespace: "default"}, got))
			assert.Equal(t, tt.wantSecret, got.Spec.PasswordSecret)
		})
	}
}

func TestReconcile_applyDefaults_optionalBools(t *testing.T) {
	tests := []struct {
		name              string
		specJSON          string
		wantEnabled       *bool
		wantEmailVerified *bool
	}{
		{
			name:     "absent stays absent",
			specJSON: `{"username":"u","passwordSecret":{"name":"","key":""}}`,
		},
		{
			name:        "enabled false is kept",
			specJSON:    `{"username":"u","enabled":false,"passwordSecret":{"name":"","key":""}}`,
			wantEnabled: ptr.To(false),
		},
		{
			name:        "enabled true is kept",
			specJSON:    `{"username":"u","enabled":true,"passwordSecret":{"name":"","key":""}}`,
			wantEnabled: ptr.To(true),
		},
		{
			name:              "emailVerified false is kept",
			specJSON:          `{"username":"u","emailVerified":false,"passwordSecret":{"name":"","key":""}}`,
			wantEmailVerified: ptr.To(false),
		},
		{
			name:              "emailVerified true is kept",
			specJSON:          `{"username":"u","emailVerified":true,"passwordSecret":{"name":"","key":""}}`,
			wantEmailVerified: ptr.To(true),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			scheme := runtime.NewScheme()
			require.NoError(t, keycloakApi.AddToScheme(scheme))

			user := &keycloakApi.KeycloakRealmUser{
				ObjectMeta: metav1.ObjectMeta{Name: "user", Namespace: "default"},
			}
			require.NoError(t, json.Unmarshal([]byte(tt.specJSON), &user.Spec))

			k8sClient := fake.NewClientBuilder().WithScheme(scheme).WithObjects(user).Build()

			updated, err := NewReconcile(k8sClient, nil).applyDefaults(context.Background(), user)
			require.NoError(t, err)
			require.True(t, updated, "the passwordSecret stub must force the full-object update")

			got := &unstructured.Unstructured{}
			got.SetGroupVersionKind(keycloakApi.GroupVersion.WithKind("KeycloakRealmUser"))
			require.NoError(t, k8sClient.Get(context.Background(), types.NamespacedName{Name: "user", Namespace: "default"}, got))

			for field, want := range map[string]*bool{"enabled": tt.wantEnabled, "emailVerified": tt.wantEmailVerified} {
				value, found, err := unstructured.NestedBool(got.Object, "spec", field)
				require.NoError(t, err)
				assert.Equal(t, want != nil, found, field)
				assert.Equal(t, ptr.Deref(want, false), value, field)
			}
		})
	}
}

func TestReconcile_applyDefaults_optionalStrings(t *testing.T) {
	tests := []struct {
		name     string
		specJSON string
		want     map[string]string
	}{
		{
			name:     "absent stays absent",
			specJSON: `{"username":"u","passwordSecret":{"name":"","key":""}}`,
		},
		{
			name:     "empty email is kept",
			specJSON: `{"username":"u","email":"","passwordSecret":{"name":"","key":""}}`,
			want:     map[string]string{"email": ""},
		},
		{
			name:     "empty firstName is kept",
			specJSON: `{"username":"u","firstName":"","passwordSecret":{"name":"","key":""}}`,
			want:     map[string]string{"firstName": ""},
		},
		{
			name:     "empty lastName is kept",
			specJSON: `{"username":"u","lastName":"","passwordSecret":{"name":"","key":""}}`,
			want:     map[string]string{"lastName": ""},
		},
		{
			name:     "set values are kept",
			specJSON: `{"username":"u","email":"a@example.com","firstName":"A","lastName":"B","passwordSecret":{"name":"","key":""}}`,
			want:     map[string]string{"email": "a@example.com", "firstName": "A", "lastName": "B"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			scheme := runtime.NewScheme()
			require.NoError(t, keycloakApi.AddToScheme(scheme))

			user := &keycloakApi.KeycloakRealmUser{
				ObjectMeta: metav1.ObjectMeta{Name: "user", Namespace: "default"},
			}
			require.NoError(t, json.Unmarshal([]byte(tt.specJSON), &user.Spec))

			k8sClient := fake.NewClientBuilder().WithScheme(scheme).WithObjects(user).Build()

			updated, err := NewReconcile(k8sClient, nil).applyDefaults(context.Background(), user)
			require.NoError(t, err)
			require.True(t, updated, "the passwordSecret stub must force the full-object update")

			got := &unstructured.Unstructured{}
			got.SetGroupVersionKind(keycloakApi.GroupVersion.WithKind("KeycloakRealmUser"))
			require.NoError(t, k8sClient.Get(context.Background(), types.NamespacedName{Name: "user", Namespace: "default"}, got))

			for _, field := range []string{"email", "firstName", "lastName"} {
				value, found, err := unstructured.NestedString(got.Object, "spec", field)
				require.NoError(t, err)

				want, wantFound := tt.want[field]
				assert.Equal(t, wantFound, found, field)
				assert.Equal(t, want, value, field)
			}
		})
	}
}

func TestReconcile_applyDefaults_optionalRequiredUserActions(t *testing.T) {
	tests := []struct {
		name      string
		specJSON  string
		wantFound bool
		want      []string
	}{
		{
			name:     "absent stays absent",
			specJSON: `{"username":"u","passwordSecret":{"name":"","key":""}}`,
		},
		{
			name:      "empty list is kept",
			specJSON:  `{"username":"u","requiredUserActions":[],"passwordSecret":{"name":"","key":""}}`,
			wantFound: true,
			want:      []string{},
		},
		{
			name:      "listed actions are kept",
			specJSON:  `{"username":"u","requiredUserActions":["VERIFY_EMAIL"],"passwordSecret":{"name":"","key":""}}`,
			wantFound: true,
			want:      []string{"VERIFY_EMAIL"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			scheme := runtime.NewScheme()
			require.NoError(t, keycloakApi.AddToScheme(scheme))

			user := &keycloakApi.KeycloakRealmUser{
				ObjectMeta: metav1.ObjectMeta{Name: "user", Namespace: "default"},
			}
			require.NoError(t, json.Unmarshal([]byte(tt.specJSON), &user.Spec))

			k8sClient := fake.NewClientBuilder().WithScheme(scheme).WithObjects(user).Build()

			updated, err := NewReconcile(k8sClient, nil).applyDefaults(context.Background(), user)
			require.NoError(t, err)
			require.True(t, updated, "the passwordSecret stub must force the full-object update")

			got := &unstructured.Unstructured{}
			got.SetGroupVersionKind(keycloakApi.GroupVersion.WithKind("KeycloakRealmUser"))
			require.NoError(t, k8sClient.Get(context.Background(), types.NamespacedName{Name: "user", Namespace: "default"}, got))

			value, found, err := unstructured.NestedStringSlice(got.Object, "spec", "requiredUserActions")
			require.NoError(t, err)
			assert.Equal(t, tt.wantFound, found)
			assert.Equal(t, tt.want, value)
		})
	}
}

func TestReconcile_ApplyDefaultsErrorWritesStatus(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		statusFails bool
		runs        int
		wantValue   string
		wantErrMsg  string
		wantWrites  int
	}{
		{
			name:       "update error is written to status",
			wantValue:  "failed to update KeycloakRealmUser default values",
			wantErrMsg: "failed to update KeycloakRealmUser default values",
			wantWrites: 1,
		},
		{
			name:       "same error twice writes once",
			runs:       2,
			wantValue:  "failed to update KeycloakRealmUser default values",
			wantErrMsg: "failed to update KeycloakRealmUser default values",
			wantWrites: 1,
		},
		{
			name:        "status write conflict returns the status error and stores nothing",
			statusFails: true,
			wantValue:   "OK",
			wantErrMsg:  "failed to update KeycloakRealmUser status",
			wantWrites:  1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			scheme := runtime.NewScheme()
			require.NoError(t, keycloakApi.AddToScheme(scheme))

			key := client.ObjectKey{Namespace: "default", Name: "user"}
			user := &keycloakApi.KeycloakRealmUser{
				ObjectMeta: metav1.ObjectMeta{Namespace: key.Namespace, Name: key.Name},
				Spec: keycloakApi.KeycloakRealmUserSpec{
					Attributes: map[string]string{"foo": "bar"},
				},
				Status: keycloakApi.KeycloakRealmUserStatus{Value: "OK"},
			}

			writes := 0

			cl := fake.NewClientBuilder().
				WithScheme(scheme).
				WithStatusSubresource(&keycloakApi.KeycloakRealmUser{}).
				WithObjects(user).
				WithInterceptorFuncs(interceptor.Funcs{
					Update: func(context.Context, client.WithWatch, client.Object, ...client.UpdateOption) error {
						return k8sErrors.NewInternalError(errors.New("update denied"))
					},
					SubResourceUpdate: func(
						ctx context.Context, c client.Client, subResourceName string, obj client.Object, opts ...client.SubResourceUpdateOption,
					) error {
						writes++

						if tt.statusFails {
							return k8sErrors.NewConflict(keycloakApi.GroupVersion.WithResource("keycloakrealmusers").GroupResource(), obj.GetName(), errors.New("conflict"))
						}

						return c.SubResource(subResourceName).Update(ctx, obj, opts...)
					},
				}).
				Build()

			ctx := ctrl.LoggerInto(context.Background(), logr.Discard())
			r := NewReconcile(cl, helpermock.NewMockControllerHelper(t))

			for range max(tt.runs, 1) {
				_, err := r.Reconcile(ctx, ctrl.Request{NamespacedName: key})
				require.ErrorContains(t, err, tt.wantErrMsg)
			}

			assert.Equal(t, tt.wantWrites, writes)

			got := &keycloakApi.KeycloakRealmUser{}
			require.NoError(t, cl.Get(ctx, key, got))
			assert.Contains(t, got.Status.Value, tt.wantValue)
		})
	}
}

func TestReconcile_DeletingRealmGoneWithOwnerRefEnabled(t *testing.T) {
	t.Parallel()

	scheme := runtime.NewScheme()
	require.NoError(t, keycloakApi.AddToScheme(scheme))

	now := metav1.Now()
	key := client.ObjectKey{Namespace: "default", Name: "user"}
	user := &keycloakApi.KeycloakRealmUser{
		ObjectMeta: metav1.ObjectMeta{
			Namespace:         key.Namespace,
			Name:              key.Name,
			DeletionTimestamp: &now,
			Finalizers:        []string{finalizerName},
		},
		Spec: keycloakApi.KeycloakRealmUserSpec{
			Username: "user",
			RealmRef: common.RealmRef{Kind: keycloakApi.KeycloakRealmKind, Name: "missing-realm"},
		},
		// A non-OK status makes the reconcile write status on the deleted object after the release.
		Status: keycloakApi.KeycloakRealmUserStatus{Value: common.StatusOK},
	}
	cl := fake.NewClientBuilder().
		WithScheme(scheme).
		WithStatusSubresource(&keycloakApi.KeycloakRealmUser{}).
		WithObjects(user).
		Build()

	h, err := helper.MakeHelper(cl, scheme, "default", destination.AllowAll(), helper.EnableOwnerRef(true))
	require.NoError(t, err)

	ctx := ctrl.LoggerInto(context.Background(), logr.Discard())

	_, err = NewReconcile(cl, h).Reconcile(ctx, ctrl.Request{NamespacedName: key})
	require.NoError(t, err)

	err = cl.Get(ctx, key, &keycloakApi.KeycloakRealmUser{})
	require.True(t, k8sErrors.IsNotFound(err), "user must be released, got: %v", err)
}

func TestReconcile_ConditionOnlyStatusChangeIsPersisted(t *testing.T) {
	t.Parallel()

	scheme := runtime.NewScheme()
	require.NoError(t, keycloakApi.AddToScheme(scheme))
	require.NoError(t, corev1.AddToScheme(scheme))

	key := client.ObjectKey{Namespace: "default", Name: "user"}
	user := &keycloakApi.KeycloakRealmUser{
		ObjectMeta: metav1.ObjectMeta{Namespace: key.Namespace, Name: key.Name, Generation: 1},
		Spec: keycloakApi.KeycloakRealmUserSpec{
			Username:       "user",
			KeepResource:   true,
			PasswordSecret: &keycloakApi.PasswordSecret{Name: "user-password", Key: "password", Temporary: true},
		},
	}
	secret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Namespace: key.Namespace, Name: "user-password"},
		Data:       map[string][]byte{"password": []byte("value")},
	}

	cl := fake.NewClientBuilder().
		WithScheme(scheme).
		WithStatusSubresource(&keycloakApi.KeycloakRealmUser{}).
		WithObjects(user, secret).
		Build()

	users := v2mocks.NewMockUsersClient(t)
	users.EXPECT().FindUserByUsername(mock.Anything, "realm", "user").
		Return(&keycloakapi.UserRepresentation{Id: ptr.To("user-id")}, nil, nil)
	users.EXPECT().UpdateUser(mock.Anything, "realm", "user-id", mock.Anything).Return(nil, nil)
	users.EXPECT().SetUserPassword(mock.Anything, "realm", "user-id", mock.Anything).Return(nil, nil).Once()
	users.EXPECT().GetUser(mock.Anything, "realm", "user-id").
		Return(&keycloakapi.UserRepresentation{Id: ptr.To("user-id"), EmailVerified: ptr.To(true)}, nil, nil)
	users.EXPECT().GetUserCredentials(mock.Anything, "realm", "user-id").
		Return([]keycloakapi.CredentialRepresentation{{Type: ptr.To("password")}}, nil, nil)

	h := helpermock.NewMockControllerHelper(t)
	h.EXPECT().SetRealmOwnerRef(mock.Anything, mock.Anything).Return(nil)
	h.EXPECT().CreateKeycloakClientFromRealmRef(mock.Anything, mock.Anything).
		Return(&keycloakapi.KeycloakClient{Users: users}, "realm", nil)

	ctx := ctrl.LoggerInto(context.Background(), logr.Discard())
	r := NewReconcile(cl, h)

	_, err := r.Reconcile(ctx, ctrl.Request{NamespacedName: key})
	require.NoError(t, err)

	got := &keycloakApi.KeycloakRealmUser{}
	require.NoError(t, cl.Get(ctx, key, got))
	require.NotEmpty(t, got.Status.PasswordSecretHash)
	assert.True(t, got.Status.EmailVerified)
	assert.True(t, got.Status.HasPassword)

	got.Generation = 2
	require.NoError(t, cl.Update(ctx, got))

	_, err = r.Reconcile(ctx, ctrl.Request{NamespacedName: key})
	require.NoError(t, err)

	require.NoError(t, cl.Get(ctx, key, got))

	cond := meta.FindStatusCondition(got.Status.Conditions, chain.ConditionPasswordSynced)
	require.NotNil(t, cond)
	assert.Equal(t, int64(2), cond.ObservedGeneration)
}
