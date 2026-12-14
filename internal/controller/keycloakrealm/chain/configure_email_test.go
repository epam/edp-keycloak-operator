package chain

import (
	"context"
	"errors"
	"maps"
	"testing"

	"github.com/go-logr/logr"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/epam/edp-keycloak-operator/api/common"
	keycloakApi "github.com/epam/edp-keycloak-operator/api/v1"
	"github.com/epam/edp-keycloak-operator/pkg/client/keycloakapi"
	v2mocks "github.com/epam/edp-keycloak-operator/pkg/client/keycloakapi/mocks"
	"github.com/epam/edp-keycloak-operator/pkg/destination"
	"github.com/epam/edp-keycloak-operator/pkg/secretref"
)

func TestConfigureEmail_ServeRequest(t *testing.T) {
	t.Parallel()

	scheme := runtime.NewScheme()
	require.NoError(t, corev1.AddToScheme(scheme))

	tests := []struct {
		name        string
		realm       *keycloakApi.KeycloakRealm
		realmClient func(t *testing.T) keycloakapi.RealmClient
		k8sClient   func(t *testing.T) client.Client
		wantErr     require.ErrorAssertionFunc
	}{
		{
			name: "realm email configured successfully",
			realm: &keycloakApi.KeycloakRealm{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "realm",
					Namespace: "default",
				},
				Spec: keycloakApi.KeycloakRealmSpec{
					RealmName: "realm",
					Smtp: &common.SMTP{
						Template: common.EmailTemplate{
							From:               "from@mailcom",
							FromDisplayName:    "from test",
							ReplyTo:            "to@mail.com",
							ReplyToDisplayName: "to test",
							EnvelopeFrom:       "envelope@mail.com",
						},
						Connection: common.EmailConnection{
							Host:           "smtp-host",
							Port:           ptr.To(25),
							EnableSSL:      true,
							EnableStartTLS: true,
							Authentication: &common.EmailAuthentication{
								Username: common.SourceRefOrVal{
									Value: "username",
								},
								Password: common.SourceRef{
									SecretKeyRef: &common.SecretKeySelector{
										LocalObjectReference: corev1.LocalObjectReference{
											Name: "secret",
										},
										Key: "secret",
									},
								},
							},
						},
					},
				},
			},
			k8sClient: func(t *testing.T) client.Client {
				return fake.NewClientBuilder().WithScheme(scheme).WithObjects(
					&corev1.Secret{
						ObjectMeta: metav1.ObjectMeta{
							Name:      "secret",
							Namespace: "default",
						},
						Data: map[string][]byte{
							"secret": []byte("password"),
						},
					},
				).Build()
			},
			realmClient: func(t *testing.T) keycloakapi.RealmClient {
				m := v2mocks.NewMockRealmClient(t)

				m.EXPECT().GetRealm(mock.Anything, "realm").
					Return(&keycloakapi.RealmRepresentation{
						Realm: ptr.To("realm"),
					}, nil, nil)

				m.EXPECT().UpdateRealm(mock.Anything, "realm", mock.MatchedBy(func(rep keycloakapi.RealmRepresentation) bool {
					return rep.SmtpServer != nil &&
						(*rep.SmtpServer)["from"] == "from@mailcom" &&
						(*rep.SmtpServer)["user"] == "username" &&
						(*rep.SmtpServer)["password"] == "password"
				})).Return(nil, nil)

				return m
			},
			wantErr: require.NoError,
		},
		{
			name: "secret not found",
			realm: &keycloakApi.KeycloakRealm{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "realm",
					Namespace: "default",
				},
				Spec: keycloakApi.KeycloakRealmSpec{
					RealmName: "realm",
					Smtp: &common.SMTP{
						Template: common.EmailTemplate{
							From: "from@mailcom",
						},
						Connection: common.EmailConnection{
							Host: "smtp-host",
							Authentication: &common.EmailAuthentication{
								Username: common.SourceRefOrVal{
									Value: "username",
								},
								Password: common.SourceRef{
									SecretKeyRef: &common.SecretKeySelector{
										LocalObjectReference: corev1.LocalObjectReference{
											Name: "secret",
										},
										Key: "secret",
									},
								},
							},
						},
					},
				},
			},
			k8sClient: func(t *testing.T) client.Client {
				return fake.NewClientBuilder().WithScheme(scheme).WithObjects().Build()
			},
			realmClient: func(t *testing.T) keycloakapi.RealmClient {
				m := v2mocks.NewMockRealmClient(t)

				m.EXPECT().GetRealm(mock.Anything, "realm").
					Return(&keycloakapi.RealmRepresentation{
						Realm: ptr.To("realm"),
					}, nil, nil)

				return m
			},
			wantErr: func(t require.TestingT, err error, i ...any) {
				require.Error(t, err)
				require.Contains(t, err.Error(), "unable to get password")
			},
		},
		{
			name: "failed to get realm",
			realm: &keycloakApi.KeycloakRealm{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "realm",
					Namespace: "default",
				},
				Spec: keycloakApi.KeycloakRealmSpec{
					RealmName: "realm",
					Smtp: &common.SMTP{
						Template: common.EmailTemplate{
							From: "from@mailcom",
						},
						Connection: common.EmailConnection{
							Host: "smtp-host",
						},
					},
				},
			},
			k8sClient: func(t *testing.T) client.Client {
				return fake.NewClientBuilder().WithScheme(scheme).WithObjects().Build()
			},
			realmClient: func(t *testing.T) keycloakapi.RealmClient {
				m := v2mocks.NewMockRealmClient(t)

				m.EXPECT().GetRealm(mock.Anything, "realm").
					Return(nil, nil, errors.New("realm not found"))

				return m
			},
			wantErr: func(t require.TestingT, err error, i ...any) {
				require.Error(t, err)
				require.Contains(t, err.Error(), "realm not found")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := ConfigureEmail{
				client: tt.k8sClient(t),
				guard:  destination.AllowAll(),
			}
			mockRealm := tt.realmClient(t)
			kClient := &keycloakapi.KeycloakClient{Realms: mockRealm}

			tt.wantErr(t,
				s.ServeRequest(
					ctrl.LoggerInto(
						context.Background(),
						logr.Discard(),
					),
					tt.realm,
					kClient,
				),
			)
		})
	}
}

func TestConfigureRealmEmail(t *testing.T) {
	t.Parallel()

	scheme := runtime.NewScheme()
	require.NoError(t, corev1.AddToScheme(scheme))

	const namespace = "default"

	emailSpec := &common.SMTP{
		Template: common.EmailTemplate{From: "from@mail.com"},
		Connection: common.EmailConnection{
			Host: "smtp-host",
			Port: ptr.To(25),
			Authentication: &common.EmailAuthentication{
				Username: common.SourceRefOrVal{Value: "username"},
				Password: common.SourceRef{
					SecretKeyRef: &common.SecretKeySelector{
						LocalObjectReference: corev1.LocalObjectReference{Name: "secret"},
						Key:                  "secret",
					},
				},
			},
		},
	}

	newK8sClient := func(t *testing.T, password string) client.Client {
		t.Helper()

		return fake.NewClientBuilder().WithScheme(scheme).WithObjects(
			&corev1.Secret{
				ObjectMeta: metav1.ObjectMeta{Name: "secret", Namespace: namespace},
				Data:       map[string][]byte{"secret": []byte(password)},
			},
		).Build()
	}

	inSyncSmtpServer := map[string]string{
		"from":               "from@mail.com",
		"fromDisplayName":    "",
		"replyTo":            "",
		"replyToDisplayName": "",
		"envelopeFrom":       "",
		"host":               "smtp-host",
		"port":               "25",
		"ssl":                "false",
		"starttls":           "false",
		"auth":               "true",
		"user":               "username",
		"password":           keycloakapi.MaskedSecretValue,
	}

	// Every case seeds an identical secret, so one probe client yields the version token the
	// handler will compute for all of them.
	probeSecret := corev1.Secret{}
	require.NoError(t, newK8sClient(t, "password").Get(
		context.Background(),
		client.ObjectKey{Namespace: namespace, Name: "secret"},
		&probeSecret,
	))

	resolvedHash := secretref.ValuesHashSingle(map[string]string{
		"password": secretref.SecretKeyVersion(&probeSecret, "secret"),
	})

	tests := []struct {
		name        string
		storedHash  string
		forceWrite  bool
		k8sClient   client.Client
		realmClient func(t *testing.T) keycloakapi.RealmClient
		wantHash    string
		wantErr     require.ErrorAssertionFunc
	}{
		{
			// smtpServer already matches spec and the hash matches, so UpdateRealm is
			// intentionally not stubbed here.
			name:       "in sync and hash matches — no write",
			storedHash: resolvedHash,
			forceWrite: false,
			k8sClient:  newK8sClient(t, "password"),
			realmClient: func(t *testing.T) keycloakapi.RealmClient {
				m := v2mocks.NewMockRealmClient(t)
				m.EXPECT().GetRealm(mock.Anything, "realm").
					Return(&keycloakapi.RealmRepresentation{SmtpServer: &inSyncSmtpServer}, nil, nil)

				return m
			},
			wantHash: resolvedHash,
			wantErr:  require.NoError,
		},
		{
			name:       "empty stored hash (upgrade path) — write forced",
			storedHash: "",
			forceWrite: false,
			k8sClient:  newK8sClient(t, "password"),
			realmClient: func(t *testing.T) keycloakapi.RealmClient {
				m := v2mocks.NewMockRealmClient(t)
				m.EXPECT().GetRealm(mock.Anything, "realm").
					Return(&keycloakapi.RealmRepresentation{SmtpServer: &inSyncSmtpServer}, nil, nil)
				m.EXPECT().UpdateRealm(mock.Anything, "realm", mock.Anything).Return(nil, nil)

				return m
			},
			wantHash: resolvedHash,
			wantErr:  require.NoError,
		},
		{
			name:       "forceWrite true — write applied even though in sync",
			storedHash: resolvedHash,
			forceWrite: true,
			k8sClient:  newK8sClient(t, "password"),
			realmClient: func(t *testing.T) keycloakapi.RealmClient {
				m := v2mocks.NewMockRealmClient(t)
				m.EXPECT().GetRealm(mock.Anything, "realm").
					Return(&keycloakapi.RealmRepresentation{SmtpServer: &inSyncSmtpServer}, nil, nil)
				m.EXPECT().UpdateRealm(mock.Anything, "realm", mock.Anything).Return(nil, nil)

				return m
			},
			wantHash: resolvedHash,
			wantErr:  require.NoError,
		},
		{
			name:       "password rotated — hash mismatch forces write despite matching non-password fields",
			storedHash: secretref.ValuesHashSingle(map[string]string{"password": "secret:secret:secret@stale-uid@1"}),
			forceWrite: false,
			k8sClient:  newK8sClient(t, "password"),
			realmClient: func(t *testing.T) keycloakapi.RealmClient {
				m := v2mocks.NewMockRealmClient(t)
				m.EXPECT().GetRealm(mock.Anything, "realm").
					Return(&keycloakapi.RealmRepresentation{SmtpServer: &inSyncSmtpServer}, nil, nil)
				m.EXPECT().UpdateRealm(mock.Anything, "realm", mock.Anything).Return(nil, nil)

				return m
			},
			wantHash: resolvedHash,
			wantErr:  require.NoError,
		},
		{
			name:       "GetRealm returns no realm body — error, no write",
			storedHash: resolvedHash,
			forceWrite: false,
			k8sClient:  newK8sClient(t, "password"),
			realmClient: func(t *testing.T) keycloakapi.RealmClient {
				m := v2mocks.NewMockRealmClient(t)
				m.EXPECT().GetRealm(mock.Anything, "realm").Return(nil, nil, nil)

				return m
			},
			wantHash: "",
			wantErr: func(t require.TestingT, err error, _ ...any) {
				require.ErrorIs(t, err, keycloakapi.ErrNilRealmRepresentation)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			gotHash, err := ConfigureRealmEmail(context.Background(), RealmEmailParams{
				RealmName:        "realm",
				EmailSpec:        emailSpec,
				SecretsNamespace: namespace,
				RealmClient:      tt.realmClient(t),
				K8sClient:        tt.k8sClient,
				StoredHash:       tt.storedHash,
				ForceWrite:       tt.forceWrite,
				Guard:            destination.AllowAll(),
			})

			tt.wantErr(t, err)
			require.Equal(t, tt.wantHash, gotHash)
		})
	}
}

// With no port in spec the operator sends none and Keycloak picks 465 (SSL) or 25. A port left
// in Keycloak from an earlier spec must be removed.
func TestConfigureRealmEmail_PortOmitted(t *testing.T) {
	t.Parallel()

	emailSpec := &common.SMTP{
		Template:   common.EmailTemplate{From: "from@mail.com"},
		Connection: common.EmailConnection{Host: "smtp-host", EnableSSL: true},
	}

	inSyncSmtpServer, _, err := convertEmailSpecToMap(context.Background(), emailSpec, "smtp-host", "", nil)
	require.NoError(t, err)
	require.NotContains(t, inSyncSmtpServer, "port")

	withStalePort := maps.Clone(inSyncSmtpServer)
	withStalePort["port"] = "25"

	storedHash := secretref.ValuesHashSingle(map[string]string{})

	tests := []struct {
		name        string
		realmClient func(t *testing.T) keycloakapi.RealmClient
	}{
		{
			// UpdateRealm is intentionally not stubbed.
			name: "Keycloak has no port — no write",
			realmClient: func(t *testing.T) keycloakapi.RealmClient {
				m := v2mocks.NewMockRealmClient(t)
				m.EXPECT().GetRealm(mock.Anything, "realm").
					Return(&keycloakapi.RealmRepresentation{SmtpServer: &inSyncSmtpServer}, nil, nil)

				return m
			},
		},
		{
			name: "Keycloak has stale port — write without port",
			realmClient: func(t *testing.T) keycloakapi.RealmClient {
				m := v2mocks.NewMockRealmClient(t)
				m.EXPECT().GetRealm(mock.Anything, "realm").
					Return(&keycloakapi.RealmRepresentation{SmtpServer: &withStalePort}, nil, nil)
				m.EXPECT().UpdateRealm(mock.Anything, "realm", mock.MatchedBy(func(r keycloakapi.RealmRepresentation) bool {
					_, hasPort := (*r.SmtpServer)["port"]

					return !hasPort && (*r.SmtpServer)["ssl"] == "true"
				})).Return(nil, nil)

				return m
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			gotHash, err := ConfigureRealmEmail(context.Background(), RealmEmailParams{
				RealmName:   "realm",
				EmailSpec:   emailSpec,
				RealmClient: tt.realmClient(t),
				StoredHash:  storedHash,
				Guard:       destination.AllowAll(),
			})

			require.NoError(t, err)
			require.Equal(t, storedHash, gotHash)
		})
	}
}

// Host, port and sender read from a Secret land in the realm, the resolved host passes the
// destination guard, and the reference versions feed the hash so a changed Secret forces a write.
func TestConfigureRealmEmail_SourceRefs(t *testing.T) {
	t.Parallel()

	const namespace = "default"

	scheme := runtime.NewScheme()
	require.NoError(t, corev1.AddToScheme(scheme))

	secretRef := func(key string) *common.SourceRef {
		return &common.SourceRef{SecretKeyRef: &common.SecretKeySelector{
			LocalObjectReference: corev1.LocalObjectReference{Name: "smtp"},
			Key:                  key,
		}}
	}

	emailSpec := &common.SMTP{
		Template: common.EmailTemplate{FromRef: secretRef("from")},
		Connection: common.EmailConnection{
			HostRef:        secretRef("host"),
			PortRef:        secretRef("port"),
			EnableStartTLS: true,
			Authentication: &common.EmailAuthentication{
				Username: common.SourceRefOrVal{SourceRef: *secretRef("username")},
				Password: *secretRef("password"),
			},
		},
	}

	newK8sClient := func(t *testing.T, data map[string]string) client.Client {
		t.Helper()

		secret := &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Name: "smtp", Namespace: namespace}, Data: map[string][]byte{}}
		for k, v := range data {
			secret.Data[k] = []byte(v)
		}

		return fake.NewClientBuilder().WithScheme(scheme).WithObjects(secret).Build()
	}

	validData := map[string]string{
		"host":     "smtp.example.com",
		"port":     " 587\n",
		"from":     "no-reply@example.com",
		"username": "user",
		"password": "pass",
	}

	withData := func(key, value string) map[string]string {
		data := maps.Clone(validData)
		if value == "" {
			delete(data, key)
		} else {
			data[key] = value
		}

		return data
	}

	t.Run("references resolved and hashed", func(t *testing.T) {
		t.Parallel()

		k8sClient := newK8sClient(t, validData)

		secret := corev1.Secret{}
		require.NoError(t, k8sClient.Get(context.Background(), client.ObjectKey{Namespace: namespace, Name: "smtp"}, &secret))

		wantHash := secretref.ValuesHashSingle(map[string]string{
			"host":     secretref.SecretKeyVersion(&secret, "host"),
			"port":     secretref.SecretKeyVersion(&secret, "port"),
			"from":     secretref.SecretKeyVersion(&secret, "from"),
			"password": secretref.SecretKeyVersion(&secret, "password"),
		})

		guard, err := destination.New([]string{"smtp.example.com"}, true)
		require.NoError(t, err)

		m := v2mocks.NewMockRealmClient(t)
		m.EXPECT().GetRealm(mock.Anything, "realm").Return(&keycloakapi.RealmRepresentation{}, nil, nil)
		m.EXPECT().UpdateRealm(mock.Anything, "realm", mock.MatchedBy(func(r keycloakapi.RealmRepresentation) bool {
			s := *r.SmtpServer

			return s["host"] == "smtp.example.com" && s["port"] == "587" && s["from"] == "no-reply@example.com" &&
				s["user"] == "user" && s["password"] == "pass" && s["starttls"] == "true"
		})).Return(nil, nil)

		gotHash, err := ConfigureRealmEmail(context.Background(), RealmEmailParams{
			RealmName:        "realm",
			EmailSpec:        emailSpec,
			SecretsNamespace: namespace,
			RealmClient:      m,
			K8sClient:        k8sClient,
			Guard:            guard,
		})

		require.NoError(t, err)
		require.Equal(t, wantHash, gotHash)
	})

	errorCases := []struct {
		name    string
		data    map[string]string
		guard   []string
		wantErr string
	}{
		{name: "resolved host not allowed", data: validData, guard: []string{"other.example.com"}, wantErr: "spec.smtp.connection.hostRef"},
		{name: "host key missing", data: withData("host", ""), wantErr: "spec.smtp.connection.hostRef resolves to an empty value"},
		{name: "from key missing", data: withData("from", ""), wantErr: "spec.smtp.template.fromRef resolves to an empty value"},
		{name: "port not a number", data: withData("port", "smtp"), wantErr: "portRef must resolve to a port"},
		{name: "port out of range", data: withData("port", "70000"), wantErr: "portRef must resolve to a port"},
	}

	for _, tc := range errorCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			guard := destination.AllowAll()

			if tc.guard != nil {
				var err error

				guard, err = destination.New(tc.guard, true)
				require.NoError(t, err)
			}

			// UpdateRealm is intentionally not stubbed: no write may happen.
			m := v2mocks.NewMockRealmClient(t)
			m.EXPECT().GetRealm(mock.Anything, "realm").Return(&keycloakapi.RealmRepresentation{}, nil, nil).Maybe()

			_, err := ConfigureRealmEmail(context.Background(), RealmEmailParams{
				RealmName:        "realm",
				EmailSpec:        emailSpec,
				SecretsNamespace: namespace,
				RealmClient:      m,
				K8sClient:        newK8sClient(t, tc.data),
				Guard:            guard,
			})

			require.ErrorContains(t, err, tc.wantErr)
		})
	}
}
