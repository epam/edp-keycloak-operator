package keycloakclient

import (
	"context"
	"errors"
	"fmt"
	"time"

	k8sErrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/builder"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/predicate"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	keycloakApi "github.com/epam/edp-keycloak-operator/api/v1"
	"github.com/epam/edp-keycloak-operator/internal/controller/helper"
	"github.com/epam/edp-keycloak-operator/internal/controller/keycloakclient/chain"
	"github.com/epam/edp-keycloak-operator/pkg/client/keycloakapi"
	"github.com/epam/edp-keycloak-operator/pkg/objectmeta"
	"github.com/epam/edp-keycloak-operator/pkg/secretref"
)

type Helper interface {
	SetFailureCount(fc helper.FailureCountable) time.Duration
	SetRealmOwnerRef(ctx context.Context, object helper.ObjectWithRealmRef) error
	CreateKeycloakClientFromRealmRef(ctx context.Context, object helper.ObjectWithRealmRef) (*keycloakapi.KeycloakClient, string, error)
}

const keyCloakClientOperatorFinalizerName = "keycloak.client.operator.finalizer.name"

func NewReconcileKeycloakClient(
	k8sClient client.Client,
	controllerHelper Helper,
	secretRef *secretref.SecretRef,
) *ReconcileKeycloakClient {
	return &ReconcileKeycloakClient{
		client:    k8sClient,
		helper:    controllerHelper,
		secretRef: secretRef,
	}
}

// ReconcileKeycloakClient reconciles a KeycloakClient object.
type ReconcileKeycloakClient struct {
	client                  client.Client
	helper                  Helper
	secretRef               *secretref.SecretRef
	successReconcileTimeout time.Duration
}

func (r *ReconcileKeycloakClient) SetupWithManager(mgr ctrl.Manager, successReconcileTimeout time.Duration) error {
	r.successReconcileTimeout = successReconcileTimeout

	pred := predicate.Funcs{
		UpdateFunc: helper.IsFailuresUpdated,
	}

	err := ctrl.NewControllerManagedBy(mgr).
		For(&keycloakApi.KeycloakClient{}, builder.WithPredicates(pred)).
		Complete(r)
	if err != nil {
		return fmt.Errorf("failed to setup KeycloakClient controller: %w", err)
	}

	return nil
}

// +kubebuilder:rbac:groups=v1.edp.epam.com,namespace=placeholder,resources=keycloakclients,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=v1.edp.epam.com,namespace=placeholder,resources=keycloakclients/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=v1.edp.epam.com,namespace=placeholder,resources=keycloakclients/finalizers,verbs=update
// +kubebuilder:rbac:groups="",namespace=placeholder,resources=secrets,verbs=get;create

// Reconcile is a loop for reconciling KeycloakClient object.
func (r *ReconcileKeycloakClient) Reconcile(ctx context.Context, request reconcile.Request) (result reconcile.Result, resultErr error) {
	log := ctrl.LoggerFrom(ctx)
	log.Info("Reconciling KeycloakClient")

	instance := &keycloakApi.KeycloakClient{}
	if err := r.client.Get(ctx, request.NamespacedName, instance); err != nil {
		if k8sErrors.IsNotFound(err) {
			return reconcile.Result{}, nil
		}

		return reconcile.Result{}, fmt.Errorf("failed to get KeycloakClient: %w", err)
	}

	mode, err := objectmeta.GetMode(instance)
	if err != nil {
		return r.handleError(ctx, instance, err)
	}

	if mode == objectmeta.ModePaused {
		return r.handlePaused(ctx, instance)
	}

	kClient, realmName, stop, err := r.initializeReconciliation(ctx, instance)
	if err != nil {
		return r.handleError(ctx, instance, err)
	}

	if stop {
		return reconcile.Result{}, nil
	}

	if instance.GetDeletionTimestamp() != nil {
		if err := r.handleDeletion(ctx, instance, kClient, realmName); err != nil {
			return r.handleError(ctx, instance, err)
		}

		return reconcile.Result{}, nil
	}

	return r.handleReconciliation(ctx, instance, kClient, realmName)
}

// initializeReconciliation returns stop=true when the finalizer was removed because the realm is gone.
func (r *ReconcileKeycloakClient) initializeReconciliation(ctx context.Context, instance *keycloakApi.KeycloakClient) (*keycloakapi.KeycloakClient, string, bool, error) {
	if err := r.helper.SetRealmOwnerRef(ctx, instance); err != nil {
		return nil, "", false, fmt.Errorf("unable to set realm owner ref: %w", err)
	}

	kClient, realmName, err := r.helper.CreateKeycloakClientFromRealmRef(ctx, instance)
	if err != nil {
		if errors.Is(err, helper.ErrKeycloakRealmNotFound) && instance.GetDeletionTimestamp() != nil {
			stop, removeErr := helper.RemoveFinalizersOnRealmNotFound(ctx, r.client, instance, keyCloakClientOperatorFinalizerName)
			if removeErr != nil {
				return nil, "", false, removeErr
			}

			if stop {
				return nil, "", true, nil
			}
		}

		return nil, "", false, fmt.Errorf("unable to create keycloak client from realm ref: %w", err)
	}

	return kClient, realmName, false, nil
}

// handleError records err in status and requeues with the failure-count backoff.
// ErrKeycloakIsNotAvailable requeues without a status write.
func (r *ReconcileKeycloakClient) handleError(ctx context.Context, instance *keycloakApi.KeycloakClient, err error) (reconcile.Result, error) {
	if errors.Is(err, helper.ErrKeycloakIsNotAvailable) {
		return ctrl.Result{RequeueAfter: helper.RequeueOnKeycloakNotAvailablePeriod}, nil
	}

	meta.SetStatusCondition(&instance.Status.Conditions, metav1.Condition{
		Type:               chain.ConditionReady,
		Status:             metav1.ConditionFalse,
		Reason:             chain.ReasonKeycloakAPIError,
		Message:            fmt.Sprintf("Reconciliation failed: %s", err.Error()),
		ObservedGeneration: instance.Generation,
	})

	instance.Status.Value = err.Error()
	requeueAfter := r.helper.SetFailureCount(instance)

	ctrl.LoggerFrom(ctx).Error(err, "an error has occurred while handling keycloak client", "name", instance.Name, "requeueAfter", requeueAfter)

	if statusErr := r.client.Status().Update(ctx, instance); statusErr != nil {
		return reconcile.Result{}, fmt.Errorf("unable to update status: %w", statusErr)
	}

	return reconcile.Result{RequeueAfter: requeueAfter}, nil
}

// handlePaused makes no Keycloak call. On deletion it only removes the finalizer.
func (r *ReconcileKeycloakClient) handlePaused(ctx context.Context, instance *keycloakApi.KeycloakClient) (reconcile.Result, error) {
	ctrl.LoggerFrom(ctx).Info("Mode is paused, leaving the Keycloak client alone")

	if instance.GetDeletionTimestamp() == nil || !controllerutil.ContainsFinalizer(instance, keyCloakClientOperatorFinalizerName) {
		return reconcile.Result{}, nil
	}

	original := instance.DeepCopy()
	controllerutil.RemoveFinalizer(instance, keyCloakClientOperatorFinalizerName)

	if err := helper.PatchObject(ctx, r.client, original, instance); err != nil {
		return reconcile.Result{}, fmt.Errorf("failed to remove finalizer of paused keycloak client: %w", err)
	}

	return reconcile.Result{}, nil
}

func (r *ReconcileKeycloakClient) handleDeletion(ctx context.Context, instance *keycloakApi.KeycloakClient, kClient *keycloakapi.KeycloakClient, realmName string) error {
	if controllerutil.ContainsFinalizer(instance, keyCloakClientOperatorFinalizerName) {
		if err := chain.NewRemoveClient(kClient).Serve(ctx, instance, realmName); err != nil {
			return fmt.Errorf("failed to remove keycloak client: %w", err)
		}

		original := instance.DeepCopy()
		controllerutil.RemoveFinalizer(instance, keyCloakClientOperatorFinalizerName)

		if err := helper.PatchObject(ctx, r.client, original, instance); err != nil {
			return fmt.Errorf("failed to update keycloak client after finalizer removal: %w", err)
		}
	}

	return nil
}

func (r *ReconcileKeycloakClient) handleReconciliation(ctx context.Context, instance *keycloakApi.KeycloakClient, kClient *keycloakapi.KeycloakClient, realmName string) (reconcile.Result, error) {
	original := instance.DeepCopy()
	if controllerutil.AddFinalizer(instance, keyCloakClientOperatorFinalizerName) {
		if err := helper.PatchObject(ctx, r.client, original, instance); err != nil {
			return r.handleError(ctx, instance, fmt.Errorf("failed to add finalizer to keycloak client: %w", err))
		}
	}

	if err := chain.MakeChain(kClient, r.client, r.secretRef).Serve(ctx, instance, realmName); err != nil {
		return r.handleError(ctx, instance, err)
	}

	meta.SetStatusCondition(&instance.Status.Conditions, metav1.Condition{
		Type:               chain.ConditionReady,
		Status:             metav1.ConditionTrue,
		Reason:             chain.ReasonReconciliationSucceeded,
		Message:            "KeycloakClient reconciliation completed successfully",
		ObservedGeneration: instance.Generation,
	})

	instance.Status.ObservedGeneration = instance.Generation

	helper.SetSuccessStatus(instance)

	if err := r.client.Status().Update(ctx, instance); err != nil {
		return reconcile.Result{}, fmt.Errorf("unable to update status: %w", err)
	}

	return reconcile.Result{RequeueAfter: r.successReconcileTimeout}, nil
}
