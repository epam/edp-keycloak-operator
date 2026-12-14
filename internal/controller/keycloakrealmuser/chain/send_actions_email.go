package chain

import (
	"context"
	"fmt"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	ctrl "sigs.k8s.io/controller-runtime"

	keycloakApi "github.com/epam/edp-keycloak-operator/api/v1"
	"github.com/epam/edp-keycloak-operator/pkg/client/keycloakapi"
)

const actionsEmailSentMessage = "Keycloak accepted the e-mail"

// SendActionsEmail sends the Keycloak e-mail "execute actions" once per spec.actionsEmail.requestId.
type SendActionsEmail struct {
	kClient *keycloakapi.KeycloakClient
	now     func() metav1.Time
}

func NewSendActionsEmail(kClient *keycloakapi.KeycloakClient) *SendActionsEmail {
	return &SendActionsEmail{kClient: kClient, now: metav1.Now}
}

func (h *SendActionsEmail) Serve(
	ctx context.Context,
	user *keycloakApi.KeycloakRealmUser,
	realmName string,
	userCtx *UserContext,
) error {
	request := user.Spec.ActionsEmail
	if request == nil {
		return nil
	}

	if user.Status.ActionsEmail != nil && user.Status.ActionsEmail.RequestID == request.RequestID {
		return nil
	}

	log := ctrl.LoggerFrom(ctx).WithValues("requestId", request.RequestID, "actions", request.Actions)
	log.Info("Sending actions e-mail")

	if user.Status.ActionsEmail == nil {
		user.Status.ActionsEmail = &keycloakApi.ActionsEmailStatus{}
	}

	if _, err := h.kClient.Users.ExecuteActionsEmail(
		ctx,
		realmName,
		userCtx.UserID,
		request.Actions,
		actionsEmailParams(request),
	); err != nil {
		// Keep the requestId of the last sent e-mail, so the status shows that the current request failed.
		user.Status.ActionsEmail.Message = fmt.Sprintf("unable to send actions e-mail for request %q: %s", request.RequestID, err)

		return fmt.Errorf("unable to send actions e-mail for request %q: %w", request.RequestID, err)
	}

	sentAt := h.now()
	user.Status.ActionsEmail.RequestID = request.RequestID
	user.Status.ActionsEmail.SentAt = &sentAt
	user.Status.ActionsEmail.Message = actionsEmailSentMessage

	log.Info("Actions e-mail sent")

	return nil
}

func actionsEmailParams(request *keycloakApi.ActionsEmail) *keycloakapi.ExecuteActionsEmailParams {
	params := &keycloakapi.ExecuteActionsEmailParams{Lifespan: request.Lifespan}

	if request.ClientID != "" {
		params.ClientId = &request.ClientID
	}

	if request.RedirectURI != "" {
		params.RedirectUri = &request.RedirectURI
	}

	return params
}
