package chain

import (
	"context"
	"fmt"
	"maps"
	"strconv"
	"strings"

	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/epam/edp-keycloak-operator/api/common"
	keycloakApi "github.com/epam/edp-keycloak-operator/api/v1"
	"github.com/epam/edp-keycloak-operator/internal/controller/helper"
	"github.com/epam/edp-keycloak-operator/internal/controller/keycloakrealm/chain/handler"
	"github.com/epam/edp-keycloak-operator/pkg/client/keycloakapi"
	"github.com/epam/edp-keycloak-operator/pkg/destination"
	"github.com/epam/edp-keycloak-operator/pkg/maputil"
	"github.com/epam/edp-keycloak-operator/pkg/secretref"
)

type ConfigureEmail struct {
	next   handler.RealmHandler
	client client.Client
	guard  *destination.Guard
}

func (s ConfigureEmail) ServeRequest(ctx context.Context, realm *keycloakApi.KeycloakRealm, kClient *keycloakapi.KeycloakClient) error {
	if realm.Spec.Smtp == nil {
		return nextServeOrNil(ctx, s.next, realm, kClient)
	}

	l := ctrl.LoggerFrom(ctx)
	l.Info("Configuring email for realm")

	newHash, err := ConfigureRealmEmail(ctx, RealmEmailParams{
		RealmName:        realm.Spec.RealmName,
		EmailSpec:        realm.Spec.Smtp,
		SecretsNamespace: realm.Namespace,
		RealmClient:      kClient.Realms,
		K8sClient:        s.client,
		StoredHash:       realm.Status.ConfigSecretsHash,
		ForceWrite:       helper.SpecChanged(realm.Generation, realm.Status.ObservedGeneration),
		Guard:            s.guard,
	})
	if err != nil {
		return err
	}

	realm.Status.ConfigSecretsHash = newHash

	l.Info("Email has been configured")

	return nextServeOrNil(ctx, s.next, realm, kClient)
}

// RealmEmailParams carries the inputs of ConfigureRealmEmail.
type RealmEmailParams struct {
	RealmName        string
	EmailSpec        *common.SMTP
	SecretsNamespace string
	RealmClient      keycloakapi.RealmClient
	K8sClient        client.Client
	StoredHash       string
	ForceWrite       bool
	Guard            *destination.Guard
}

// ConfigureRealmEmail applies EmailSpec to the realm's SMTP server config and returns the
// resolved-secret hash. GetRealm always runs to obtain the comparison baseline; the UpdateRealm
// write is skipped when ForceWrite is false, StoredHash matches the newly resolved hash, and
// the fetched SMTP config already matches spec.
func ConfigureRealmEmail(ctx context.Context, p RealmEmailParams) (string, error) {
	if p.EmailSpec == nil {
		return "", nil
	}

	host, hostVersion, err := resolveSMTPHost(ctx, &p.EmailSpec.Connection, p.SecretsNamespace, p.K8sClient)
	if err != nil {
		return "", err
	}

	// Keycloak, not the operator, dials this host, and it carries the SMTP password.
	// Checked before the password Secret is resolved below.
	if err = p.Guard.RequireHost(ctx, smtpHostField(&p.EmailSpec.Connection), host); err != nil {
		return "", err
	}

	current, _, err := p.RealmClient.GetRealm(ctx, p.RealmName)
	if err != nil {
		return "", fmt.Errorf("unable to get realm %v: %w", p.RealmName, err)
	}

	if current == nil {
		return "", fmt.Errorf("unable to get realm %v: %w", p.RealmName, keycloakapi.ErrNilRealmRepresentation)
	}

	emailMap, versions, err := convertEmailSpecToMap(ctx, p.EmailSpec, host, p.SecretsNamespace, p.K8sClient)
	if err != nil {
		return "", err
	}

	// Changing a referenced ConfigMap or Secret bumps no CR generation; the hash of the
	// version tokens forces the write instead.
	if hostVersion != "" {
		versions["host"] = hostVersion
	}

	newHash := secretref.ValuesHashSingle(versions)

	if !p.ForceWrite && p.StoredHash == newHash && smtpMatchesSpec(current.SmtpServer, emailMap) {
		return newHash, nil
	}

	current.SmtpServer = &emailMap

	if _, err = p.RealmClient.UpdateRealm(ctx, p.RealmName, *current); err != nil {
		return "", fmt.Errorf("unable to update realm %v: %w", p.RealmName, err)
	}

	return newHash, nil
}

// smtpMatchesSpec reports whether the fetched SMTP config already matches the desired one.
// The "password" value is excluded from the comparison since Keycloak masks it on GET; key
// sets must match exactly so keys removed from the spec still trigger a write.
func smtpMatchesSpec(existing *map[string]string, desired map[string]string) bool {
	if existing == nil || len(*existing) != len(desired) {
		return false
	}

	_, existingHasPassword := (*existing)["password"]
	_, desiredHasPassword := desired["password"]

	if existingHasPassword != desiredHasPassword {
		return false
	}

	want := maps.Clone(desired)
	delete(want, "password")

	return maputil.ContainsSubset(*existing, want)
}

func smtpHostField(conn *common.EmailConnection) string {
	if conn.HostRef != nil {
		return "spec.smtp.connection.hostRef"
	}

	return "spec.smtp.connection.host"
}

// resolveSMTPHost returns the SMTP host from host or hostRef, and the version token of the
// referenced object ("" for a literal host).
func resolveSMTPHost(
	ctx context.Context,
	conn *common.EmailConnection,
	secretsNamespace string,
	k8sClient client.Client,
) (string, string, error) {
	if conn.HostRef == nil {
		return conn.Host, "", nil
	}

	return resolveRequiredSourceRef(ctx, "spec.smtp.connection.hostRef", conn.HostRef, secretsNamespace, k8sClient)
}

// resolveRequiredSourceRef reads a referenced value and fails when the key is missing or empty,
// so a half-provisioned Secret does not write an empty value into the realm.
func resolveRequiredSourceRef(
	ctx context.Context,
	field string,
	ref *common.SourceRef,
	secretsNamespace string,
	k8sClient client.Client,
) (string, string, error) {
	value, version, err := secretref.GetValueAndVersionFromSourceRef(ctx, ref, secretsNamespace, k8sClient)
	if err != nil {
		return "", "", fmt.Errorf("unable to get %s: %w", field, err)
	}

	value = strings.TrimSpace(value)
	if value == "" {
		return "", "", fmt.Errorf("%s resolves to an empty value", field)
	}

	return value, version, nil
}

// convertEmailSpecToMap resolves emailSpec into the realm SMTP config map. host is the value
// returned by resolveSMTPHost. The second return holds the version tokens of the referenced
// objects, keyed by setting: "password" whenever authentication is set, "port" and "from" when
// they come from a reference.
func convertEmailSpecToMap(
	ctx context.Context,
	emailSpec *common.SMTP,
	host string,
	secretsNamespace string,
	k8sClient client.Client,
) (map[string]string, map[string]string, error) {
	versions := map[string]string{}

	from := emailSpec.Template.From

	if emailSpec.Template.FromRef != nil {
		value, version, err := resolveRequiredSourceRef(
			ctx, "spec.smtp.template.fromRef", emailSpec.Template.FromRef, secretsNamespace, k8sClient)
		if err != nil {
			return nil, nil, err
		}

		from = value
		versions["from"] = version
	}

	emailMap := make(map[string]string)
	emailMap["from"] = from
	emailMap["fromDisplayName"] = emailSpec.Template.FromDisplayName
	emailMap["replyTo"] = emailSpec.Template.ReplyTo
	emailMap["replyToDisplayName"] = emailSpec.Template.ReplyToDisplayName
	emailMap["envelopeFrom"] = emailSpec.Template.EnvelopeFrom
	emailMap["host"] = host

	// Keycloak picks 25 or 465 by SSL mode when port is absent.
	switch {
	case emailSpec.Connection.PortRef != nil:
		value, version, err := resolveRequiredSourceRef(
			ctx, "spec.smtp.connection.portRef", emailSpec.Connection.PortRef, secretsNamespace, k8sClient)
		if err != nil {
			return nil, nil, err
		}

		port, err := strconv.Atoi(value)
		if err != nil || port < 1 || port > 65535 {
			return nil, nil, fmt.Errorf("spec.smtp.connection.portRef must resolve to a port from 1 to 65535, got %q", value)
		}

		emailMap["port"] = strconv.Itoa(port)
		versions["port"] = version
	case emailSpec.Connection.Port != nil:
		emailMap["port"] = strconv.Itoa(*emailSpec.Connection.Port)
	}

	emailMap["ssl"] = strconv.FormatBool(emailSpec.Connection.EnableSSL)
	emailMap["starttls"] = strconv.FormatBool(emailSpec.Connection.EnableStartTLS)
	emailMap["auth"] = strconv.FormatBool(emailSpec.Connection.Authentication != nil)

	if emailSpec.Connection.Authentication != nil {
		username, err := secretref.GetValueFromSourceRefOrVal(
			ctx,
			&emailSpec.Connection.Authentication.Username,
			secretsNamespace,
			k8sClient,
		)
		if err != nil {
			return nil, nil, fmt.Errorf("unable to get username: %w", err)
		}

		emailMap["user"] = username

		password, version, err := secretref.GetValueAndVersionFromSourceRef(
			ctx,
			&emailSpec.Connection.Authentication.Password,
			secretsNamespace,
			k8sClient,
		)
		if err != nil {
			return nil, nil, fmt.Errorf("unable to get password: %w", err)
		}

		emailMap["password"] = password
		versions["password"] = version
	}

	return emailMap, versions, nil
}
