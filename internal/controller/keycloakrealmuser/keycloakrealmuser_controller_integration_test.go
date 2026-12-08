package keycloakrealmuser

import (
	"fmt"
	"net/http"
	"slices"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	corev1 "k8s.io/api/core/v1"
	k8sErrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/epam/edp-keycloak-operator/api/common"
	keycloakApi "github.com/epam/edp-keycloak-operator/api/v1"
	"github.com/epam/edp-keycloak-operator/internal/controller/keycloakrealmuser/chain"
	"github.com/epam/edp-keycloak-operator/pkg/client/keycloakapi"
	"github.com/epam/edp-keycloak-operator/pkg/objectmeta"
	"github.com/epam/edp-keycloak-operator/pkg/testutils"
)

var _ = Describe("KeycloakRealmUser controller", Ordered, func() {
	const (
		userCR         = "test-keycloak-realm-user"
		userSecretName = "test-user-secret"
	)
	It("Should create KeycloakRealmUser", func() {
		By("Creating group for user")
		_, err := keycloakApiClient.Groups.CreateGroup(ctx, KeycloakRealmCR, keycloakapi.GroupRepresentation{
			Name: ptr.To("test-user-group"),
		})
		if err != nil && !keycloakapi.IsConflict(err) {
			Expect(err).ShouldNot(HaveOccurred())
		}

		By("Creating group and subgroup for user")
		_, err = keycloakApiClient.Groups.CreateGroup(ctx, KeycloakRealmCR, keycloakapi.GroupRepresentation{
			Name: ptr.To("test-user-group2"),
		})
		if err != nil && !keycloakapi.IsConflict(err) {
			Expect(err).ShouldNot(HaveOccurred())
		}

		gr, _, err := keycloakApiClient.Groups.GetGroups(ctx, KeycloakRealmCR, &keycloakapi.GetGroupsParams{
			Search: ptr.To("test-user-group2"),
		})
		Expect(err).ShouldNot(HaveOccurred())
		Expect(gr).Should(HaveLen(1))

		_, err = keycloakApiClient.Groups.CreateChildGroup(ctx, KeycloakRealmCR, *gr[0].Id, keycloakapi.GroupRepresentation{
			Name: ptr.To("test-user-group2-subgroup"),
		})
		if err != nil && !keycloakapi.IsConflict(err) {
			Expect(err).ShouldNot(HaveOccurred())
		}

		By("Creating a top-level group with the same name as the subgroup")
		_, err = keycloakApiClient.Groups.CreateGroup(ctx, KeycloakRealmCR, keycloakapi.GroupRepresentation{
			Name: ptr.To("test-user-group2-subgroup"),
		})
		if err != nil && !keycloakapi.IsConflict(err) {
			Expect(err).ShouldNot(HaveOccurred())
		}

		By("Creating role for user")
		_, err = keycloakApiClient.Roles.CreateRealmRole(ctx, KeycloakRealmCR, keycloakapi.RoleRepresentation{
			Name: ptr.To("test-user-role"),
		})
		if err != nil && !keycloakapi.IsConflict(err) {
			Expect(err).ShouldNot(HaveOccurred())
		}

		By("Creating Identity Provider")
		_, err = keycloakApiClient.IdentityProviders.CreateIdentityProvider(
			ctx,
			KeycloakRealmCR,
			keycloakapi.IdentityProviderRepresentation{
				Alias:                     ptr.To("test-idp"),
				DisplayName:               ptr.To("Test Identity Provider"),
				ProviderId:                ptr.To("oidc"),
				Enabled:                   ptr.To(true),
				TrustEmail:                ptr.To(true),
				StoreToken:                ptr.To(true),
				AddReadTokenRoleOnCreate:  ptr.To(false),
				LinkOnly:                  ptr.To(false),
				FirstBrokerLoginFlowAlias: ptr.To("first broker login"),
				Config: &map[string]string{
					"clientId":         "test-client-id",
					"clientSecret":     "test-client-secret",
					"issuer":           "https://example.com",
					"authorizationUrl": "https://example.com/auth",
					"tokenUrl":         "https://example.com/token",
					"userInfoUrl":      "https://example.com/userinfo",
				},
			},
		)
		if err != nil && !keycloakapi.IsConflict(err) {
			Expect(err).ShouldNot(HaveOccurred())
		}

		By("Creating a KeycloakRealmUser with realm roles and client roles")
		user := &keycloakApi.KeycloakRealmUser{
			ObjectMeta: metav1.ObjectMeta{
				Name:      userCR,
				Namespace: ns,
			},
			Spec: keycloakApi.KeycloakRealmUserSpec{
				RealmRef: common.RealmRef{
					Kind: keycloakApi.KeycloakRealmKind,
					Name: KeycloakRealmCR,
				},
				Username:      "test-user",
				Email:         ptr.To("test-user@mail.com"),
				FirstName:     ptr.To("test-first-name"),
				LastName:      ptr.To("test-last-name"),
				Enabled:       ptr.To(true),
				EmailVerified: ptr.To(true),
				RequiredUserActions: ptr.To([]string{
					"VERIFY_EMAIL",
				}),
				Roles: ptr.To([]string{
					"offline_access",
					"uma_authorization",
				}),
				ClientRoles: []keycloakApi.UserClientRole{
					{
						ClientID: "account",
						Roles: ptr.To([]string{
							"view-profile",
							"view-groups",
						}),
					},
					{
						ClientID: "realm-management",
						Roles: ptr.To([]string{
							"create-client",
						}),
					},
				},
				Groups: ptr.To([]string{
					"test-user-group",
					"/test-user-group2/test-user-group2-subgroup",
				}),
				AttributesV2: map[string][]string{
					"attr1": {"test-value"},
				},
				KeepResource:      true,
				IdentityProviders: &[]string{"test-idp"},
			},
		}
		Expect(k8sClient.Create(ctx, user)).Should(Succeed())
		Eventually(func(g Gomega) {
			createdUser := &keycloakApi.KeycloakRealmUser{}
			err = k8sClient.Get(ctx, types.NamespacedName{Name: userCR, Namespace: ns}, createdUser)
			g.Expect(err).ShouldNot(HaveOccurred())
			g.Expect(createdUser.Status.Value).Should(Equal(common.StatusOK))
		}).WithTimeout(time.Second * 20).WithPolling(time.Second).Should(Succeed())

		// Verify that the roles were created in Keycloak
		Eventually(func(g Gomega) {
			foundUser, _, err := keycloakApiClient.Users.FindUserByUsername(ctx, KeycloakRealmCR, user.Spec.Username)
			g.Expect(err).ShouldNot(HaveOccurred())
			g.Expect(foundUser).ShouldNot(BeNil())
			g.Expect(foundUser.Id).ShouldNot(BeNil())

			// Get user realm role mappings
			realmRoles, _, err := keycloakApiClient.Users.GetUserRealmRoleMappings(ctx, KeycloakRealmCR, *foundUser.Id)
			g.Expect(err).ShouldNot(HaveOccurred())

			// Check realm roles
			realmRoleNames := make([]string, 0)
			for _, role := range realmRoles {
				if role.Name != nil {
					realmRoleNames = append(realmRoleNames, *role.Name)
				}
			}
			g.Expect(realmRoleNames).Should(ContainElement("offline_access"))
			g.Expect(realmRoleNames).Should(ContainElement("uma_authorization"))

			// Check client roles for account client
			accountClients, _, err := keycloakApiClient.Clients.GetClients(ctx, KeycloakRealmCR, &keycloakapi.GetClientsParams{ClientId: ptr.To("account")})
			g.Expect(err).ShouldNot(HaveOccurred())
			g.Expect(accountClients).ShouldNot(BeEmpty())

			accountClientRoles, _, err := keycloakApiClient.Users.GetUserClientRoleMappings(ctx, KeycloakRealmCR, *foundUser.Id, *accountClients[0].Id)
			g.Expect(err).ShouldNot(HaveOccurred())

			accountClientRoleNames := make([]string, 0)
			for _, role := range accountClientRoles {
				if role.Name != nil {
					accountClientRoleNames = append(accountClientRoleNames, *role.Name)
				}
			}
			g.Expect(accountClientRoleNames).Should(ContainElement("view-profile"))
			g.Expect(accountClientRoleNames).Should(ContainElement("view-groups"))

			// Check client roles for realm-management client
			realmMgmtClients, _, err := keycloakApiClient.Clients.GetClients(ctx, KeycloakRealmCR, &keycloakapi.GetClientsParams{ClientId: ptr.To("realm-management")})
			g.Expect(err).ShouldNot(HaveOccurred())
			g.Expect(realmMgmtClients).ShouldNot(BeEmpty())

			realmMgmtClientRoles, _, err := keycloakApiClient.Users.GetUserClientRoleMappings(ctx, KeycloakRealmCR, *foundUser.Id, *realmMgmtClients[0].Id)
			g.Expect(err).ShouldNot(HaveOccurred())

			realmManagementClientRoleNames := make([]string, 0)
			for _, role := range realmMgmtClientRoles {
				if role.Name != nil {
					realmManagementClientRoleNames = append(realmManagementClientRoleNames, *role.Name)
				}
			}
			g.Expect(realmManagementClientRoleNames).Should(ContainElement("create-client"))

			storedUser, _, err := keycloakApiClient.Users.GetUser(ctx, KeycloakRealmCR, *foundUser.Id)
			g.Expect(err).ShouldNot(HaveOccurred())
			g.Expect(storedUser).ShouldNot(BeNil())
			g.Expect(storedUser.Attributes).ShouldNot(BeNil())
			g.Expect(*storedUser.Attributes).Should(HaveKeyWithValue("attr1", []string{"test-value"}))

			// Verify group membership - both plain name and slash-prefixed path groups
			userGroups, _, err := keycloakApiClient.Users.GetUserGroups(ctx, KeycloakRealmCR, *foundUser.Id)
			g.Expect(err).ShouldNot(HaveOccurred())

			groupNames := make([]string, 0)
			for _, grp := range userGroups {
				if grp.Path != nil {
					groupNames = append(groupNames, *grp.Path)
				}
			}

			g.Expect(groupNames).Should(ContainElement("/test-user-group"))
			// Verify the slash-prefixed path resolved to the child group, not the top-level
			// group with the same name.
			g.Expect(groupNames).Should(ContainElement("/test-user-group2/test-user-group2-subgroup"))
			g.Expect(groupNames).ShouldNot(ContainElement("/test-user-group2-subgroup"))
		}, time.Minute, time.Second*5).Should(Succeed())
	})
	It("Should create KeycloakRealmUser with password", func() {
		By("Creating a password secret")
		passwordSecret := &corev1.Secret{
			ObjectMeta: metav1.ObjectMeta{
				Name:      userSecretName,
				Namespace: ns,
			},
			Data: map[string][]byte{
				"password": []byte("test-password-123"),
			},
		}
		Expect(k8sClient.Create(ctx, passwordSecret)).Should(Succeed())

		By("Creating a KeycloakRealmUser with password secret")
		user := &keycloakApi.KeycloakRealmUser{
			ObjectMeta: metav1.ObjectMeta{
				Name:      "test-keycloak-realm-user-with-password",
				Namespace: ns,
			},
			Spec: keycloakApi.KeycloakRealmUserSpec{
				RealmRef: common.RealmRef{
					Kind: keycloakApi.KeycloakRealmKind,
					Name: KeycloakRealmCR,
				},
				Username:  "test-user-with-password",
				Email:     ptr.To("test-user-with-password@mail.com"),
				FirstName: ptr.To("test-first-name"),
				LastName:  ptr.To("test-last-name"),
				Enabled:   ptr.To(true),
				PasswordSecret: &keycloakApi.PasswordSecret{
					Name:      passwordSecret.Name,
					Key:       "password",
					Temporary: false,
				},
				KeepResource: true,
			},
		}
		Expect(k8sClient.Create(ctx, user)).Should(Succeed())
		Eventually(func(g Gomega) {
			createdUser := &keycloakApi.KeycloakRealmUser{}
			err := k8sClient.Get(ctx, types.NamespacedName{Name: user.Name, Namespace: ns}, createdUser)
			g.Expect(err).ShouldNot(HaveOccurred())
			g.Expect(createdUser.Status.Value).Should(Equal(common.StatusOK))

			// Verify PasswordSynced condition is set correctly for non-temporary password
			passwordSyncedCondition := meta.FindStatusCondition(createdUser.Status.Conditions, chain.ConditionPasswordSynced)
			g.Expect(passwordSyncedCondition).ShouldNot(BeNil(), "PasswordSynced condition should exist")
			g.Expect(passwordSyncedCondition.Status).Should(Equal(metav1.ConditionTrue), "PasswordSynced condition should be True")
			g.Expect(passwordSyncedCondition.Reason).Should(Equal(chain.ReasonPasswordSetFromSecret), "Reason should be PasswordSetFromSecret")
			g.Expect(passwordSyncedCondition.Message).Should(ContainSubstring("Password synced from secret"))
			g.Expect(createdUser.Status.LastSyncedPasswordSecretVersion).ShouldNot(BeEmpty(), "LastSyncedPasswordSecretVersion should be set")
		}).WithTimeout(time.Second * 20).WithPolling(time.Second).Should(Succeed())

		By("Verifying user exists in Keycloak")
		Eventually(func(g Gomega) {
			foundUser, _, err := keycloakApiClient.Users.FindUserByUsername(ctx, KeycloakRealmCR, user.Spec.Username)
			g.Expect(err).ShouldNot(HaveOccurred())
			g.Expect(foundUser).ShouldNot(BeNil())
			g.Expect(*foundUser.Username).Should(Equal(user.Spec.Username))
			g.Expect(*foundUser.Email).Should(Equal(ptr.Deref(user.Spec.Email, "")))
		}, time.Minute, time.Second*5).Should(Succeed())
	})
	It("Should create KeycloakRealmUser with temporary password", func() {
		By("Creating a KeycloakRealmUser with temporary password secret")
		user := &keycloakApi.KeycloakRealmUser{
			ObjectMeta: metav1.ObjectMeta{
				Name:      "test-keycloak-realm-user-with-temp-password",
				Namespace: ns,
			},
			Spec: keycloakApi.KeycloakRealmUserSpec{
				RealmRef: common.RealmRef{
					Kind: keycloakApi.KeycloakRealmKind,
					Name: KeycloakRealmCR,
				},
				Username:  "test-user-with-temp-password",
				Email:     ptr.To("test-user-with-temp-password@mail.com"),
				FirstName: ptr.To("test-first-name"),
				LastName:  ptr.To("test-last-name"),
				Enabled:   ptr.To(true),
				PasswordSecret: &keycloakApi.PasswordSecret{
					Name:      userSecretName,
					Key:       "password",
					Temporary: true,
				},
				KeepResource: true,
			},
		}
		Expect(k8sClient.Create(ctx, user)).Should(Succeed())
		Eventually(func(g Gomega) {
			createdUser := &keycloakApi.KeycloakRealmUser{}
			err := k8sClient.Get(ctx, types.NamespacedName{Name: user.Name, Namespace: ns}, createdUser)
			g.Expect(err).ShouldNot(HaveOccurred())
			g.Expect(createdUser.Status.Value).Should(Equal(common.StatusOK))

			// Verify PasswordSynced condition is set correctly for temporary password
			passwordSyncedCondition := meta.FindStatusCondition(createdUser.Status.Conditions, chain.ConditionPasswordSynced)
			g.Expect(passwordSyncedCondition).ShouldNot(BeNil(), "PasswordSynced condition should exist")
			g.Expect(passwordSyncedCondition.Status).Should(Equal(metav1.ConditionTrue), "PasswordSynced condition should be True")
			g.Expect(passwordSyncedCondition.Reason).Should(Equal(chain.ReasonTemporaryPasswordSet), "Reason should be TemporaryPasswordSet")
			g.Expect(passwordSyncedCondition.Message).Should(ContainSubstring("Temporary password set from secret"))
			g.Expect(passwordSyncedCondition.Message).Should(ContainSubstring("written once per source"))
			g.Expect(createdUser.Status.LastSyncedPasswordSecretVersion).ShouldNot(BeEmpty(), "LastSyncedPasswordSecretVersion should be set")
		}).WithTimeout(time.Second * 20).WithPolling(time.Second).Should(Succeed())

		By("Verifying user exists in Keycloak with UPDATE_PASSWORD required action")
		Eventually(func(g Gomega) {
			foundUser, _, err := keycloakApiClient.Users.FindUserByUsername(ctx, KeycloakRealmCR, user.Spec.Username)
			g.Expect(err).ShouldNot(HaveOccurred())
			g.Expect(foundUser).ShouldNot(BeNil())
			g.Expect(*foundUser.Username).Should(Equal(user.Spec.Username))
			g.Expect(*foundUser.Email).Should(Equal(ptr.Deref(user.Spec.Email, "")))
			// Temporary password should set UPDATE_PASSWORD required action
			g.Expect(foundUser.RequiredActions).ShouldNot(BeNil())
			g.Expect(*foundUser.RequiredActions).Should(ContainElement("UPDATE_PASSWORD"))
		}, time.Minute, time.Second*5).Should(Succeed())
	})
	It("Should update KeycloakRealmUser", func() {
		By("Getting KeycloakRealmUser")
		user := &keycloakApi.KeycloakRealmUser{}
		Expect(k8sClient.Get(ctx, types.NamespacedName{Namespace: ns, Name: userCR}, user)).Should(Succeed())

		By("Updating a parent KeycloakRealmUser")
		user.Spec.FirstName = ptr.To("new-first-name")
		user.Spec.LastName = ptr.To("new-last-name")

		Expect(k8sClient.Update(ctx, user)).Should(Succeed())
		Eventually(func(g Gomega) {
			updatedUser := &keycloakApi.KeycloakRealmUser{}
			err := k8sClient.Get(ctx, types.NamespacedName{Name: user.Name, Namespace: ns}, updatedUser)
			g.Expect(err).ShouldNot(HaveOccurred())
			g.Expect(updatedUser.Status.Value).Should(Equal(common.StatusOK))
		}, time.Minute, time.Second*5).Should(Succeed())

		Eventually(func(g Gomega) {
			foundUser, _, err := keycloakApiClient.Users.FindUserByUsername(ctx, KeycloakRealmCR, user.Spec.Username)
			g.Expect(err).ShouldNot(HaveOccurred())
			g.Expect(foundUser).ShouldNot(BeNil())
			g.Expect(*foundUser.FirstName).Should(Equal("new-first-name"))
			g.Expect(*foundUser.LastName).Should(Equal("new-last-name"))
		}, time.Minute, time.Second*5).Should(Succeed())
	})
	It("Should update KeycloakRealmUser roles", func() {
		By("Getting KeycloakRealmUser")
		user := &keycloakApi.KeycloakRealmUser{}
		Expect(k8sClient.Get(ctx, types.NamespacedName{Namespace: ns, Name: userCR}, user)).Should(Succeed())

		By("Updating KeycloakRealmUser roles")
		user.Spec.Roles = ptr.To([]string{
			"offline_access",
		})
		user.Spec.ClientRoles = []keycloakApi.UserClientRole{
			{
				ClientID: "account",
				Roles: ptr.To([]string{
					"view-profile",
				}),
			},
		}

		Expect(k8sClient.Update(ctx, user)).Should(Succeed())
		Eventually(func(g Gomega) {
			updatedUser := &keycloakApi.KeycloakRealmUser{}
			err := k8sClient.Get(ctx, types.NamespacedName{Name: user.Name, Namespace: ns}, updatedUser)
			g.Expect(err).ShouldNot(HaveOccurred())
			g.Expect(updatedUser.Status.Value).Should(Equal(common.StatusOK))
		}, time.Minute, time.Second*5).Should(Succeed())

		// Verify that the roles were updated in Keycloak
		Eventually(func(g Gomega) {
			foundUser, _, err := keycloakApiClient.Users.FindUserByUsername(ctx, KeycloakRealmCR, user.Spec.Username)
			g.Expect(err).ShouldNot(HaveOccurred())
			g.Expect(foundUser).ShouldNot(BeNil())
			g.Expect(foundUser.Id).ShouldNot(BeNil())

			// Get user realm role mappings
			realmRoles, _, err := keycloakApiClient.Users.GetUserRealmRoleMappings(ctx, KeycloakRealmCR, *foundUser.Id)
			g.Expect(err).ShouldNot(HaveOccurred())

			// Check realm roles
			realmRoleNames := make([]string, 0)
			for _, role := range realmRoles {
				if role.Name != nil {
					realmRoleNames = append(realmRoleNames, *role.Name)
				}
			}
			g.Expect(realmRoleNames).Should(ContainElement("offline_access"))
			g.Expect(realmRoleNames).ShouldNot(ContainElement("uma_authorization"))

			// Check client roles for account client
			accountClients, _, err := keycloakApiClient.Clients.GetClients(ctx, KeycloakRealmCR, &keycloakapi.GetClientsParams{ClientId: ptr.To("account")})
			g.Expect(err).ShouldNot(HaveOccurred())
			g.Expect(accountClients).ShouldNot(BeEmpty())

			accountClientRoles, _, err := keycloakApiClient.Users.GetUserClientRoleMappings(ctx, KeycloakRealmCR, *foundUser.Id, *accountClients[0].Id)
			g.Expect(err).ShouldNot(HaveOccurred())

			clientRoleNames := make([]string, 0)
			for _, role := range accountClientRoles {
				if role.Name != nil {
					clientRoleNames = append(clientRoleNames, *role.Name)
				}
			}
			g.Expect(clientRoleNames).Should(ContainElement("view-profile"))
			g.Expect(clientRoleNames).ShouldNot(ContainElement("view-groups"))
		}, time.Minute, time.Second*5).Should(Succeed())
	})
	It("Should delete KeycloakRealmUser", func() {
		By("Getting KeycloakRealmUser")
		user := &keycloakApi.KeycloakRealmUser{}
		Expect(k8sClient.Get(ctx, types.NamespacedName{Namespace: ns, Name: userCR}, user)).Should(Succeed())
		By("Deleting KeycloakRealmUser")
		Expect(k8sClient.Delete(ctx, user)).Should(Succeed())
		Eventually(func(g Gomega) {
			deletedUser := &keycloakApi.KeycloakRealmUser{}
			err := k8sClient.Get(ctx, types.NamespacedName{Name: user.Name, Namespace: ns}, deletedUser)

			g.Expect(k8sErrors.IsNotFound(err)).Should(BeTrue())
		}, timeout, interval).Should(Succeed())
	})
	It("Should preserve user with annotation", func() {
		By("Creating a KeycloakRealmUser")
		user := &keycloakApi.KeycloakRealmUser{
			ObjectMeta: metav1.ObjectMeta{
				Name:      "test-keycloak-realm-user-preserve",
				Namespace: ns,
				Annotations: map[string]string{
					objectmeta.PreserveResourcesOnDeletionAnnotation: "true",
				},
			},
			Spec: keycloakApi.KeycloakRealmUserSpec{
				RealmRef: common.RealmRef{
					Kind: keycloakApi.KeycloakRealmKind,
					Name: KeycloakRealmCR,
				},
				Username:     "test-user",
				KeepResource: true,
			},
		}
		Expect(k8sClient.Create(ctx, user)).Should(Succeed())
		Eventually(func(g Gomega) {
			createdUser := &keycloakApi.KeycloakRealmUser{}
			err := k8sClient.Get(ctx, types.NamespacedName{Name: user.Name, Namespace: ns}, createdUser)
			g.Expect(err).ShouldNot(HaveOccurred())
			g.Expect(createdUser.Status.Value).Should(Equal(common.StatusOK))
		}).WithTimeout(time.Second * 20).WithPolling(time.Second).Should(Succeed())

		By("Deleting KeycloakRealmUser")
		Expect(k8sClient.Delete(ctx, user)).Should(Succeed())
		Eventually(func(g Gomega) {
			foundUser, _, err := keycloakApiClient.Users.FindUserByUsername(ctx, KeycloakRealmCR, user.Spec.Username)
			g.Expect(err).ShouldNot(HaveOccurred())
			g.Expect(foundUser).ShouldNot(BeNil())
		}, time.Minute, time.Second*5).Should(Succeed())
	})
	It("Should fail to create KeycloakRealmUser with invalid password secret", func() {
		By("Creating a KeycloakRealmUser")
		user := &keycloakApi.KeycloakRealmUser{
			ObjectMeta: metav1.ObjectMeta{
				Name:      "test-keycloak-realm-user-with-invalid-secret",
				Namespace: ns,
			},
			Spec: keycloakApi.KeycloakRealmUserSpec{
				RealmRef: common.RealmRef{
					Kind: keycloakApi.KeycloakRealmKind,
					Name: KeycloakRealmCR,
				},
				Username: "test-user-invalid-secret",
				PasswordSecret: &keycloakApi.PasswordSecret{
					Name: "invalid-secret",
					Key:  "password",
				},
			},
		}
		Expect(k8sClient.Create(ctx, user)).Should(Succeed())

		By("Waiting for KeycloakRealmUser to be processed")
		time.Sleep(time.Second * 3)

		By("Checking KeycloakRealmUser status")
		Consistently(func(g Gomega) {
			createdUser := &keycloakApi.KeycloakRealmUser{}
			err := k8sClient.Get(ctx, types.NamespacedName{Name: user.Name, Namespace: ns}, createdUser)
			g.Expect(err).ShouldNot(HaveOccurred())

			// Check Status.Value still contains error (backward compatibility)
			g.Expect(createdUser.Status.Value).Should(ContainSubstring("failed to get secret"))

			// Check PasswordSynced condition is False with correct reason
			passwordSyncedCondition := meta.FindStatusCondition(createdUser.Status.Conditions, chain.ConditionPasswordSynced)
			g.Expect(passwordSyncedCondition).ShouldNot(BeNil(), "PasswordSynced condition should be set on error")
			g.Expect(passwordSyncedCondition.Status).Should(Equal(metav1.ConditionFalse), "PasswordSynced should be False on error")
			g.Expect(passwordSyncedCondition.Reason).Should(Equal(chain.ReasonSecretNotFound), "Reason should be SecretNotFound")
			g.Expect(passwordSyncedCondition.Message).Should(ContainSubstring("Password secret"))
			g.Expect(passwordSyncedCondition.Message).Should(ContainSubstring("not found"))
			g.Expect(passwordSyncedCondition.ObservedGeneration).Should(Equal(createdUser.Generation))
		}, time.Second*3, time.Second).Should(Succeed())
	})
	It("Should fail to create KeycloakRealmUser with invalid password secret key", func() {
		By("Creating a KeycloakRealmUser")
		user := &keycloakApi.KeycloakRealmUser{
			ObjectMeta: metav1.ObjectMeta{
				Name:      "test-keycloak-realm-user-with-invalid-secret-key",
				Namespace: ns,
			},
			Spec: keycloakApi.KeycloakRealmUserSpec{
				RealmRef: common.RealmRef{
					Kind: keycloakApi.KeycloakRealmKind,
					Name: KeycloakRealmCR,
				},
				Username: "test-user-invalid-secret-key",
				PasswordSecret: &keycloakApi.PasswordSecret{
					Name: userSecretName,
					Key:  "invalid-key",
				},
			},
		}
		Expect(k8sClient.Create(ctx, user)).Should(Succeed())

		By("Waiting for KeycloakRealmUser to be processed")
		time.Sleep(time.Second * 3)

		By("Checking KeycloakRealmUser status")
		Consistently(func(g Gomega) {
			createdUser := &keycloakApi.KeycloakRealmUser{}
			err := k8sClient.Get(ctx, types.NamespacedName{Name: user.Name, Namespace: ns}, createdUser)
			g.Expect(err).ShouldNot(HaveOccurred())

			// Check Status.Value still contains error (backward compatibility)
			g.Expect(createdUser.Status.Value).Should(ContainSubstring("key invalid-key not found in secret"))

			// Check PasswordSynced condition is False with correct reason
			passwordSyncedCondition := meta.FindStatusCondition(createdUser.Status.Conditions, chain.ConditionPasswordSynced)
			g.Expect(passwordSyncedCondition).ShouldNot(BeNil(), "PasswordSynced condition should be set on error")
			g.Expect(passwordSyncedCondition.Status).Should(Equal(metav1.ConditionFalse), "PasswordSynced should be False on error")
			g.Expect(passwordSyncedCondition.Reason).Should(Equal(chain.ReasonSecretKeyMissing), "Reason should be SecretKeyMissing")
			g.Expect(passwordSyncedCondition.Message).Should(ContainSubstring("Key"))
			g.Expect(passwordSyncedCondition.Message).Should(ContainSubstring("not found"))
			g.Expect(passwordSyncedCondition.ObservedGeneration).Should(Equal(createdUser.Generation))
		}, time.Second*3, time.Second).Should(Succeed())
	})
	It("Should fail to create KeycloakRealmUser with invalid role", func() {
		By("Creating a KeycloakRealmUser")
		user := &keycloakApi.KeycloakRealmUser{
			ObjectMeta: metav1.ObjectMeta{
				Name:      "test-keycloak-realm-user-with-invalid-role",
				Namespace: ns,
			},
			Spec: keycloakApi.KeycloakRealmUserSpec{
				RealmRef: common.RealmRef{
					Kind: keycloakApi.KeycloakRealmKind,
					Name: KeycloakRealmCR,
				},
				Username: "test-user-invalid-role",
				Roles:    ptr.To([]string{"invalid-role"}),
			},
		}
		Expect(k8sClient.Create(ctx, user)).Should(Succeed())

		By("Waiting for KeycloakRealmUser to be processed")
		time.Sleep(time.Second * 3)

		By("Checking KeycloakRealmUser status")
		Consistently(func(g Gomega) {
			createdUser := &keycloakApi.KeycloakRealmUser{}
			err := k8sClient.Get(ctx, types.NamespacedName{Name: user.Name, Namespace: ns}, createdUser)
			g.Expect(err).ShouldNot(HaveOccurred())
			g.Expect(createdUser.Status.Value).Should(ContainSubstring("unable to sync user realm roles"))
		}, time.Second*3, time.Second).Should(Succeed())
	})
	It("Should delete KeycloakRealmUser if user not found", func() {
		By("Creating a KeycloakRealmUser")
		user := &keycloakApi.KeycloakRealmUser{
			ObjectMeta: metav1.ObjectMeta{
				Name:      "test-keycloak-realm-user-not-found",
				Namespace: ns,
			},
			Spec: keycloakApi.KeycloakRealmUserSpec{
				RealmRef: common.RealmRef{
					Kind: keycloakApi.KeycloakRealmKind,
					Name: KeycloakRealmCR,
				},
				Username:     "test-user-not-found",
				KeepResource: true,
			},
		}
		Expect(k8sClient.Create(ctx, user)).Should(Succeed())
		Eventually(func(g Gomega) {
			createdUser := &keycloakApi.KeycloakRealmUser{}
			err := k8sClient.Get(ctx, types.NamespacedName{Name: user.Name, Namespace: ns}, createdUser)
			g.Expect(err).ShouldNot(HaveOccurred())
			g.Expect(createdUser.Status.Value).Should(Equal(common.StatusOK))
		}).WithTimeout(time.Second * 20).WithPolling(time.Second).Should(Succeed())

		By("Manually deleting the user from Keycloak to simulate user not found scenario")
		foundUser, _, err := keycloakApiClient.Users.FindUserByUsername(ctx, KeycloakRealmCR, user.Spec.Username)
		Expect(err).ShouldNot(HaveOccurred())
		Expect(foundUser).ShouldNot(BeNil())
		Expect(foundUser.Id).ShouldNot(BeNil())

		_, err = keycloakApiClient.Users.DeleteUser(ctx, KeycloakRealmCR, *foundUser.Id)
		Expect(err).ShouldNot(HaveOccurred())

		By("Verifying user is deleted from Keycloak")
		Eventually(func(g Gomega) {
			_, _, err := keycloakApiClient.Users.FindUserByUsername(ctx, KeycloakRealmCR, user.Spec.Username)
			g.Expect(keycloakapi.IsNotFound(err)).Should(BeTrue())
		}, time.Minute, time.Second*5).Should(Succeed())

		By("Deleting KeycloakRealmUser CR - should succeed even though user doesn't exist in Keycloak")
		Expect(k8sClient.Delete(ctx, user)).Should(Succeed())
		Eventually(func(g Gomega) {
			deletedUser := &keycloakApi.KeycloakRealmUser{}
			err := k8sClient.Get(ctx, types.NamespacedName{Name: user.Name, Namespace: ns}, deletedUser)
			g.Expect(k8sErrors.IsNotFound(err)).Should(BeTrue())
		}, timeout, interval).Should(Succeed())
	})
})

// Under the default full strategy an omitted spec.roles must revoke nothing. The user is created
// outside the operator, so the default-roles-<realm> mapping under test is Keycloak's own.
var _ = Describe("KeycloakRealmUser unmanaged roles", Ordered, func() {
	const (
		crName   = "unmanaged-roles-user"
		username = "unmanaged-roles-user"
	)

	defaultRole := "default-roles-" + KeycloakRealmCR

	realmRoleNames := func() []string {
		found, _, err := keycloakApiClient.Users.FindUserByUsername(ctx, KeycloakRealmCR, username)
		Expect(err).ShouldNot(HaveOccurred())
		Expect(found).ShouldNot(BeNil())

		mappings, _, err := keycloakApiClient.Users.GetUserRealmRoleMappings(ctx, KeycloakRealmCR, *found.Id)
		Expect(err).ShouldNot(HaveOccurred())

		names := make([]string, 0, len(mappings))
		for _, r := range mappings {
			names = append(names, ptr.Deref(r.Name, ""))
		}

		return names
	}

	It("Should keep the Keycloak default role when spec.roles is omitted", func() {
		_, err := keycloakApiClient.Users.CreateUser(ctx, KeycloakRealmCR, keycloakapi.UserRepresentation{
			Username: ptr.To(username),
			Enabled:  ptr.To(true),
		})
		Expect(err).ShouldNot(HaveOccurred())
		Expect(realmRoleNames()).To(ContainElement(defaultRole), "Keycloak must seed the default role")

		Expect(k8sClient.Create(ctx, &keycloakApi.KeycloakRealmUser{
			ObjectMeta: metav1.ObjectMeta{Name: crName, Namespace: ns},
			Spec: keycloakApi.KeycloakRealmUserSpec{
				RealmRef:     common.RealmRef{Kind: keycloakApi.KeycloakRealmKind, Name: KeycloakRealmCR},
				Username:     username,
				Enabled:      ptr.To(true),
				KeepResource: true,
			},
		})).Should(Succeed())

		Eventually(func(g Gomega) {
			got := &keycloakApi.KeycloakRealmUser{}
			g.Expect(k8sClient.Get(ctx, types.NamespacedName{Name: crName, Namespace: ns}, got)).Should(Succeed())
			g.Expect(got.Status.Value).Should(Equal(common.StatusOK))
		}, timeout, interval).Should(Succeed())

		Expect(realmRoleNames()).To(ContainElement(defaultRole),
			"omitting spec.roles must not revoke the role Keycloak assigned")
	})

	It("Should remove every realm role when spec.roles is an explicit empty list", func() {
		cr := &keycloakApi.KeycloakRealmUser{}
		Expect(k8sClient.Get(ctx, types.NamespacedName{Name: crName, Namespace: ns}, cr)).Should(Succeed())
		cr.Spec.Roles = ptr.To([]string{})
		Expect(k8sClient.Update(ctx, cr)).Should(Succeed())

		Eventually(func(g Gomega) {
			g.Expect(realmRoleNames()).ShouldNot(ContainElement(defaultRole))
		}, timeout, interval).Should(Succeed())
	})
})

// The user and the membership are created outside the operator, so the membership under test is
// not the operator's to remove.
var _ = Describe("KeycloakRealmUser unmanaged groups", Ordered, func() {
	const (
		crName    = "unmanaged-groups-user"
		username  = "unmanaged-groups-user"
		groupName = "unmanaged-groups-group"
	)

	groupNames := func() []string {
		found, _, err := keycloakApiClient.Users.FindUserByUsername(ctx, KeycloakRealmCR, username)
		Expect(err).ShouldNot(HaveOccurred())
		Expect(found).ShouldNot(BeNil())

		groups, _, err := keycloakApiClient.Users.GetUserGroups(ctx, KeycloakRealmCR, *found.Id)
		Expect(err).ShouldNot(HaveOccurred())

		names := make([]string, 0, len(groups))
		for _, g := range groups {
			names = append(names, ptr.Deref(g.Name, ""))
		}

		return names
	}

	It("Should keep the Keycloak group membership when spec.groups is omitted", func() {
		_, err := keycloakApiClient.Groups.CreateGroup(ctx, KeycloakRealmCR, keycloakapi.GroupRepresentation{
			Name: ptr.To(groupName),
		})
		if err != nil && !keycloakapi.IsConflict(err) {
			Expect(err).ShouldNot(HaveOccurred())
		}

		group, _, err := keycloakApiClient.Groups.FindGroupByName(ctx, KeycloakRealmCR, groupName)
		Expect(err).ShouldNot(HaveOccurred())
		Expect(group).ShouldNot(BeNil())

		_, err = keycloakApiClient.Users.CreateUser(ctx, KeycloakRealmCR, keycloakapi.UserRepresentation{
			Username: ptr.To(username),
			Enabled:  ptr.To(true),
		})
		Expect(err).ShouldNot(HaveOccurred())

		created, _, err := keycloakApiClient.Users.FindUserByUsername(ctx, KeycloakRealmCR, username)
		Expect(err).ShouldNot(HaveOccurred())
		Expect(created).ShouldNot(BeNil())

		_, err = keycloakApiClient.Users.AddUserToGroup(ctx, KeycloakRealmCR, *created.Id, *group.Id)
		Expect(err).ShouldNot(HaveOccurred())
		Expect(groupNames()).To(ContainElement(groupName), "the membership must exist before the operator runs")

		Expect(k8sClient.Create(ctx, &keycloakApi.KeycloakRealmUser{
			ObjectMeta: metav1.ObjectMeta{Name: crName, Namespace: ns},
			Spec: keycloakApi.KeycloakRealmUserSpec{
				RealmRef:     common.RealmRef{Kind: keycloakApi.KeycloakRealmKind, Name: KeycloakRealmCR},
				Username:     username,
				Enabled:      ptr.To(true),
				KeepResource: true,
			},
		})).Should(Succeed())

		Eventually(func(g Gomega) {
			got := &keycloakApi.KeycloakRealmUser{}
			g.Expect(k8sClient.Get(ctx, types.NamespacedName{Name: crName, Namespace: ns}, got)).Should(Succeed())
			g.Expect(got.Status.Value).Should(Equal(common.StatusOK))
		}, timeout, interval).Should(Succeed())

		Expect(groupNames()).To(ContainElement(groupName),
			"omitting spec.groups must not revoke a membership the operator did not create")
	})

	It("Should remove every group membership when spec.groups is an explicit empty list", func() {
		cr := &keycloakApi.KeycloakRealmUser{}
		Expect(k8sClient.Get(ctx, types.NamespacedName{Name: crName, Namespace: ns}, cr)).Should(Succeed())
		cr.Spec.Groups = ptr.To([]string{})
		Expect(k8sClient.Update(ctx, cr)).Should(Succeed())

		Eventually(func(g Gomega) {
			g.Expect(groupNames()).ShouldNot(ContainElement(groupName))
		}, timeout, interval).Should(Succeed())
	})
})

var _ = Describe("KeycloakRealmUser attributes and the realm user profile", Ordered, func() {
	const (
		userCR          = "attrs-user"
		keepFalseUserCR = "attrs-keep-false-user"
		undeclaredKey   = "baz"
		policyErrorPart = "unmanagedAttributePolicy"
	)

	realmCR := testutils.RealmName("test-user-attrs")

	newRealm := func(name string, profile *common.UserProfileConfig) *keycloakApi.KeycloakRealm {
		return &keycloakApi.KeycloakRealm{
			ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: ns},
			Spec: keycloakApi.KeycloakRealmSpec{
				RealmName:         name,
				KeycloakRef:       common.KeycloakRef{Kind: keycloakApi.KeycloakKind, Name: KeycloakCR},
				UserProfileConfig: profile,
			},
		}
	}

	createRealm := func(realm *keycloakApi.KeycloakRealm) {
		Expect(k8sClient.Create(ctx, realm)).Should(Succeed())
		DeferCleanup(func() {
			Expect(client.IgnoreNotFound(k8sClient.Delete(ctx, realm))).Should(Succeed())
			Eventually(func() bool {
				return k8sErrors.IsNotFound(
					k8sClient.Get(ctx, types.NamespacedName{Name: realm.Name, Namespace: ns}, &keycloakApi.KeycloakRealm{}),
				)
			}, testutils.LongWait, interval).Should(BeTrue())
		})

		Eventually(func(g Gomega) {
			got := &keycloakApi.KeycloakRealm{}
			g.Expect(k8sClient.Get(ctx, types.NamespacedName{Name: realm.Name, Namespace: ns}, got)).Should(Succeed())
			g.Expect(got.Status.Available).Should(BeTrue())
		}, testutils.LongWait, interval).Should(Succeed())
	}

	createUser := func(name, realmName, username string, keepResource bool, roles *[]string, attrs map[string][]string) {
		user := &keycloakApi.KeycloakRealmUser{
			ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: ns},
			Spec: keycloakApi.KeycloakRealmUserSpec{
				RealmRef:     common.RealmRef{Kind: keycloakApi.KeycloakRealmKind, Name: realmName},
				Username:     username,
				Enabled:      ptr.To(true),
				KeepResource: keepResource,
				Roles:        roles,
				AttributesV2: attrs,
			},
		}

		Expect(k8sClient.Create(ctx, user)).Should(Succeed())
		DeferCleanup(func() {
			Expect(client.IgnoreNotFound(k8sClient.Delete(ctx, user))).Should(Succeed())
			Eventually(func() bool {
				return k8sErrors.IsNotFound(
					k8sClient.Get(ctx, types.NamespacedName{Name: name, Namespace: ns}, &keycloakApi.KeycloakRealmUser{}),
				)
			}, testutils.LongWait, interval).Should(BeTrue())
		})
	}

	statusOf := func(g Gomega, name string) string {
		got := &keycloakApi.KeycloakRealmUser{}
		g.Expect(k8sClient.Get(ctx, types.NamespacedName{Name: name, Namespace: ns}, got)).Should(Succeed())

		return got.Status.Value
	}

	storedAttributes := func(g Gomega, realmName, username string) map[string][]string {
		found, _, err := keycloakApiClient.Users.FindUserByUsername(ctx, realmName, username)
		g.Expect(err).ShouldNot(HaveOccurred())
		g.Expect(found).ShouldNot(BeNil())

		stored, _, err := keycloakApiClient.Users.GetUser(ctx, realmName, *found.Id)
		g.Expect(err).ShouldNot(HaveOccurred())

		return ptr.Deref(stored.Attributes, nil)
	}

	setPolicy := func(policy string) {
		realm := &keycloakApi.KeycloakRealm{}
		Expect(k8sClient.Get(ctx, types.NamespacedName{Name: realmCR, Namespace: ns}, realm)).Should(Succeed())

		patch := client.MergeFrom(realm.DeepCopy())
		realm.Spec.UserProfileConfig = &common.UserProfileConfig{UnmanagedAttributePolicy: policy}
		Expect(k8sClient.Patch(ctx, realm, patch)).Should(Succeed())

		Eventually(func(g Gomega) {
			profile, _, err := keycloakApiClient.Users.GetUsersProfile(ctx, realmCR)
			g.Expect(err).ShouldNot(HaveOccurred())
			g.Expect(profile.UnmanagedAttributePolicy).ShouldNot(BeNil())
			g.Expect(string(*profile.UnmanagedAttributePolicy)).Should(Equal(policy))
		}, testutils.LongWait, interval).Should(Succeed())
	}

	// A keepResource=false CR may already be deleted by a retry; nothing to nudge then.
	nudge := func(name string) {
		Eventually(func(g Gomega) {
			err := testutils.Nudge(
				ctx, k8sClient, types.NamespacedName{Name: name, Namespace: ns}, &keycloakApi.KeycloakRealmUser{},
			)
			if !k8sErrors.IsNotFound(err) {
				g.Expect(err).ShouldNot(HaveOccurred())
			}
		}, testutils.LongWait, interval).Should(Succeed())
	}

	BeforeAll(func() {
		createRealm(newRealm(realmCR, nil))

		createUser(userCR, realmCR, userCR, true, ptr.To([]string{"offline_access"}),
			map[string][]string{undeclaredKey: {"jazz", "rock"}})
		createUser(keepFalseUserCR, realmCR, keepFalseUserCR, false, nil, map[string][]string{undeclaredKey: {"jazz"}})
	})

	It("Should report attributes the realm user profile does not allow and still sync roles", func() {
		Eventually(func(g Gomega) {
			status := statusOf(g, userCR)
			g.Expect(status).Should(ContainSubstring(policyErrorPart))
			g.Expect(status).Should(ContainSubstring(`"baz"`))
			g.Expect(status).Should(ContainSubstring("KeycloakRealm " + realmCR))
		}, testutils.LongWait, interval).Should(Succeed())

		Eventually(func(g Gomega) {
			found, _, err := keycloakApiClient.Users.FindUserByUsername(ctx, realmCR, userCR)
			g.Expect(err).ShouldNot(HaveOccurred())

			roles, _, err := keycloakApiClient.Users.GetUserRealmRoleMappings(ctx, realmCR, *found.Id)
			g.Expect(err).ShouldNot(HaveOccurred())

			names := make([]string, 0, len(roles))
			for _, r := range roles {
				names = append(names, ptr.Deref(r.Name, ""))
			}

			g.Expect(names).Should(ContainElement("offline_access"))
			g.Expect(storedAttributes(g, realmCR, userCR)).ShouldNot(HaveKey(undeclaredKey))
		}, testutils.LongWait, interval).Should(Succeed())
	})

	It("Should keep a keepResource=false CR while attributes are not stored", func() {
		Eventually(func(g Gomega) {
			g.Expect(statusOf(g, keepFalseUserCR)).Should(ContainSubstring(policyErrorPart))
		}, testutils.LongWait, interval).Should(Succeed())

		Consistently(func(g Gomega) {
			g.Expect(k8sClient.Get(
				ctx, types.NamespacedName{Name: keepFalseUserCR, Namespace: ns}, &keycloakApi.KeycloakRealmUser{},
			)).Should(Succeed())
		}, time.Second*3, interval).Should(Succeed())
	})

	It("Should become OK, store the attributes and delete the keepResource=false CR once the realm allows them", func() {
		setPolicy("ADMIN_EDIT")
		nudge(userCR)
		nudge(keepFalseUserCR)

		Eventually(func(g Gomega) {
			g.Expect(statusOf(g, userCR)).Should(Equal(common.StatusOK))
			g.Expect(storedAttributes(g, realmCR, userCR)).Should(HaveKeyWithValue(undeclaredKey, ConsistOf("jazz", "rock")))
		}, testutils.LongWait, interval).Should(Succeed())

		Eventually(func() bool {
			return k8sErrors.IsNotFound(k8sClient.Get(
				ctx, types.NamespacedName{Name: keepFalseUserCR, Namespace: ns}, &keycloakApi.KeycloakRealmUser{},
			))
		}, testutils.LongWait, interval).Should(BeTrue())
	})

	It("Should report a value change Keycloak ignores under ADMIN_VIEW", func() {
		// Keycloak < 26.5 stores unmanaged attributes under ADMIN_VIEW.
		info, err := keycloakApiClient.GetServerInfo(ctx)
		Expect(err).ShouldNot(HaveOccurred())

		var major, minor int

		_, err = fmt.Sscanf(info.SystemInfo.ServerVersion, "%d.%d", &major, &minor)
		Expect(err).ShouldNot(HaveOccurred())

		if major < 26 || (major == 26 && minor < 5) {
			Skip("Keycloak < 26.5 stores unmanaged attributes under ADMIN_VIEW, server " + info.SystemInfo.ServerVersion)
		}

		setPolicy("ADMIN_VIEW")

		got := &keycloakApi.KeycloakRealmUser{}
		Expect(k8sClient.Get(ctx, types.NamespacedName{Name: userCR, Namespace: ns}, got)).Should(Succeed())

		patch := client.MergeFrom(got.DeepCopy())
		got.Spec.AttributesV2 = map[string][]string{undeclaredKey: {"changed"}}
		Expect(k8sClient.Patch(ctx, got, patch)).Should(Succeed())

		Eventually(func(g Gomega) {
			status := statusOf(g, userCR)
			g.Expect(status).Should(ContainSubstring(policyErrorPart))
			g.Expect(status).Should(ContainSubstring(`"baz"`))
		}, testutils.LongWait, interval).Should(Succeed())

		Eventually(func(g Gomega) {
			g.Expect(storedAttributes(g, realmCR, userCR)).Should(HaveKeyWithValue(undeclaredKey, ConsistOf("jazz", "rock")))
		}, testutils.LongWait, interval).Should(Succeed())
	})

	It("Should accept an attribute declared in the user profile with admin edit, without a policy", func() {
		declaredRealmCR := testutils.RealmName("test-user-attrs-declared")

		createRealm(newRealm(declaredRealmCR, &common.UserProfileConfig{
			Attributes: []common.UserProfileAttribute{
				{
					Name: "team",
					Permissions: &common.UserProfileAttributePermissions{
						Edit: []string{"admin"},
						View: []string{"admin"},
					},
				},
			},
		}))

		createUser("attrs-declared-user", declaredRealmCR, "attrs-declared-user", true, nil, map[string][]string{"team": {"blue"}})

		Eventually(func(g Gomega) {
			g.Expect(statusOf(g, "attrs-declared-user")).Should(Equal(common.StatusOK))
			g.Expect(storedAttributes(g, declaredRealmCR, "attrs-declared-user")).
				Should(HaveKeyWithValue("team", []string{"blue"}))
		}, testutils.LongWait, interval).Should(Succeed())
	})
})

var _ = Describe("KeycloakRealmUser passwordSecret source", Ordered, func() {
	var (
		realmName   = testutils.RealmName("pw-source-realm")
		secretName  = testutils.UniqueName("pw-source")
		valueA      = "Passw0rd-a"
		valueB      = "Passw0rd-b"
		adminEvents *testutils.AdminEventRecorder
	)

	getUser := func(name string) *keycloakApi.KeycloakRealmUser {
		u := &keycloakApi.KeycloakRealmUser{}
		Expect(k8sClient.Get(ctx, types.NamespacedName{Name: name, Namespace: ns}, u)).Should(Succeed())

		return u
	}

	patchUser := func(name string, mutate func(*keycloakApi.KeycloakRealmUser)) *keycloakApi.KeycloakRealmUser {
		u := getUser(name)
		base := u.DeepCopy()
		mutate(u)
		Expect(k8sClient.Patch(ctx, u, client.MergeFrom(base))).Should(Succeed())

		return u
	}

	awaitSynced := func(name string, generation int64) {
		Eventually(func(g Gomega) {
			u := getUser(name)
			c := meta.FindStatusCondition(u.Status.Conditions, chain.ConditionPasswordSynced)
			g.Expect(c).ShouldNot(BeNil())
			g.Expect(c.Status).Should(Equal(metav1.ConditionTrue))
			g.Expect(c.ObservedGeneration).Should(Equal(generation))
		}, testutils.LongWait, interval).Should(Succeed())
	}

	createUser := func(key string, temporary bool) (name, userID string) {
		name = testutils.UniqueName("pw-source-user")
		u := &keycloakApi.KeycloakRealmUser{
			ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: ns},
			Spec: keycloakApi.KeycloakRealmUserSpec{
				RealmRef:      common.RealmRef{Kind: keycloakApi.KeycloakRealmKind, Name: realmName},
				Username:      name,
				FirstName:     ptr.To("Pw"),
				LastName:      ptr.To("Source"),
				Email:         ptr.To(name + "@example.com"),
				EmailVerified: ptr.To(true),
				KeepResource:  true,
				PasswordSecret: &keycloakApi.PasswordSecret{
					Name:      secretName,
					Key:       key,
					Temporary: temporary,
				},
			},
		}
		Expect(k8sClient.Create(ctx, u)).Should(Succeed())
		DeferCleanup(func() {
			Expect(client.IgnoreNotFound(k8sClient.Delete(ctx, u))).Should(Succeed())
		})

		awaitSynced(name, 1)

		Eventually(func(g Gomega) {
			kcUser, _, err := keycloakApiClient.Users.FindUserByUsername(ctx, realmName, name)
			g.Expect(err).ShouldNot(HaveOccurred())
			g.Expect(kcUser).ShouldNot(BeNil())
			userID = ptr.Deref(kcUser.Id, "")
			g.Expect(userID).ShouldNot(BeEmpty())
		}, testutils.LongWait, interval).Should(Succeed())

		return name, userID
	}

	resetEvents := func(userID string) *testutils.AdminEventRecorder {
		return adminEvents.Scoped(userID + "/reset-password")
	}

	BeforeAll(func() {
		Expect(k8sClient.Create(ctx, &keycloakApi.KeycloakRealm{
			ObjectMeta: metav1.ObjectMeta{Name: realmName, Namespace: ns},
			Spec: keycloakApi.KeycloakRealmSpec{
				RealmName:   realmName,
				KeycloakRef: common.KeycloakRef{Kind: keycloakApi.KeycloakKind, Name: KeycloakCR},
			},
		})).Should(Succeed())
		DeferCleanup(func() {
			Expect(client.IgnoreNotFound(k8sClient.Delete(ctx, &keycloakApi.KeycloakRealm{
				ObjectMeta: metav1.ObjectMeta{Name: realmName, Namespace: ns},
			}))).Should(Succeed())
		})

		Eventually(func(g Gomega) {
			r := &keycloakApi.KeycloakRealm{}
			g.Expect(k8sClient.Get(ctx, types.NamespacedName{Name: realmName, Namespace: ns}, r)).Should(Succeed())
			g.Expect(r.Status.Available).Should(BeTrue())
		}, testutils.LongWait, interval).Should(Succeed())

		adminEvents = testutils.NewAdminEventRecorder(keycloakApiClient, realmName)
		Expect(adminEvents.Enable(ctx)).Should(Succeed())

		Expect(k8sClient.Create(ctx, &corev1.Secret{
			ObjectMeta: metav1.ObjectMeta{Name: secretName, Namespace: ns},
			Data:       map[string][]byte{"a": []byte(valueA), "b": []byte(valueB)},
		})).Should(Succeed())
	})

	It("Should write a non-temporary password when the key changes", func() {
		name, userID := createUser("a", false)
		Expect(directGrantStatus(realmName, name, valueA)).Should(Equal(http.StatusOK))

		events, err := resetEvents(userID).WritesDuring(ctx, testutils.Settle, func() {
			patchUser(name, func(u *keycloakApi.KeycloakRealmUser) { u.Spec.PasswordSecret.Key = "b" })
		})
		Expect(err).ShouldNot(HaveOccurred())
		Expect(events).Should(HaveLen(1), "recorded: %s", events.GomegaString())

		Eventually(func(g Gomega) {
			g.Expect(directGrantStatus(realmName, name, valueB)).Should(Equal(http.StatusOK))
		}, testutils.LongWait, interval).Should(Succeed())
		Expect(directGrantStatus(realmName, name, valueA)).Should(BeElementOf(http.StatusBadRequest, http.StatusUnauthorized))
	})

	It("Should refresh observedGeneration without a password write on an unrelated edit", func() {
		name, userID := createUser("a", false)

		events, err := resetEvents(userID).WritesDuring(ctx, 0, func() {
			u := patchUser(name, func(u *keycloakApi.KeycloakRealmUser) { u.Spec.Email = ptr.To("edited-" + ptr.Deref(u.Spec.Email, "")) })
			awaitSynced(name, u.Generation)
		})
		Expect(err).ShouldNot(HaveOccurred())
		Expect(events).Should(BeEmpty(), "recorded: %s", events.GomegaString())
	})

	It("Should not rewrite a temporary password after an error is fixed", func() {
		name, userID := createUser("a", true)

		patchUser(name, func(u *keycloakApi.KeycloakRealmUser) { u.Spec.PasswordSecret.Key = "missing" })
		Eventually(func(g Gomega) {
			c := meta.FindStatusCondition(getUser(name).Status.Conditions, chain.ConditionPasswordSynced)
			g.Expect(c).ShouldNot(BeNil())
			g.Expect(c.Status).Should(Equal(metav1.ConditionFalse))
			g.Expect(c.Reason).Should(Equal(chain.ReasonSecretKeyMissing))
		}, testutils.LongWait, interval).Should(Succeed())

		events, err := resetEvents(userID).WritesDuring(ctx, 0, func() {
			u := patchUser(name, func(u *keycloakApi.KeycloakRealmUser) { u.Spec.PasswordSecret.Key = "a" })
			awaitSynced(name, u.Generation)
		})
		Expect(err).ShouldNot(HaveOccurred())
		Expect(events).Should(BeEmpty(), "recorded: %s", events.GomegaString())
	})

	It("Should write a temporary password when the key changes", func() {
		name, userID := createUser("a", true)

		events, err := resetEvents(userID).WritesDuring(ctx, testutils.Settle, func() {
			patchUser(name, func(u *keycloakApi.KeycloakRealmUser) { u.Spec.PasswordSecret.Key = "b" })
		})
		Expect(err).ShouldNot(HaveOccurred())
		Expect(events).Should(HaveLen(1), "recorded: %s", events.GomegaString())

		kcUser, _, err := keycloakApiClient.Users.FindUserByUsername(ctx, realmName, name)
		Expect(err).ShouldNot(HaveOccurred())
		Expect(slices.Contains(ptr.Deref(kcUser.RequiredActions, nil), "UPDATE_PASSWORD")).Should(BeTrue())
	})

	It("Should add UPDATE_PASSWORD when the temporary flag is set", func() {
		name, userID := createUser("a", false)

		events, err := resetEvents(userID).WritesDuring(ctx, testutils.Settle, func() {
			patchUser(name, func(u *keycloakApi.KeycloakRealmUser) { u.Spec.PasswordSecret.Temporary = true })
		})
		Expect(err).ShouldNot(HaveOccurred())
		Expect(events).Should(HaveLen(1), "recorded: %s", events.GomegaString())

		kcUser, _, err := keycloakApiClient.Users.FindUserByUsername(ctx, realmName, name)
		Expect(err).ShouldNot(HaveOccurred())
		Expect(slices.Contains(ptr.Deref(kcUser.RequiredActions, nil), "UPDATE_PASSWORD")).Should(BeTrue())
	})
})
