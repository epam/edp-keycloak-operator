package keycloakrealmuser

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	apiequality "k8s.io/apimachinery/pkg/api/equality"
	k8sErrors "k8s.io/apimachinery/pkg/api/errors"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/builder"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/event"
	"sigs.k8s.io/controller-runtime/pkg/predicate"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	"github.com/epam/edp-keycloak-operator/api/common"
	keycloakApi "github.com/epam/edp-keycloak-operator/api/v1"
	"github.com/epam/edp-keycloak-operator/internal/controller/helper"
	"github.com/epam/edp-keycloak-operator/internal/controller/keycloakrealmuser/chain"
	"github.com/epam/edp-keycloak-operator/pkg/client/keycloakapi"
)

const (
	finalizerName = "keycloak.realmuser.operator.finalizer.name"

	verifyEmailAction    = "VERIFY_EMAIL"
	updatePasswordAction = "UPDATE_PASSWORD"

	// userActionsRequeuePeriod is how often the operator reads a user with open actions from Keycloak.
	userActionsRequeuePeriod = 5 * time.Minute
)

type Helper interface {
	TryRemoveFinalizer(ctx context.Context, obj client.Object, finalizer string) error
	SetRealmOwnerRef(ctx context.Context, object helper.ObjectWithRealmRef) error
	CreateKeycloakClientFromRealmRef(ctx context.Context, object helper.ObjectWithRealmRef) (*keycloakapi.KeycloakClient, string, error)
}

type Reconcile struct {
	client client.Client
	helper Helper
}

func NewReconcile(k8sClient client.Client, controllerHelper Helper) *Reconcile {
	return &Reconcile{
		client: k8sClient,
		helper: controllerHelper,
	}
}

func (r *Reconcile) SetupWithManager(mgr ctrl.Manager) error {
	pred := predicate.Funcs{
		DeleteFunc: func(deleteEvent event.DeleteEvent) bool {
			return false
		},
	}

	err := ctrl.NewControllerManagedBy(mgr).
		For(&keycloakApi.KeycloakRealmUser{}, builder.WithPredicates(pred)).
		Complete(r)
	if err != nil {
		return fmt.Errorf("failed to setup KeycloakRealmUser controller: %w", err)
	}

	return nil
}

// +kubebuilder:rbac:groups=v1.edp.epam.com,namespace=placeholder,resources=keycloakrealmusers,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=v1.edp.epam.com,namespace=placeholder,resources=keycloakrealmusers/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=v1.edp.epam.com,namespace=placeholder,resources=keycloakrealmusers/finalizers,verbs=update

// Reconcile is a loop for reconciling KeycloakRealmUser object.
func (r *Reconcile) Reconcile(ctx context.Context, request reconcile.Request) (ctrl.Result, error) {
	log := ctrl.LoggerFrom(ctx)
	log.Info("Reconciling KeycloakRealmUser")

	var instance keycloakApi.KeycloakRealmUser
	if err := r.client.Get(ctx, request.NamespacedName, &instance); err != nil {
		if k8sErrors.IsNotFound(err) {
			return ctrl.Result{}, nil
		}

		return ctrl.Result{}, fmt.Errorf("unable to get keycloak realm user from k8s: %w", err)
	}

	oldStatus := *instance.Status.DeepCopy()

	if updated, err := r.applyDefaults(ctx, &instance); err != nil {
		log.Error(err, "An error has occurred while applying KeycloakRealmUser defaults")

		instance.Status.Value = err.Error()

		if statusErr := r.updateKeycloakRealmUserStatus(ctx, &instance, oldStatus); statusErr != nil {
			return ctrl.Result{}, statusErr
		}

		return reconcile.Result{}, err
	} else if updated {
		return reconcile.Result{}, nil
	}

	if err := r.tryReconcile(ctx, &instance); err != nil {
		log.Error(err, "An error has occurred while handling KeycloakRealmUser")

		if errors.Is(err, helper.ErrKeycloakIsNotAvailable) {
			return helper.RequeueOnKeycloakNotAvailable, nil
		}

		instance.Status.Value = err.Error()

		if statusErr := r.updateKeycloakRealmUserStatus(ctx, &instance, oldStatus); statusErr != nil {
			return ctrl.Result{}, statusErr
		}

		return ctrl.Result{}, err
	}

	instance.Status.Value = common.StatusOK
	if statusErr := r.updateKeycloakRealmUserStatus(ctx, &instance, oldStatus); statusErr != nil {
		return ctrl.Result{}, statusErr
	}

	log.Info("Reconciling KeycloakRealmUser done")

	if awaitsUserActions(&instance) {
		return ctrl.Result{RequeueAfter: userActionsRequeuePeriod}, nil
	}

	return ctrl.Result{}, nil
}

// awaitsUserActions tells whether the user has open actions: the actions of the sent actions e-mail, or
// required actions stored on the user, such as UPDATE_PASSWORD after a temporary password.
func awaitsUserActions(user *keycloakApi.KeycloakRealmUser) bool {
	return awaitsEmailActions(user) || len(user.Status.RequiredActions) > 0
}

// awaitsEmailActions tells whether the user has not yet completed an action of the sent actions e-mail.
// Keycloak keeps these actions in the link of the e-mail and not on the user, so the operator recognises
// VERIFY_EMAIL by the verified e-mail address and UPDATE_PASSWORD by the password credential.
func awaitsEmailActions(user *keycloakApi.KeycloakRealmUser) bool {
	request := user.Spec.ActionsEmail
	if request == nil || user.Status.ActionsEmail == nil || user.Status.ActionsEmail.RequestID != request.RequestID {
		return false
	}

	for _, action := range request.Actions {
		switch {
		case slices.Contains(user.Status.RequiredActions, action):
			return true
		case action == verifyEmailAction && !user.Status.EmailVerified:
			return true
		case action == updatePasswordAction && !user.Status.HasPassword:
			return true
		}
	}

	return false
}

func (r *Reconcile) applyDefaults(ctx context.Context, instance *keycloakApi.KeycloakRealmUser) (bool, error) {
	updated := false

	if migrate := r.migrateAttributes(instance); migrate {
		updated = true
	}

	if migrate := migratePasswordSecret(instance); migrate {
		ctrl.LoggerFrom(ctx).Info("Removing empty passwordSecret")

		updated = true
	}

	if updated {
		if err := r.client.Update(ctx, instance); err != nil {
			return false, fmt.Errorf("failed to update KeycloakRealmUser default values: %w", err)
		}

		return true, nil
	}

	return updated, nil
}

func (r *Reconcile) tryReconcile(ctx context.Context, instance *keycloakApi.KeycloakRealmUser) error {
	err := r.helper.SetRealmOwnerRef(ctx, instance)
	if err != nil {
		return fmt.Errorf("unable to set realm owner ref: %w", err)
	}

	kClient, realmName, err := r.helper.CreateKeycloakClientFromRealmRef(ctx, instance)
	if err != nil {
		// if the realm is already deleted try to delete finalizer
		if errors.Is(err, helper.ErrKeycloakRealmNotFound) {
			if removeErr := r.helper.TryRemoveFinalizer(ctx, instance, finalizerName); removeErr != nil {
				return fmt.Errorf("unable to remove finalizer: %w", removeErr)
			}

			return nil
		}

		return fmt.Errorf("unable to create keycloak v2 client from ref: %w", err)
	}

	if instance.Spec.KeepResource {
		if instance.GetDeletionTimestamp() != nil {
			if controllerutil.ContainsFinalizer(instance, finalizerName) {
				if err := chain.NewRemoveUser(kClient).ServeRequest(ctx, instance, realmName); err != nil {
					return fmt.Errorf("failed to remove user: %w", err)
				}

				original := instance.DeepCopy()
				controllerutil.RemoveFinalizer(instance, finalizerName)

				if err := helper.PatchObject(ctx, r.client, original, instance); err != nil {
					return fmt.Errorf("failed to remove finalizer: %w", err)
				}
			}

			return nil
		}

		original := instance.DeepCopy()
		if controllerutil.AddFinalizer(instance, finalizerName) {
			if err := helper.PatchObject(ctx, r.client, original, instance); err != nil {
				return fmt.Errorf("failed to add finalizer: %w", err)
			}
		}
	}

	if err := chain.MakeChain(r.client, kClient).Serve(ctx, instance, realmName); err != nil {
		return fmt.Errorf("error during realm user chain: %w", err)
	}

	return nil
}

func (r *Reconcile) updateKeycloakRealmUserStatus(
	ctx context.Context,
	user *keycloakApi.KeycloakRealmUser,
	oldStatus keycloakApi.KeycloakRealmUserStatus,
) error {
	if apiequality.Semantic.DeepEqual(user.Status, oldStatus) {
		return nil
	}

	if err := r.client.Status().Update(ctx, user); err != nil {
		return fmt.Errorf("failed to update KeycloakRealmUser status: %w", err)
	}

	return nil
}

// migratePasswordSecret removes passwordSecret when name and key are empty and temporary is false.
func migratePasswordSecret(user *keycloakApi.KeycloakRealmUser) bool {
	ps := user.Spec.PasswordSecret
	if ps == nil || ps.Name != "" || ps.Key != "" || ps.Temporary {
		return false
	}

	user.Spec.PasswordSecret = nil

	return true
}

// migrateAttributes migrates Attributes to AttributesV2 format.
// This function converts the old string-based attributes to the new []string format.
// It only performs migration if AttributesV2 is empty and Attributes is not empty.
func (r *Reconcile) migrateAttributes(keycloakRealmUser *keycloakApi.KeycloakRealmUser) bool {
	// Only migrate if AttributesV2 is empty and Attributes is not empty
	if len(keycloakRealmUser.Spec.AttributesV2) == 0 && len(keycloakRealmUser.Spec.Attributes) > 0 {
		keycloakRealmUser.Spec.AttributesV2 = make(map[string][]string, len(keycloakRealmUser.Spec.Attributes))

		// Convert string bases attributes to []string
		for attr, value := range keycloakRealmUser.Spec.Attributes {
			keycloakRealmUser.Spec.AttributesV2[attr] = []string{value}
		}

		// Keep the original Attributes field for backward compatibility
		// keycloakRealmUser.Spec.Attributes remains unchanged

		return true
	}

	return false
}
