# API Reference

Packages:

- [v1.edp.epam.com/v1alpha1](#v1edpepamcomv1alpha1)
- [v1.edp.epam.com/v1](#v1edpepamcomv1)

# v1.edp.epam.com/v1alpha1

Resource Types:

- [ClusterKeycloakRealm](#clusterkeycloakrealm)

- [ClusterKeycloak](#clusterkeycloak)

- [KeycloakOrganization](#keycloakorganization)




## ClusterKeycloakRealm
<sup><sup>[↩ Parent](#v1edpepamcomv1alpha1 )</sup></sup>






ClusterKeycloakRealm is the Schema for the clusterkeycloakrealms API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
      <td><b>apiVersion</b></td>
      <td>string</td>
      <td>v1.edp.epam.com/v1alpha1</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b>kind</b></td>
      <td>string</td>
      <td>ClusterKeycloakRealm</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b><a href="https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.27/#objectmeta-v1-meta">metadata</a></b></td>
      <td>object</td>
      <td>Refer to the Kubernetes API documentation for the fields of the `metadata` field.</td>
      <td>true</td>
      </tr><tr>
        <td><b><a href="#clusterkeycloakrealmspec">spec</a></b></td>
        <td>object</td>
        <td>
          ClusterKeycloakRealmSpec defines the desired state of ClusterKeycloakRealm.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#clusterkeycloakrealmstatus">status</a></b></td>
        <td>object</td>
        <td>
          ClusterKeycloakRealmStatus defines the observed state of ClusterKeycloakRealm.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### ClusterKeycloakRealm.spec
<sup><sup>[↩ Parent](#clusterkeycloakrealm)</sup></sup>



ClusterKeycloakRealmSpec defines the desired state of ClusterKeycloakRealm.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>clusterKeycloakRef</b></td>
        <td>string</td>
        <td>
          ClusterKeycloakRef is a name of the ClusterKeycloak instance that owns the realm.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>realmName</b></td>
        <td>string</td>
        <td>
          RealmName specifies the name of the realm.
The master realm is never deleted from Keycloak; removing its custom resource only stops managing it.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>allowedNamespaces</b></td>
        <td>[]string</td>
        <td>
          AllowedNamespaces lists the namespaces whose resources may reference this ClusterKeycloakRealm in spec.realmRef.
Unset: the operator namespace only. Empty: no namespace. ["*"]: every namespace.
Other entries are exact namespace names; "*" is valid only as the sole entry.
The allowedNamespaces of the ClusterKeycloak is not checked for these references.<br/>
          <br/>
            <i>Validations</i>:<li>!self.exists(e, e == '*') || size(self) == 1: "*" must be the only entry</li>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#clusterkeycloakrealmspecauthenticationflows">authenticationFlows</a></b></td>
        <td>object</td>
        <td>
          AuthenticationFlow is the configuration for authentication flows in the realm.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>browserSecurityHeaders</b></td>
        <td>map[string]string</td>
        <td>
          BrowserSecurityHeaders is a map of security headers to apply to HTTP responses from the realm's browser clients.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#clusterkeycloakrealmspecbruteforcedetection">bruteForceDetection</a></b></td>
        <td>object</td>
        <td>
          BruteForceDetection configures brute force attack detection for the realm.
The realm's "Brute Force Mode" is derived from a combination of fields on this struct rather than being a single value:
Disabled - BruteForceProtected is false.
Lockout permanently - BruteForceProtected is true and PermanentLockout is true.
Lockout temporarily - BruteForceProtected is true, PermanentLockout is false, and MaxTemporaryLockouts is 0 or unset.
Lockout permanently after temporary lockout - BruteForceProtected is true, PermanentLockout is false, and MaxTemporaryLockouts is greater than 0.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>displayHtmlName</b></td>
        <td>string</td>
        <td>
          DisplayHTMLName name to render in the UI.
Set to an empty string to clear the value in Keycloak.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>displayName</b></td>
        <td>string</td>
        <td>
          DisplayName is the display name of the realm.
Set to an empty string to clear the value in Keycloak.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>frontendUrl</b></td>
        <td>string</td>
        <td>
          FrontendURL Set the frontend URL for the realm.
Use in combination with the default hostname provider to override the base URL for frontend requests for a specific realm.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#clusterkeycloakrealmspeclocalization">localization</a></b></td>
        <td>object</td>
        <td>
          Localization is the configuration for localization in the realm.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#clusterkeycloakrealmspeclogin">login</a></b></td>
        <td>object</td>
        <td>
          Login settings for the realm.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>organizationsEnabled</b></td>
        <td>boolean</td>
        <td>
          OrganizationsEnabled enables Keycloak Organizations feature for this realm.
When enabled, this realm can support Organization resources for multi-tenant scenarios,
identity provider groupings, and domain-based user routing.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#clusterkeycloakrealmspecpasswordpolicyindex">passwordPolicy</a></b></td>
        <td>[]object</td>
        <td>
          PasswordPolicies is a list of password policies to apply to the realm.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#clusterkeycloakrealmspecrealmeventconfig">realmEventConfig</a></b></td>
        <td>object</td>
        <td>
          RealmEventConfig is the configuration for events in the realm.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#clusterkeycloakrealmspecsessions">sessions</a></b></td>
        <td>object</td>
        <td>
          Sessions defines the session settings for the realm.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#clusterkeycloakrealmspecsmtp">smtp</a></b></td>
        <td>object</td>
        <td>
          Smtp is the configuration for email in the realm.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#clusterkeycloakrealmspecthemes">themes</a></b></td>
        <td>object</td>
        <td>
          Themes is a map of themes to apply to the realm.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#clusterkeycloakrealmspectokensettings">tokenSettings</a></b></td>
        <td>object</td>
        <td>
          TokenSettings is the configuration for tokens in the realm.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#clusterkeycloakrealmspecuserprofileconfig">userProfileConfig</a></b></td>
        <td>object</td>
        <td>
          UserProfileConfig is the configuration for user profiles in the realm.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### ClusterKeycloakRealm.spec.authenticationFlows
<sup><sup>[↩ Parent](#clusterkeycloakrealmspec)</sup></sup>



AuthenticationFlow is the configuration for authentication flows in the realm.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>browserFlow</b></td>
        <td>string</td>
        <td>
          BrowserFlow is the alias of the top-level flow bound as the realm's browser flow.
Unset or empty leaves the binding unchanged. Removing the field does not restore the built-in flow;
set the alias `browser` to rebind it.
The flow must exist as a top-level flow: a KeycloakAuthFlow with topLevel true, or a built-in flow.
While any changed binding names a missing flow, no flow binding of the realm changes.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>clientAuthenticationFlow</b></td>
        <td>string</td>
        <td>
          ClientAuthenticationFlow is the alias of the top-level flow bound as the realm's client authentication flow.
The flow must have providerId client-flow, like the built-in `clients` flow; neither Keycloak nor the
operator checks the type when binding.
Unset or empty leaves the binding unchanged. Removing the field does not restore the built-in flow;
set the alias `clients` to rebind it.
The flow must exist as a top-level flow: a KeycloakAuthFlow with topLevel true, or a built-in flow.
While any changed binding names a missing flow, no flow binding of the realm changes.
A top-level KeycloakAuthFlow bound here cannot be deleted until another flow is bound.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>directGrantFlow</b></td>
        <td>string</td>
        <td>
          DirectGrantFlow is the alias of the top-level flow bound as the realm's direct grant flow.
Unset or empty leaves the binding unchanged. Removing the field does not restore the built-in flow;
set the alias `direct grant` to rebind it.
The flow must exist as a top-level flow: a KeycloakAuthFlow with topLevel true, or a built-in flow.
While any changed binding names a missing flow, no flow binding of the realm changes.
A top-level KeycloakAuthFlow bound here cannot be deleted until another flow is bound.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>dockerAuthenticationFlow</b></td>
        <td>string</td>
        <td>
          DockerAuthenticationFlow is the alias of the top-level flow bound as the realm's Docker authentication flow.
Unset or empty leaves the binding unchanged. Removing the field does not restore the built-in flow;
set the alias `docker auth` to rebind it.
The flow must exist as a top-level flow: a KeycloakAuthFlow with topLevel true, or a built-in flow.
While any changed binding names a missing flow, no flow binding of the realm changes.
A top-level KeycloakAuthFlow bound here cannot be deleted until another flow is bound.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>firstBrokerLoginFlow</b></td>
        <td>string</td>
        <td>
          FirstBrokerLoginFlow is the alias of the top-level flow bound as the realm's first broker login flow.
Unset or empty leaves the binding unchanged. Removing the field does not restore the built-in flow;
set the alias `first broker login` to rebind it.
The flow must exist as a top-level flow: a KeycloakAuthFlow with topLevel true, or a built-in flow.
While any changed binding names a missing flow, no flow binding of the realm changes.
A top-level KeycloakAuthFlow bound here cannot be deleted until another flow is bound.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>registrationFlow</b></td>
        <td>string</td>
        <td>
          RegistrationFlow is the alias of the top-level flow bound as the realm's registration flow.
Unset or empty leaves the binding unchanged. Removing the field does not restore the built-in flow;
set the alias `registration` to rebind it.
The flow must exist as a top-level flow: a KeycloakAuthFlow with topLevel true, or a built-in flow.
While any changed binding names a missing flow, no flow binding of the realm changes.
A top-level KeycloakAuthFlow bound here cannot be deleted until another flow is bound.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>resetCredentialsFlow</b></td>
        <td>string</td>
        <td>
          ResetCredentialsFlow is the alias of the top-level flow bound as the realm's reset credentials flow.
Unset or empty leaves the binding unchanged. Removing the field does not restore the built-in flow;
set the alias `reset credentials` to rebind it.
The flow must exist as a top-level flow: a KeycloakAuthFlow with topLevel true, or a built-in flow.
While any changed binding names a missing flow, no flow binding of the realm changes.
A top-level KeycloakAuthFlow bound here cannot be deleted until another flow is bound.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### ClusterKeycloakRealm.spec.bruteForceDetection
<sup><sup>[↩ Parent](#clusterkeycloakrealmspec)</sup></sup>



BruteForceDetection configures brute force attack detection for the realm.
The realm's "Brute Force Mode" is derived from a combination of fields on this struct rather than being a single value:
Disabled - BruteForceProtected is false.
Lockout permanently - BruteForceProtected is true and PermanentLockout is true.
Lockout temporarily - BruteForceProtected is true, PermanentLockout is false, and MaxTemporaryLockouts is 0 or unset.
Lockout permanently after temporary lockout - BruteForceProtected is true, PermanentLockout is false, and MaxTemporaryLockouts is greater than 0.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>bruteForceProtected</b></td>
        <td>boolean</td>
        <td>
          BruteForceProtected enables/disables brute force detection for the realm.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>bruteForceStrategy</b></td>
        <td>enum</td>
        <td>
          BruteForceStrategy determines how the failure count and wait time are calculated once detection triggers.<br/>
          <br/>
            <i>Enum</i>: LINEAR, MULTIPLE<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>failureFactor</b></td>
        <td>integer</td>
        <td>
          FailureFactor is the number of login failures before an account is locked out.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>maxDeltaTimeSeconds</b></td>
        <td>integer</td>
        <td>
          MaxDeltaTimeSeconds is the time period, in seconds, over which failures are tracked before the counter resets.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>maxFailureWaitSeconds</b></td>
        <td>integer</td>
        <td>
          MaxFailureWaitSeconds is the max time, in seconds, a user is locked out for.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>maxTemporaryLockouts</b></td>
        <td>integer</td>
        <td>
          MaxTemporaryLockouts is the number of temporary lockouts allowed before the account is locked out permanently.
A value of 0 disables permanent lockout after temporary lockouts.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>minimumQuickLoginWaitSeconds</b></td>
        <td>integer</td>
        <td>
          MinimumQuickLoginWaitSeconds is the wait time applied when a "quick" failure occurs (a failure soon after the previous one).<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>permanentLockout</b></td>
        <td>boolean</td>
        <td>
          PermanentLockout locks a user out permanently once the failure threshold is exceeded, requiring admin intervention to unlock.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>quickLoginCheckMilliSeconds</b></td>
        <td>integer</td>
        <td>
          QuickLoginCheckMilliSeconds is the time window, in milliseconds, within which a login failure is considered a "quick" failure.<br/>
          <br/>
            <i>Format</i>: int64<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>waitIncrementSeconds</b></td>
        <td>integer</td>
        <td>
          WaitIncrementSeconds is the amount of time added to the lockout wait for each subsequent failure.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### ClusterKeycloakRealm.spec.localization
<sup><sup>[↩ Parent](#clusterkeycloakrealmspec)</sup></sup>



Localization is the configuration for localization in the realm.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>defaultLocale</b></td>
        <td>string</td>
        <td>
          DefaultLocale is the realm default locale tag.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>internationalizationEnabled</b></td>
        <td>boolean</td>
        <td>
          InternationalizationEnabled indicates whether to enable internationalization.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>localizationTexts</b></td>
        <td>map[string]map[string]string</td>
        <td>
          LocalizationTexts maps locale code to message key → translated text (Keycloak realm export field `localizationTexts`).<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>supportedLocales</b></td>
        <td>[]string</td>
        <td>
          SupportedLocales lists locale tags offered to users (BCP 47).<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### ClusterKeycloakRealm.spec.login
<sup><sup>[↩ Parent](#clusterkeycloakrealmspec)</sup></sup>



Login settings for the realm.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>duplicateEmails</b></td>
        <td>boolean</td>
        <td>
          DuplicateEmails allows multiple users to have the same email address.<br/>
          <br/>
            <i>Default</i>: false<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>editUsername</b></td>
        <td>boolean</td>
        <td>
          EditUsername allows to edit username.<br/>
          <br/>
            <i>Default</i>: false<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>emailAsUsername</b></td>
        <td>boolean</td>
        <td>
          EmailAsUsername allows users to set email as username.<br/>
          <br/>
            <i>Default</i>: false<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>forgotPassword</b></td>
        <td>boolean</td>
        <td>
          ForgotPassword shows a link on the login page for users who have forgotten their credentials.<br/>
          <br/>
            <i>Default</i>: false<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>loginWithEmail</b></td>
        <td>boolean</td>
        <td>
          LoginWithEmail allows users to log in with their email address.<br/>
          <br/>
            <i>Default</i>: true<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>rememberMe</b></td>
        <td>boolean</td>
        <td>
          RememberMe shows checkbox on the login page to allow the user to remain logged in between browser restarts until the session expires.<br/>
          <br/>
            <i>Default</i>: false<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>userRegistration</b></td>
        <td>boolean</td>
        <td>
          UserRegistration enables/disables the registration page. A link for registration will show on the login page too.<br/>
          <br/>
            <i>Default</i>: false<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>verifyEmail</b></td>
        <td>boolean</td>
        <td>
          VerifyEmail requires user to verify their email address after initial login or after address changes are submitted.<br/>
          <br/>
            <i>Default</i>: false<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### ClusterKeycloakRealm.spec.passwordPolicy[index]
<sup><sup>[↩ Parent](#clusterkeycloakrealmspec)</sup></sup>



PasswordPolicy defines a single password policy rule for a realm.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>type</b></td>
        <td>string</td>
        <td>
          Type of password policy.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>value</b></td>
        <td>string</td>
        <td>
          Value of password policy.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### ClusterKeycloakRealm.spec.realmEventConfig
<sup><sup>[↩ Parent](#clusterkeycloakrealmspec)</sup></sup>



RealmEventConfig is the configuration for events in the realm.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>adminEventsDetailsEnabled</b></td>
        <td>boolean</td>
        <td>
          AdminEventsDetailsEnabled indicates whether to enable detailed admin events.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>adminEventsEnabled</b></td>
        <td>boolean</td>
        <td>
          AdminEventsEnabled indicates whether to enable admin events.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>adminEventsExpiration</b></td>
        <td>integer</td>
        <td>
          AdminEventsExpiration sets the expiration for events in seconds.
Expired events are periodically deleted from the database.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>enabledEventTypes</b></td>
        <td>[]string</td>
        <td>
          EnabledEventTypes is a list of event types to enable.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>eventsEnabled</b></td>
        <td>boolean</td>
        <td>
          EventsEnabled indicates whether to enable events.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>eventsExpiration</b></td>
        <td>integer</td>
        <td>
          EventsExpiration is the number of seconds after which events expire.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>eventsListeners</b></td>
        <td>[]string</td>
        <td>
          EventsListeners is a list of event listeners to enable.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### ClusterKeycloakRealm.spec.sessions
<sup><sup>[↩ Parent](#clusterkeycloakrealmspec)</sup></sup>



Sessions defines the session settings for the realm.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#clusterkeycloakrealmspecsessionsssologinsettings">ssoLoginSettings</a></b></td>
        <td>object</td>
        <td>
          SSOLoginSettings defines the SSO login settings for the realm.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#clusterkeycloakrealmspecsessionsssoofflinesessionsettings">ssoOfflineSessionSettings</a></b></td>
        <td>object</td>
        <td>
          SSOOfflineSessionSettings defines the SSO offline session settings for the realm.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#clusterkeycloakrealmspecsessionsssosessionsettings">ssoSessionSettings</a></b></td>
        <td>object</td>
        <td>
          SSOSessionSettings defines the SSO session settings for the realm.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### ClusterKeycloakRealm.spec.sessions.ssoLoginSettings
<sup><sup>[↩ Parent](#clusterkeycloakrealmspecsessions)</sup></sup>



SSOLoginSettings defines the SSO login settings for the realm.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>accessCodeLifespanLogin</b></td>
        <td>integer</td>
        <td>
          AccessCodeLifespanLogin represents the max time a user has to complete a login. This is recommended to be relatively long, such as 30 minutes or more.<br/>
          <br/>
            <i>Default</i>: 1800<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>accessCodeLifespanUserAction</b></td>
        <td>integer</td>
        <td>
          AccessCodeLifespanUserAction represents the max time a user has to complete login related actions like update password or configure totp. This is recommended to be relatively long, such as 5 minutes or more.<br/>
          <br/>
            <i>Default</i>: 300<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### ClusterKeycloakRealm.spec.sessions.ssoOfflineSessionSettings
<sup><sup>[↩ Parent](#clusterkeycloakrealmspecsessions)</sup></sup>



SSOOfflineSessionSettings defines the SSO offline session settings for the realm.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>idleTimeout</b></td>
        <td>integer</td>
        <td>
          IdleTimeout represents the time an offline session is allowed to be idle before it expires.
You need to use offline token to refresh at least once within this period; otherwise offline session will expire.<br/>
          <br/>
            <i>Default</i>: 2592000<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>maxLifespan</b></td>
        <td>integer</td>
        <td>
          MaxLifespan represents the max time before an offline session is expired regardless of activity.<br/>
          <br/>
            <i>Default</i>: 5184000<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>maxLifespanEnabled</b></td>
        <td>boolean</td>
        <td>
          MaxLifespanEnabled enables the offline session maximum lifetime.<br/>
          <br/>
            <i>Default</i>: false<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### ClusterKeycloakRealm.spec.sessions.ssoSessionSettings
<sup><sup>[↩ Parent](#clusterkeycloakrealmspecsessions)</sup></sup>



SSOSessionSettings defines the SSO session settings for the realm.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>idleTimeout</b></td>
        <td>integer</td>
        <td>
          IdleTimeout represents the time a session is allowed to be idle before it expires.
Tokens and browser sessions are invalidated when a session is expired.<br/>
          <br/>
            <i>Default</i>: 1800<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>idleTimeoutRememberMe</b></td>
        <td>integer</td>
        <td>
          IdleTimeoutRememberMe represents the time a session is allowed to be idle before it expires.
Tokens and browser sessions are invalidated when a session is expired.
If not set it uses the standard ssoSessionIdle value.<br/>
          <br/>
            <i>Default</i>: 0<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>maxLifespan</b></td>
        <td>integer</td>
        <td>
          MaxLifespan represents the max time before a session is expired.
Tokens and browser sessions are invalidated when a session is expired.<br/>
          <br/>
            <i>Default</i>: 36000<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>maxLifespanRememberMe</b></td>
        <td>integer</td>
        <td>
          MaxLifespanRememberMe represents the max time before a session is expired when a user has set the remember me option.
Tokens and browser sessions are invalidated when a session is expired.
If not set it uses the standard ssoSessionMax value.<br/>
          <br/>
            <i>Default</i>: 0<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### ClusterKeycloakRealm.spec.smtp
<sup><sup>[↩ Parent](#clusterkeycloakrealmspec)</sup></sup>



Smtp is the configuration for email in the realm.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#clusterkeycloakrealmspecsmtpconnection">connection</a></b></td>
        <td>object</td>
        <td>
          Connection specifies the email connection configuration.<br/>
          <br/>
            <i>Validations</i>:<li>has(self.host) != has(self.hostRef): exactly one of host or hostRef must be set</li><li>!(has(self.port) && has(self.portRef)): port and portRef are mutually exclusive</li>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#clusterkeycloakrealmspecsmtptemplate">template</a></b></td>
        <td>object</td>
        <td>
          Template specifies the email template configuration.<br/>
          <br/>
            <i>Validations</i>:<li>has(self.from) != has(self.fromRef): exactly one of from or fromRef must be set</li>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### ClusterKeycloakRealm.spec.smtp.connection
<sup><sup>[↩ Parent](#clusterkeycloakrealmspecsmtp)</sup></sup>



Connection specifies the email connection configuration.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#clusterkeycloakrealmspecsmtpconnectionauthentication">authentication</a></b></td>
        <td>object</td>
        <td>
          Authentication specifies the email authentication configuration.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>enableSSL</b></td>
        <td>boolean</td>
        <td>
          EnableSSL specifies if SSL is enabled.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>enableStartTLS</b></td>
        <td>boolean</td>
        <td>
          EnableStartTLS specifies if StartTLS is enabled.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>host</b></td>
        <td>string</td>
        <td>
          Host specifies the email server host.
Set either host or hostRef.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#clusterkeycloakrealmspecsmtpconnectionhostref">hostRef</a></b></td>
        <td>object</td>
        <td>
          HostRef reads the email server host from a key in a ConfigMap or a Secret.
Set either host or hostRef. The resolved value is checked against the allowed
destination hosts like host.<br/>
          <br/>
            <i>Validations</i>:<li>has(self.configMapKeyRef) != has(self.secretKeyRef): exactly one of configMapKeyRef or secretKeyRef must be set</li>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>port</b></td>
        <td>integer</td>
        <td>
          Port specifies the email server port.
If neither port nor portRef is set, Keycloak uses 465 when SSL is enabled and 25 otherwise.
Set it explicitly for STARTTLS submission, typically 587.<br/>
          <br/>
            <i>Minimum</i>: 1<br/>
            <i>Maximum</i>: 65535<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#clusterkeycloakrealmspecsmtpconnectionportref">portRef</a></b></td>
        <td>object</td>
        <td>
          PortRef reads the email server port from a key in a ConfigMap or a Secret.
The value must be a decimal number from 1 to 65535. Mutually exclusive with port.<br/>
          <br/>
            <i>Validations</i>:<li>has(self.configMapKeyRef) != has(self.secretKeyRef): exactly one of configMapKeyRef or secretKeyRef must be set</li>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### ClusterKeycloakRealm.spec.smtp.connection.authentication
<sup><sup>[↩ Parent](#clusterkeycloakrealmspecsmtpconnection)</sup></sup>



Authentication specifies the email authentication configuration.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#clusterkeycloakrealmspecsmtpconnectionauthenticationpassword">password</a></b></td>
        <td>object</td>
        <td>
          Password specifies login password.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#clusterkeycloakrealmspecsmtpconnectionauthenticationusername">username</a></b></td>
        <td>object</td>
        <td>
          Username specifies login username.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### ClusterKeycloakRealm.spec.smtp.connection.authentication.password
<sup><sup>[↩ Parent](#clusterkeycloakrealmspecsmtpconnectionauthentication)</sup></sup>



Password specifies login password.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#clusterkeycloakrealmspecsmtpconnectionauthenticationpasswordconfigmapkeyref">configMapKeyRef</a></b></td>
        <td>object</td>
        <td>
          Selects a key of a ConfigMap.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#clusterkeycloakrealmspecsmtpconnectionauthenticationpasswordsecretkeyref">secretKeyRef</a></b></td>
        <td>object</td>
        <td>
          Selects a key of a secret.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### ClusterKeycloakRealm.spec.smtp.connection.authentication.password.configMapKeyRef
<sup><sup>[↩ Parent](#clusterkeycloakrealmspecsmtpconnectionauthenticationpassword)</sup></sup>



Selects a key of a ConfigMap.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>key</b></td>
        <td>string</td>
        <td>
          The key to select.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the referent.
This field is effectively required, but due to backwards compatibility is
allowed to be empty. Instances of this type with an empty value here are
almost certainly wrong.
More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names<br/>
          <br/>
            <i>Default</i>: <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### ClusterKeycloakRealm.spec.smtp.connection.authentication.password.secretKeyRef
<sup><sup>[↩ Parent](#clusterkeycloakrealmspecsmtpconnectionauthenticationpassword)</sup></sup>



Selects a key of a secret.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>key</b></td>
        <td>string</td>
        <td>
          The key of the secret to select from.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the referent.
This field is effectively required, but due to backwards compatibility is
allowed to be empty. Instances of this type with an empty value here are
almost certainly wrong.
More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names<br/>
          <br/>
            <i>Default</i>: <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### ClusterKeycloakRealm.spec.smtp.connection.authentication.username
<sup><sup>[↩ Parent](#clusterkeycloakrealmspecsmtpconnectionauthentication)</sup></sup>



Username specifies login username.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#clusterkeycloakrealmspecsmtpconnectionauthenticationusernameconfigmapkeyref">configMapKeyRef</a></b></td>
        <td>object</td>
        <td>
          Selects a key of a ConfigMap.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#clusterkeycloakrealmspecsmtpconnectionauthenticationusernamesecretkeyref">secretKeyRef</a></b></td>
        <td>object</td>
        <td>
          Selects a key of a secret.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>value</b></td>
        <td>string</td>
        <td>
          Directly specifies a value.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### ClusterKeycloakRealm.spec.smtp.connection.authentication.username.configMapKeyRef
<sup><sup>[↩ Parent](#clusterkeycloakrealmspecsmtpconnectionauthenticationusername)</sup></sup>



Selects a key of a ConfigMap.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>key</b></td>
        <td>string</td>
        <td>
          The key to select.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the referent.
This field is effectively required, but due to backwards compatibility is
allowed to be empty. Instances of this type with an empty value here are
almost certainly wrong.
More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names<br/>
          <br/>
            <i>Default</i>: <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### ClusterKeycloakRealm.spec.smtp.connection.authentication.username.secretKeyRef
<sup><sup>[↩ Parent](#clusterkeycloakrealmspecsmtpconnectionauthenticationusername)</sup></sup>



Selects a key of a secret.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>key</b></td>
        <td>string</td>
        <td>
          The key of the secret to select from.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the referent.
This field is effectively required, but due to backwards compatibility is
allowed to be empty. Instances of this type with an empty value here are
almost certainly wrong.
More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names<br/>
          <br/>
            <i>Default</i>: <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### ClusterKeycloakRealm.spec.smtp.connection.hostRef
<sup><sup>[↩ Parent](#clusterkeycloakrealmspecsmtpconnection)</sup></sup>



HostRef reads the email server host from a key in a ConfigMap or a Secret.
Set either host or hostRef. The resolved value is checked against the allowed
destination hosts like host.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#clusterkeycloakrealmspecsmtpconnectionhostrefconfigmapkeyref">configMapKeyRef</a></b></td>
        <td>object</td>
        <td>
          Selects a key of a ConfigMap.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#clusterkeycloakrealmspecsmtpconnectionhostrefsecretkeyref">secretKeyRef</a></b></td>
        <td>object</td>
        <td>
          Selects a key of a secret.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### ClusterKeycloakRealm.spec.smtp.connection.hostRef.configMapKeyRef
<sup><sup>[↩ Parent](#clusterkeycloakrealmspecsmtpconnectionhostref)</sup></sup>



Selects a key of a ConfigMap.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>key</b></td>
        <td>string</td>
        <td>
          The key to select.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the referent.
This field is effectively required, but due to backwards compatibility is
allowed to be empty. Instances of this type with an empty value here are
almost certainly wrong.
More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names<br/>
          <br/>
            <i>Default</i>: <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### ClusterKeycloakRealm.spec.smtp.connection.hostRef.secretKeyRef
<sup><sup>[↩ Parent](#clusterkeycloakrealmspecsmtpconnectionhostref)</sup></sup>



Selects a key of a secret.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>key</b></td>
        <td>string</td>
        <td>
          The key of the secret to select from.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the referent.
This field is effectively required, but due to backwards compatibility is
allowed to be empty. Instances of this type with an empty value here are
almost certainly wrong.
More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names<br/>
          <br/>
            <i>Default</i>: <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### ClusterKeycloakRealm.spec.smtp.connection.portRef
<sup><sup>[↩ Parent](#clusterkeycloakrealmspecsmtpconnection)</sup></sup>



PortRef reads the email server port from a key in a ConfigMap or a Secret.
The value must be a decimal number from 1 to 65535. Mutually exclusive with port.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#clusterkeycloakrealmspecsmtpconnectionportrefconfigmapkeyref">configMapKeyRef</a></b></td>
        <td>object</td>
        <td>
          Selects a key of a ConfigMap.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#clusterkeycloakrealmspecsmtpconnectionportrefsecretkeyref">secretKeyRef</a></b></td>
        <td>object</td>
        <td>
          Selects a key of a secret.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### ClusterKeycloakRealm.spec.smtp.connection.portRef.configMapKeyRef
<sup><sup>[↩ Parent](#clusterkeycloakrealmspecsmtpconnectionportref)</sup></sup>



Selects a key of a ConfigMap.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>key</b></td>
        <td>string</td>
        <td>
          The key to select.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the referent.
This field is effectively required, but due to backwards compatibility is
allowed to be empty. Instances of this type with an empty value here are
almost certainly wrong.
More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names<br/>
          <br/>
            <i>Default</i>: <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### ClusterKeycloakRealm.spec.smtp.connection.portRef.secretKeyRef
<sup><sup>[↩ Parent](#clusterkeycloakrealmspecsmtpconnectionportref)</sup></sup>



Selects a key of a secret.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>key</b></td>
        <td>string</td>
        <td>
          The key of the secret to select from.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the referent.
This field is effectively required, but due to backwards compatibility is
allowed to be empty. Instances of this type with an empty value here are
almost certainly wrong.
More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names<br/>
          <br/>
            <i>Default</i>: <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### ClusterKeycloakRealm.spec.smtp.template
<sup><sup>[↩ Parent](#clusterkeycloakrealmspecsmtp)</sup></sup>



Template specifies the email template configuration.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>envelopeFrom</b></td>
        <td>string</td>
        <td>
          EnvelopeFrom is an email address used for bounces .<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>from</b></td>
        <td>string</td>
        <td>
          From specifies the sender email address.
Set either from or fromRef.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>fromDisplayName</b></td>
        <td>string</td>
        <td>
          FromDisplayName specifies the sender display for sender email address.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#clusterkeycloakrealmspecsmtptemplatefromref">fromRef</a></b></td>
        <td>object</td>
        <td>
          FromRef reads the sender email address from a key in a ConfigMap or a Secret.
Set either from or fromRef.<br/>
          <br/>
            <i>Validations</i>:<li>has(self.configMapKeyRef) != has(self.secretKeyRef): exactly one of configMapKeyRef or secretKeyRef must be set</li>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>replyTo</b></td>
        <td>string</td>
        <td>
          ReplyTo specifies the reply-to email address.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>replyToDisplayName</b></td>
        <td>string</td>
        <td>
          ReplyToDisplayName specifies display name for reply-to email address.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### ClusterKeycloakRealm.spec.smtp.template.fromRef
<sup><sup>[↩ Parent](#clusterkeycloakrealmspecsmtptemplate)</sup></sup>



FromRef reads the sender email address from a key in a ConfigMap or a Secret.
Set either from or fromRef.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#clusterkeycloakrealmspecsmtptemplatefromrefconfigmapkeyref">configMapKeyRef</a></b></td>
        <td>object</td>
        <td>
          Selects a key of a ConfigMap.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#clusterkeycloakrealmspecsmtptemplatefromrefsecretkeyref">secretKeyRef</a></b></td>
        <td>object</td>
        <td>
          Selects a key of a secret.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### ClusterKeycloakRealm.spec.smtp.template.fromRef.configMapKeyRef
<sup><sup>[↩ Parent](#clusterkeycloakrealmspecsmtptemplatefromref)</sup></sup>



Selects a key of a ConfigMap.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>key</b></td>
        <td>string</td>
        <td>
          The key to select.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the referent.
This field is effectively required, but due to backwards compatibility is
allowed to be empty. Instances of this type with an empty value here are
almost certainly wrong.
More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names<br/>
          <br/>
            <i>Default</i>: <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### ClusterKeycloakRealm.spec.smtp.template.fromRef.secretKeyRef
<sup><sup>[↩ Parent](#clusterkeycloakrealmspecsmtptemplatefromref)</sup></sup>



Selects a key of a secret.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>key</b></td>
        <td>string</td>
        <td>
          The key of the secret to select from.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the referent.
This field is effectively required, but due to backwards compatibility is
allowed to be empty. Instances of this type with an empty value here are
almost certainly wrong.
More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names<br/>
          <br/>
            <i>Default</i>: <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### ClusterKeycloakRealm.spec.themes
<sup><sup>[↩ Parent](#clusterkeycloakrealmspec)</sup></sup>



Themes is a map of themes to apply to the realm.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>accountTheme</b></td>
        <td>string</td>
        <td>
          AccountTheme specifies the account theme to use for the realm.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>adminConsoleTheme</b></td>
        <td>string</td>
        <td>
          AdminConsoleTheme specifies the admin console theme to use for the realm.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>emailTheme</b></td>
        <td>string</td>
        <td>
          EmailTheme specifies the email theme to use for the realm.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>loginTheme</b></td>
        <td>string</td>
        <td>
          LoginTheme specifies the login theme to use for the realm.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### ClusterKeycloakRealm.spec.tokenSettings
<sup><sup>[↩ Parent](#clusterkeycloakrealmspec)</sup></sup>



TokenSettings is the configuration for tokens in the realm.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>accessCodeLifespan</b></td>
        <td>integer</td>
        <td>
          AccessCodeLifespan specifies max time(in seconds)a client has to finish the access token protocol.
This should normally be 1 minute.<br/>
          <br/>
            <i>Default</i>: 60<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>accessToken</b></td>
        <td>integer</td>
        <td>
          AccessTokenLifespanForImplicitFlow specifies max time(in seconds) before an access token is expired for implicit flow.<br/>
          <br/>
            <i>Default</i>: 900<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>accessTokenLifespan</b></td>
        <td>integer</td>
        <td>
          AccessTokenLifespan specifies max time(in seconds) before an access token is expired.
This value is recommended to be short relative to the SSO timeout.<br/>
          <br/>
            <i>Default</i>: 300<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>actionTokenGeneratedByAdminLifespan</b></td>
        <td>integer</td>
        <td>
          ActionTokenGeneratedByAdminLifespan specifies max time(in seconds) before an action permit sent to a user by administrator is expired.
This value is recommended to be long to allow administrators to send e-mails for users that are currently offline.
The default timeout can be overridden immediately before issuing the token.<br/>
          <br/>
            <i>Default</i>: 43200<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>actionTokenGeneratedByUserLifespan</b></td>
        <td>integer</td>
        <td>
          AccessCodeLifespanUserAction specifies max time(in seconds) before an action permit sent by a user (such as a forgot password e-mail) is expired.
This value is recommended to be short because it's expected that the user would react to self-created action quickly.<br/>
          <br/>
            <i>Default</i>: 300<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>defaultSignatureAlgorithm</b></td>
        <td>enum</td>
        <td>
          DefaultSignatureAlgorithm specifies the default algorithm used to sign tokens for the realm<br/>
          <br/>
            <i>Enum</i>: ES256, ES384, ES512, EdDSA, HS256, HS384, HS512, PS256, PS384, PS512, RS256, RS384, RS512<br/>
            <i>Default</i>: RS256<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>refreshTokenMaxReuse</b></td>
        <td>integer</td>
        <td>
          RefreshTokenMaxReuse specifies maximum number of times a refresh token can be reused.
When a different token is used, revocation is immediate.<br/>
          <br/>
            <i>Default</i>: 0<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>revokeRefreshToken</b></td>
        <td>boolean</td>
        <td>
          RevokeRefreshToken if enabled a refresh token can only be used up to 'refreshTokenMaxReuse' and
is revoked when a different token is used.
Otherwise, refresh tokens are not revoked when used and can be used multiple times.<br/>
          <br/>
            <i>Default</i>: false<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### ClusterKeycloakRealm.spec.userProfileConfig
<sup><sup>[↩ Parent](#clusterkeycloakrealmspec)</sup></sup>



UserProfileConfig is the configuration for user profiles in the realm.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#clusterkeycloakrealmspecuserprofileconfigattributesindex">attributes</a></b></td>
        <td>[]object</td>
        <td>
          Attributes specifies the list of user profile attributes.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#clusterkeycloakrealmspecuserprofileconfiggroupsindex">groups</a></b></td>
        <td>[]object</td>
        <td>
          Groups specifies the list of user profile groups.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>unmanagedAttributePolicy</b></td>
        <td>string</td>
        <td>
          UnmanagedAttributePolicy are user attributes not explicitly defined in the user profile configuration.
Empty value means that unmanaged attributes are disabled.
Possible values:
ENABLED - unmanaged attributes are allowed.
ADMIN_VIEW - unmanaged attributes are read-only and only available through the administration console and API.
ADMIN_EDIT - unmanaged attributes can be managed only through the administration console and API.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### ClusterKeycloakRealm.spec.userProfileConfig.attributes[index]
<sup><sup>[↩ Parent](#clusterkeycloakrealmspecuserprofileconfig)</sup></sup>





<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the user attribute, used to uniquely identify an attribute.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>annotations</b></td>
        <td>map[string]string</td>
        <td>
          Annotations specifies the annotations for the attribute.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>displayName</b></td>
        <td>string</td>
        <td>
          Display name for the attribute.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>group</b></td>
        <td>string</td>
        <td>
          Group to which the attribute belongs.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>multivalued</b></td>
        <td>boolean</td>
        <td>
          Multivalued specifies if this attribute supports multiple values.
This setting is an indicator and does not enable any validation<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#clusterkeycloakrealmspecuserprofileconfigattributesindexpermissions">permissions</a></b></td>
        <td>object</td>
        <td>
          Permissions specifies the permissions for the attribute.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#clusterkeycloakrealmspecuserprofileconfigattributesindexrequired">required</a></b></td>
        <td>object</td>
        <td>
          Required indicates that the attribute must be set by users and administrators.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#clusterkeycloakrealmspecuserprofileconfigattributesindexselector">selector</a></b></td>
        <td>object</td>
        <td>
          Selector specifies the scopes for which the attribute is available.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#clusterkeycloakrealmspecuserprofileconfigattributesindexvalidationskeykey">validations</a></b></td>
        <td>map[string]map[string]object</td>
        <td>
          Validations specifies the validations for the attribute.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### ClusterKeycloakRealm.spec.userProfileConfig.attributes[index].permissions
<sup><sup>[↩ Parent](#clusterkeycloakrealmspecuserprofileconfigattributesindex)</sup></sup>



Permissions specifies the permissions for the attribute.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>edit</b></td>
        <td>[]string</td>
        <td>
          Edit specifies who can edit the attribute.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>view</b></td>
        <td>[]string</td>
        <td>
          View specifies who can view the attribute.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### ClusterKeycloakRealm.spec.userProfileConfig.attributes[index].required
<sup><sup>[↩ Parent](#clusterkeycloakrealmspecuserprofileconfigattributesindex)</sup></sup>



Required indicates that the attribute must be set by users and administrators.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>roles</b></td>
        <td>[]string</td>
        <td>
          Roles specifies the roles for whom the attribute is required.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>scopes</b></td>
        <td>[]string</td>
        <td>
          Scopes specifies the scopes when the attribute is required.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### ClusterKeycloakRealm.spec.userProfileConfig.attributes[index].selector
<sup><sup>[↩ Parent](#clusterkeycloakrealmspecuserprofileconfigattributesindex)</sup></sup>



Selector specifies the scopes for which the attribute is available.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>scopes</b></td>
        <td>[]string</td>
        <td>
          Scopes specifies the scopes for which the attribute is available.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### ClusterKeycloakRealm.spec.userProfileConfig.attributes[index].validations[key][key]
<sup><sup>[↩ Parent](#clusterkeycloakrealmspecuserprofileconfigattributesindex)</sup></sup>





<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>intVal</b></td>
        <td>integer</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>mapVal</b></td>
        <td>map[string]string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>sliceVal</b></td>
        <td>[]string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>stringVal</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### ClusterKeycloakRealm.spec.userProfileConfig.groups[index]
<sup><sup>[↩ Parent](#clusterkeycloakrealmspecuserprofileconfig)</sup></sup>





<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name is unique name of the group.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>annotations</b></td>
        <td>map[string]string</td>
        <td>
          Annotations specifies the annotations for the group.
nullable<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>displayDescription</b></td>
        <td>string</td>
        <td>
          DisplayDescription specifies a user-friendly name for the group that should be used when rendering a group of attributes in user-facing forms.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>displayHeader</b></td>
        <td>string</td>
        <td>
          DisplayHeader specifies a text that should be used as a header when rendering user-facing forms.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### ClusterKeycloakRealm.status
<sup><sup>[↩ Parent](#clusterkeycloakrealm)</sup></sup>



ClusterKeycloakRealmStatus defines the observed state of ClusterKeycloakRealm.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>available</b></td>
        <td>boolean</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>configSecretsHash</b></td>
        <td>string</td>
        <td>
          ConfigSecretsHash is a hash of referenced secret versions from the last successful reconcile; it contains no secret-derived data.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>failureCount</b></td>
        <td>integer</td>
        <td>
          <br/>
          <br/>
            <i>Format</i>: int64<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>id</b></td>
        <td>string</td>
        <td>
          ID is the internal ID Keycloak assigned to the realm; empty until the operator has read the realm from Keycloak.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>observedGeneration</b></td>
        <td>integer</td>
        <td>
          ObservedGeneration is the generation last successfully reconciled to Keycloak.<br/>
          <br/>
            <i>Format</i>: int64<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>value</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>

## ClusterKeycloak
<sup><sup>[↩ Parent](#v1edpepamcomv1alpha1 )</sup></sup>






ClusterKeycloak is the Schema for the clusterkeycloaks API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
      <td><b>apiVersion</b></td>
      <td>string</td>
      <td>v1.edp.epam.com/v1alpha1</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b>kind</b></td>
      <td>string</td>
      <td>ClusterKeycloak</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b><a href="https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.27/#objectmeta-v1-meta">metadata</a></b></td>
      <td>object</td>
      <td>Refer to the Kubernetes API documentation for the fields of the `metadata` field.</td>
      <td>true</td>
      </tr><tr>
        <td><b><a href="#clusterkeycloakspec">spec</a></b></td>
        <td>object</td>
        <td>
          ClusterKeycloakSpec defines the desired state of ClusterKeycloak.<br/>
          <br/>
            <i>Validations</i>:<li>!has(self.tlsServerName) || size(self.tlsServerName) == 0 || self.url.lowerAscii().startsWith('https://'): tlsServerName requires an https url</li>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#clusterkeycloakstatus">status</a></b></td>
        <td>object</td>
        <td>
          ClusterKeycloakStatus defines the observed state of ClusterKeycloak.<br/>
          <br/>
            <i>Default</i>: map[connected:false]<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### ClusterKeycloak.spec
<sup><sup>[↩ Parent](#clusterkeycloak)</sup></sup>



ClusterKeycloakSpec defines the desired state of ClusterKeycloak.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>url</b></td>
        <td>string</td>
        <td>
          URL of keycloak service.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>adminType</b></td>
        <td>enum</td>
        <td>
          AdminType can be user or serviceAccount, if serviceAccount was specified,
then client_credentials grant type should be used for getting admin realm token.
Deprecated: Use Auth instead. When Auth is set, this field is ignored.<br/>
          <br/>
            <i>Enum</i>: serviceAccount, user<br/>
            <i>Default</i>: user<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>allowedNamespaces</b></td>
        <td>[]string</td>
        <td>
          AllowedNamespaces lists the namespaces whose KeycloakRealm resources may reference this ClusterKeycloak.
Unset: the operator namespace only. Empty: no namespace. ["*"]: every namespace.
Other entries are exact namespace names; "*" is valid only as the sole entry.
A ClusterKeycloakRealm that names this ClusterKeycloak is not checked against this list.
A resource whose spec.realmRef names a ClusterKeycloakRealm is checked against that realm's allowedNamespaces.<br/>
          <br/>
            <i>Validations</i>:<li>!self.exists(e, e == '*') || size(self) == 1: "*" must be the only entry</li>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#clusterkeycloakspecauth">auth</a></b></td>
        <td>object</td>
        <td>
          Auth defines the authentication configuration for connecting to Keycloak.
When set, Secret and AdminType fields are ignored.<br/>
          <br/>
            <i>Validations</i>:<li>has(self.passwordGrant) || has(self.clientCredentials): one of passwordGrant or clientCredentials must be set</li><li>!(has(self.passwordGrant) && has(self.clientCredentials)): passwordGrant and clientCredentials are mutually exclusive</li>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#clusterkeycloakspeccacert">caCert</a></b></td>
        <td>object</td>
        <td>
          CACert defines the root certificate authority
that api clients use when verifying server certificates.
Resources should be in the namespace defined in operator OPERATOR_NAMESPACE env.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>insecureSkipVerify</b></td>
        <td>boolean</td>
        <td>
          InsecureSkipVerify controls whether api client verifies the server's
certificate chain and host name. If InsecureSkipVerify is true, api client
accepts any certificate presented by the server and any host name in that
certificate.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>secret</b></td>
        <td>string</td>
        <td>
          Secret is a secret name which contains admin credentials.
Deprecated: Use Auth instead. When Auth is set, this field is ignored.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>tlsServerName</b></td>
        <td>string</td>
        <td>
          TLSServerName is the name the server certificate is verified against instead of the Url host,
for example when Url is the in-cluster Service. A host name is also sent as SNI; an IP address is not.
The connection address and the Host header are unchanged. With InsecureSkipVerify the certificate is not
verified, but a host name is still sent as SNI.
Must be listed in allowedDestinationHosts when that list is set.<br/>
          <br/>
            <i>Validations</i>:<li>size(self) == 0 || isIP(self) || (!format.dns1123Subdomain().validate(self.lowerAscii()).hasValue() && !self.matches('^[0-9.]+$')): must be a host name or IP address without a port or brackets</li>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### ClusterKeycloak.spec.auth
<sup><sup>[↩ Parent](#clusterkeycloakspec)</sup></sup>



Auth defines the authentication configuration for connecting to Keycloak.
When set, Secret and AdminType fields are ignored.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#clusterkeycloakspecauthclientcredentials">clientCredentials</a></b></td>
        <td>object</td>
        <td>
          ClientCredentials configures OAuth2 client credentials grant authentication.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#clusterkeycloakspecauthpasswordgrant">passwordGrant</a></b></td>
        <td>object</td>
        <td>
          PasswordGrant configures resource owner password grant authentication.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### ClusterKeycloak.spec.auth.clientCredentials
<sup><sup>[↩ Parent](#clusterkeycloakspecauth)</sup></sup>



ClientCredentials configures OAuth2 client credentials grant authentication.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#clusterkeycloakspecauthclientcredentialsclientid">clientId</a></b></td>
        <td>object</td>
        <td>
          ClientID is the OAuth2 client ID for authentication.
Can be a direct value or a reference to a key in a Secret or ConfigMap.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#clusterkeycloakspecauthclientcredentialsclientsecretref">clientSecretRef</a></b></td>
        <td>object</td>
        <td>
          ClientSecretRef is a reference to a secret key containing the client secret.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### ClusterKeycloak.spec.auth.clientCredentials.clientId
<sup><sup>[↩ Parent](#clusterkeycloakspecauthclientcredentials)</sup></sup>



ClientID is the OAuth2 client ID for authentication.
Can be a direct value or a reference to a key in a Secret or ConfigMap.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#clusterkeycloakspecauthclientcredentialsclientidconfigmapkeyref">configMapKeyRef</a></b></td>
        <td>object</td>
        <td>
          Selects a key of a ConfigMap.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#clusterkeycloakspecauthclientcredentialsclientidsecretkeyref">secretKeyRef</a></b></td>
        <td>object</td>
        <td>
          Selects a key of a secret.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>value</b></td>
        <td>string</td>
        <td>
          Directly specifies a value.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### ClusterKeycloak.spec.auth.clientCredentials.clientId.configMapKeyRef
<sup><sup>[↩ Parent](#clusterkeycloakspecauthclientcredentialsclientid)</sup></sup>



Selects a key of a ConfigMap.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>key</b></td>
        <td>string</td>
        <td>
          The key to select.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the referent.
This field is effectively required, but due to backwards compatibility is
allowed to be empty. Instances of this type with an empty value here are
almost certainly wrong.
More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names<br/>
          <br/>
            <i>Default</i>: <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### ClusterKeycloak.spec.auth.clientCredentials.clientId.secretKeyRef
<sup><sup>[↩ Parent](#clusterkeycloakspecauthclientcredentialsclientid)</sup></sup>



Selects a key of a secret.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>key</b></td>
        <td>string</td>
        <td>
          The key of the secret to select from.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the referent.
This field is effectively required, but due to backwards compatibility is
allowed to be empty. Instances of this type with an empty value here are
almost certainly wrong.
More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names<br/>
          <br/>
            <i>Default</i>: <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### ClusterKeycloak.spec.auth.clientCredentials.clientSecretRef
<sup><sup>[↩ Parent](#clusterkeycloakspecauthclientcredentials)</sup></sup>



ClientSecretRef is a reference to a secret key containing the client secret.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>key</b></td>
        <td>string</td>
        <td>
          The key of the secret to select from.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the referent.
This field is effectively required, but due to backwards compatibility is
allowed to be empty. Instances of this type with an empty value here are
almost certainly wrong.
More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names<br/>
          <br/>
            <i>Default</i>: <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### ClusterKeycloak.spec.auth.passwordGrant
<sup><sup>[↩ Parent](#clusterkeycloakspecauth)</sup></sup>



PasswordGrant configures resource owner password grant authentication.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#clusterkeycloakspecauthpasswordgrantpasswordref">passwordRef</a></b></td>
        <td>object</td>
        <td>
          PasswordRef is a reference to a secret key containing the password.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#clusterkeycloakspecauthpasswordgrantusername">username</a></b></td>
        <td>object</td>
        <td>
          Username is the admin username for password grant authentication.
Can be a direct value or a reference to a key in a Secret or ConfigMap.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### ClusterKeycloak.spec.auth.passwordGrant.passwordRef
<sup><sup>[↩ Parent](#clusterkeycloakspecauthpasswordgrant)</sup></sup>



PasswordRef is a reference to a secret key containing the password.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>key</b></td>
        <td>string</td>
        <td>
          The key of the secret to select from.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the referent.
This field is effectively required, but due to backwards compatibility is
allowed to be empty. Instances of this type with an empty value here are
almost certainly wrong.
More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names<br/>
          <br/>
            <i>Default</i>: <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### ClusterKeycloak.spec.auth.passwordGrant.username
<sup><sup>[↩ Parent](#clusterkeycloakspecauthpasswordgrant)</sup></sup>



Username is the admin username for password grant authentication.
Can be a direct value or a reference to a key in a Secret or ConfigMap.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#clusterkeycloakspecauthpasswordgrantusernameconfigmapkeyref">configMapKeyRef</a></b></td>
        <td>object</td>
        <td>
          Selects a key of a ConfigMap.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#clusterkeycloakspecauthpasswordgrantusernamesecretkeyref">secretKeyRef</a></b></td>
        <td>object</td>
        <td>
          Selects a key of a secret.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>value</b></td>
        <td>string</td>
        <td>
          Directly specifies a value.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### ClusterKeycloak.spec.auth.passwordGrant.username.configMapKeyRef
<sup><sup>[↩ Parent](#clusterkeycloakspecauthpasswordgrantusername)</sup></sup>



Selects a key of a ConfigMap.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>key</b></td>
        <td>string</td>
        <td>
          The key to select.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the referent.
This field is effectively required, but due to backwards compatibility is
allowed to be empty. Instances of this type with an empty value here are
almost certainly wrong.
More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names<br/>
          <br/>
            <i>Default</i>: <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### ClusterKeycloak.spec.auth.passwordGrant.username.secretKeyRef
<sup><sup>[↩ Parent](#clusterkeycloakspecauthpasswordgrantusername)</sup></sup>



Selects a key of a secret.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>key</b></td>
        <td>string</td>
        <td>
          The key of the secret to select from.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the referent.
This field is effectively required, but due to backwards compatibility is
allowed to be empty. Instances of this type with an empty value here are
almost certainly wrong.
More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names<br/>
          <br/>
            <i>Default</i>: <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### ClusterKeycloak.spec.caCert
<sup><sup>[↩ Parent](#clusterkeycloakspec)</sup></sup>



CACert defines the root certificate authority
that api clients use when verifying server certificates.
Resources should be in the namespace defined in operator OPERATOR_NAMESPACE env.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#clusterkeycloakspeccacertconfigmapkeyref">configMapKeyRef</a></b></td>
        <td>object</td>
        <td>
          Selects a key of a ConfigMap.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#clusterkeycloakspeccacertsecretkeyref">secretKeyRef</a></b></td>
        <td>object</td>
        <td>
          Selects a key of a secret.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### ClusterKeycloak.spec.caCert.configMapKeyRef
<sup><sup>[↩ Parent](#clusterkeycloakspeccacert)</sup></sup>



Selects a key of a ConfigMap.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>key</b></td>
        <td>string</td>
        <td>
          The key to select.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the referent.
This field is effectively required, but due to backwards compatibility is
allowed to be empty. Instances of this type with an empty value here are
almost certainly wrong.
More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names<br/>
          <br/>
            <i>Default</i>: <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### ClusterKeycloak.spec.caCert.secretKeyRef
<sup><sup>[↩ Parent](#clusterkeycloakspeccacert)</sup></sup>



Selects a key of a secret.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>key</b></td>
        <td>string</td>
        <td>
          The key of the secret to select from.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the referent.
This field is effectively required, but due to backwards compatibility is
allowed to be empty. Instances of this type with an empty value here are
almost certainly wrong.
More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names<br/>
          <br/>
            <i>Default</i>: <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### ClusterKeycloak.status
<sup><sup>[↩ Parent](#clusterkeycloak)</sup></sup>



ClusterKeycloakStatus defines the observed state of ClusterKeycloak.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>connected</b></td>
        <td>boolean</td>
        <td>
          Connected shows if keycloak service is up and running.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>value</b></td>
        <td>string</td>
        <td>
          Value is the status message: OK, or the error of the last connection attempt.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>

## KeycloakOrganization
<sup><sup>[↩ Parent](#v1edpepamcomv1alpha1 )</sup></sup>






KeycloakOrganization is the Schema for the organizations API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
      <td><b>apiVersion</b></td>
      <td>string</td>
      <td>v1.edp.epam.com/v1alpha1</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b>kind</b></td>
      <td>string</td>
      <td>KeycloakOrganization</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b><a href="https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.27/#objectmeta-v1-meta">metadata</a></b></td>
      <td>object</td>
      <td>Refer to the Kubernetes API documentation for the fields of the `metadata` field.</td>
      <td>true</td>
      </tr><tr>
        <td><b><a href="#keycloakorganizationspec">spec</a></b></td>
        <td>object</td>
        <td>
          KeycloakOrganizationSpec defines the desired state of Organization.<br/>
          <br/>
            <i>Validations</i>:<li>has(self.domains) || has(self.domainsV2): one of domains or domainsV2 must be set</li>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#keycloakorganizationstatus">status</a></b></td>
        <td>object</td>
        <td>
          KeycloakOrganizationStatus defines the observed state of Organization.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakOrganization.spec
<sup><sup>[↩ Parent](#keycloakorganization)</sup></sup>



KeycloakOrganizationSpec defines the desired state of Organization.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>alias</b></td>
        <td>string</td>
        <td>
          Alias is the unique alias for the organization.
The alias should be unique across Organizations.
Alias is immutable after creation.<br/>
          <br/>
            <i>Validations</i>:<li>self == oldSelf: alias is immutable</li>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name is the unique name of the organization.
The name should be unique across Organizations.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#keycloakorganizationspecrealmref">realmRef</a></b></td>
        <td>object</td>
        <td>
          RealmRef is reference to Realm custom resource.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>attributes</b></td>
        <td>map[string][]string</td>
        <td>
          Attributes is a map of custom attributes for the organization.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>description</b></td>
        <td>string</td>
        <td>
          Description is an optional description of the organization.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>domains</b></td>
        <td>[]string</td>
        <td>
          Domains is a list of email domains associated with the organization.
Each domain should be unique across Organizations.

Deprecated: Use DomainsV2 instead. The operator copies domains to domainsV2 once and then
reads only domainsV2; later edits of domains are ignored.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#keycloakorganizationspecdomainsv2index">domainsV2</a></b></td>
        <td>[]object</td>
        <td>
          DomainsV2 is a list of email domains associated with the organization, with per-domain settings.
Each domain should be unique across Organizations.
Settings left out keep the value stored in Keycloak.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#keycloakorganizationspecidentityprovidersindex">identityProviders</a></b></td>
        <td>[]object</td>
        <td>
          IdentityProviders is a list of identity providers associated with the organization.
Before Keycloak 26.8 an identity provider belongs to one organization only; from 26.8 it can belong to several.
Omit the field to leave the organization's identity provider links unmanaged; set it to an empty list to
unlink every identity provider.
A list links exactly the listed identity providers and unlinks the rest.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>redirectUrl</b></td>
        <td>string</td>
        <td>
          RedirectURL is the optional redirect URL for the organization.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakOrganization.spec.realmRef
<sup><sup>[↩ Parent](#keycloakorganizationspec)</sup></sup>



RealmRef is reference to Realm custom resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name specifies the name of the Keycloak resource.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>kind</b></td>
        <td>enum</td>
        <td>
          Kind specifies the kind of the Keycloak resource.<br/>
          <br/>
            <i>Enum</i>: KeycloakRealm, ClusterKeycloakRealm<br/>
            <i>Default</i>: KeycloakRealm<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakOrganization.spec.domainsV2[index]
<sup><sup>[↩ Parent](#keycloakorganizationspec)</sup></sup>



OrgDomain defines an email domain of an organization.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name is the domain name.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>autoRedirect</b></td>
        <td>boolean</td>
        <td>
          AutoRedirect sends users of the domain to identityProviderAlias at login.
Requires Keycloak 26.8 or later. Has no effect without identityProviderAlias.
Omitted: the value stored in Keycloak is kept.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>identityProviderAlias</b></td>
        <td>string</td>
        <td>
          IdentityProviderAlias routes users of the domain to an identity provider.
Requires Keycloak 26.8 or later. Must be the alias of an entry of spec.identityProviders.
Omitted: the value stored in Keycloak is kept. Empty string: the routing is cleared.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>verified</b></td>
        <td>boolean</td>
        <td>
          Verified marks the domain as verified. Omitted: the value stored in Keycloak is kept.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakOrganization.spec.identityProviders[index]
<sup><sup>[↩ Parent](#keycloakorganizationspec)</sup></sup>



OrgIdentityProvider defines an identity provider for an organization.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>alias</b></td>
        <td>string</td>
        <td>
          Alias is the unique identifier for the identity provider within the organization.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>autoMembership</b></td>
        <td>boolean</td>
        <td>
          AutoMembership makes users who authenticate through the identity provider members of the organization.
Requires Keycloak 26.8 or later. Omitted: the value stored in Keycloak is kept.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>membershipType</b></td>
        <td>enum</td>
        <td>
          MembershipType is MANAGED or UNMANAGED. MANAGED requires autoMembership true, and only one
organization can hold MANAGED for an identity provider.
Requires Keycloak 26.8 or later. Omitted: the value stored in Keycloak is kept.<br/>
          <br/>
            <i>Enum</i>: MANAGED, UNMANAGED<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakOrganization.status
<sup><sup>[↩ Parent](#keycloakorganization)</sup></sup>



KeycloakOrganizationStatus defines the observed state of Organization.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>error</b></td>
        <td>string</td>
        <td>
          Error is the error message if the reconciliation failed.

Deprecated: Not written by the operator; status.value holds the error message.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>observedGeneration</b></td>
        <td>integer</td>
        <td>
          ObservedGeneration is the generation last successfully reconciled to Keycloak.<br/>
          <br/>
            <i>Format</i>: int64<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>organizationId</b></td>
        <td>string</td>
        <td>
          OrganizationID is the unique identifier of the organization in Keycloak.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>value</b></td>
        <td>string</td>
        <td>
          Value contains the current reconciliation status.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>

# v1.edp.epam.com/v1

Resource Types:

- [KeycloakAuthFlow](#keycloakauthflow)

- [KeycloakClient](#keycloakclient)

- [KeycloakClientScope](#keycloakclientscope)

- [KeycloakRealmComponent](#keycloakrealmcomponent)

- [KeycloakRealmGroup](#keycloakrealmgroup)

- [KeycloakRealmIdentityProvider](#keycloakrealmidentityprovider)

- [KeycloakRealmRoleBatch](#keycloakrealmrolebatch)

- [KeycloakRealmRole](#keycloakrealmrole)

- [KeycloakRealm](#keycloakrealm)

- [KeycloakRealmUser](#keycloakrealmuser)

- [Keycloak](#keycloak)




## KeycloakAuthFlow
<sup><sup>[↩ Parent](#v1edpepamcomv1 )</sup></sup>






KeycloakAuthFlow is the Schema for the keycloak authentication flow API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
      <td><b>apiVersion</b></td>
      <td>string</td>
      <td>v1.edp.epam.com/v1</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b>kind</b></td>
      <td>string</td>
      <td>KeycloakAuthFlow</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b><a href="https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.27/#objectmeta-v1-meta">metadata</a></b></td>
      <td>object</td>
      <td>Refer to the Kubernetes API documentation for the fields of the `metadata` field.</td>
      <td>true</td>
      </tr><tr>
        <td><b><a href="#keycloakauthflowspec">spec</a></b></td>
        <td>object</td>
        <td>
          KeycloakAuthFlowSpec defines the desired state of KeycloakAuthFlow.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#keycloakauthflowstatus">status</a></b></td>
        <td>object</td>
        <td>
          KeycloakAuthFlowStatus defines the observed state of KeycloakAuthFlow.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakAuthFlow.spec
<sup><sup>[↩ Parent](#keycloakauthflow)</sup></sup>



KeycloakAuthFlowSpec defines the desired state of KeycloakAuthFlow.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>alias</b></td>
        <td>string</td>
        <td>
          Alias is display name for authentication flow.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>builtIn</b></td>
        <td>boolean</td>
        <td>
          BuiltIn is true if this is built-in auth flow.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>providerId</b></td>
        <td>string</td>
        <td>
          ProviderID for root auth flow and provider for child auth flows.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#keycloakauthflowspecrealmref">realmRef</a></b></td>
        <td>object</td>
        <td>
          RealmRef is reference to Realm custom resource.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>topLevel</b></td>
        <td>boolean</td>
        <td>
          TopLevel is true if this is root auth flow.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#keycloakauthflowspecauthenticationexecutionsindex">authenticationExecutions</a></b></td>
        <td>[]object</td>
        <td>
          AuthenticationExecutions is list of authentication executions for this auth flow.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>childRequirement</b></td>
        <td>string</td>
        <td>
          ChildRequirement is requirement for child execution. Available options: REQUIRED, ALTERNATIVE, DISABLED, CONDITIONAL.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>childType</b></td>
        <td>string</td>
        <td>
          ChildType is type for auth flow if it has a parent, available options: basic-flow, form-flow<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>description</b></td>
        <td>string</td>
        <td>
          Description is description for authentication flow.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>parentName</b></td>
        <td>string</td>
        <td>
          ParentName is name of parent auth flow.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakAuthFlow.spec.realmRef
<sup><sup>[↩ Parent](#keycloakauthflowspec)</sup></sup>



RealmRef is reference to Realm custom resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name specifies the name of the Keycloak resource.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>kind</b></td>
        <td>enum</td>
        <td>
          Kind specifies the kind of the Keycloak resource.<br/>
          <br/>
            <i>Enum</i>: KeycloakRealm, ClusterKeycloakRealm<br/>
            <i>Default</i>: KeycloakRealm<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakAuthFlow.spec.authenticationExecutions[index]
<sup><sup>[↩ Parent](#keycloakauthflowspec)</sup></sup>



AuthenticationExecution defines keycloak authentication execution.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>alias</b></td>
        <td>string</td>
        <td>
          Alias is display name for this execution.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>authenticator</b></td>
        <td>string</td>
        <td>
          Authenticator is name of authenticator.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#keycloakauthflowspecauthenticationexecutionsindexauthenticatorconfig">authenticatorConfig</a></b></td>
        <td>object</td>
        <td>
          AuthenticatorConfig is configuration for authenticator.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>authenticatorFlow</b></td>
        <td>boolean</td>
        <td>
          AuthenticatorFlow is true if this is auth flow.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>priority</b></td>
        <td>integer</td>
        <td>
          Priority is priority for this execution. Lower values have higher priority.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>requirement</b></td>
        <td>string</td>
        <td>
          Requirement is requirement for this execution. Available options: REQUIRED, ALTERNATIVE, DISABLED, CONDITIONAL.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakAuthFlow.spec.authenticationExecutions[index].authenticatorConfig
<sup><sup>[↩ Parent](#keycloakauthflowspecauthenticationexecutionsindex)</sup></sup>



AuthenticatorConfig is configuration for authenticator.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>alias</b></td>
        <td>string</td>
        <td>
          Alias is display name for authenticator config.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>config</b></td>
        <td>map[string]string</td>
        <td>
          Config is configuration for authenticator.
Any value can be a reference to k8s secret, in this case value should be in format $secretName:secretKey.
A value starting with $ (other than ${) is always parsed as a reference.
Under enforceDestinationAllowlist a reference is accepted only in a credential key.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakAuthFlow.status
<sup><sup>[↩ Parent](#keycloakauthflow)</sup></sup>



KeycloakAuthFlowStatus defines the observed state of KeycloakAuthFlow.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>configSecretsHash</b></td>
        <td>string</td>
        <td>
          ConfigSecretsHash is a hash of referenced secret versions from the last successful authenticator config sync; it contains no secret-derived data.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>id</b></td>
        <td>string</td>
        <td>
          ID is the Keycloak internal ID of the auth flow.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>observedGeneration</b></td>
        <td>integer</td>
        <td>
          ObservedGeneration is the generation last successfully reconciled to Keycloak.<br/>
          <br/>
            <i>Format</i>: int64<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>value</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>

## KeycloakClient
<sup><sup>[↩ Parent](#v1edpepamcomv1 )</sup></sup>






KeycloakClient is the Schema for the keycloak clients API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
      <td><b>apiVersion</b></td>
      <td>string</td>
      <td>v1.edp.epam.com/v1</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b>kind</b></td>
      <td>string</td>
      <td>KeycloakClient</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b><a href="https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.27/#objectmeta-v1-meta">metadata</a></b></td>
      <td>object</td>
      <td>Refer to the Kubernetes API documentation for the fields of the `metadata` field.</td>
      <td>true</td>
      </tr><tr>
        <td><b><a href="#keycloakclientspec">spec</a></b></td>
        <td>object</td>
        <td>
          KeycloakClientSpec defines the desired state of KeycloakClient.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#keycloakclientstatus">status</a></b></td>
        <td>object</td>
        <td>
          KeycloakClientStatus defines the observed state of KeycloakClient.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakClient.spec
<sup><sup>[↩ Parent](#keycloakclient)</sup></sup>



KeycloakClientSpec defines the desired state of KeycloakClient.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>clientId</b></td>
        <td>string</td>
        <td>
          ClientId is a unique keycloak client ID referenced in URI and tokens.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#keycloakclientspecrealmref">realmRef</a></b></td>
        <td>object</td>
        <td>
          RealmRef is reference to Realm custom resource.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>adminFineGrainedPermissionsEnabled</b></td>
        <td>boolean</td>
        <td>
          AdminFineGrainedPermissionsEnabled enable/disable fine-grained admin permissions for a client.
Feature flag admin-fine-grained-authz:v1 should be enabled in Keycloak server.
Important: FGAP:V1 Keycloak feature remains in preview and may be deprecated and removed in a future releases.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>adminUrl</b></td>
        <td>string</td>
        <td>
          AdminUrl is client admin url.
If empty - WebUrl will be used.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>advancedProtocolMappers</b></td>
        <td>boolean</td>
        <td>
          AdvancedProtocolMappers is a flag to enable advanced protocol mappers.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#keycloakclientspecadvancedsettings">advancedSettings</a></b></td>
        <td>object</td>
        <td>
          AdvancedSettings contains advanced client configuration.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>attributes</b></td>
        <td>map[string]string</td>
        <td>
          Attributes is a map of client attributes.<br/>
          <br/>
            <i>Default</i>: map[post.logout.redirect.uris:+]<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#keycloakclientspecauthenticationflowbindingoverrides">authenticationFlowBindingOverrides</a></b></td>
        <td>object</td>
        <td>
          AuthenticationFlowBindingOverrides client auth flow overrides<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#keycloakclientspecauthorization">authorization</a></b></td>
        <td>object</td>
        <td>
          Authorization is a client authorization configuration.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>authorizationServicesEnabled</b></td>
        <td>boolean</td>
        <td>
          AuthorizationServicesEnabled enable/disable fine-grained authorization support for a client.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>bearerOnly</b></td>
        <td>boolean</td>
        <td>
          BearerOnly is a flag to enable bearer-only.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>clientAuthenticatorType</b></td>
        <td>string</td>
        <td>
          ClientAuthenticatorType is a client authenticator type.<br/>
          <br/>
            <i>Default</i>: client-secret<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>clientRoles</b></td>
        <td>[]string</td>
        <td>
          ClientRoles is a list of client roles names assigned to client.
Deprecated: Use ClientRolesV2 instead.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#keycloakclientspecclientrolesv2index">clientRolesV2</a></b></td>
        <td>[]object</td>
        <td>
          ClientRolesV2 is a list of client roles assigned to client.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>consentRequired</b></td>
        <td>boolean</td>
        <td>
          ConsentRequired is a flag to enable consent.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>defaultClientScopes</b></td>
        <td>[]string</td>
        <td>
          DefaultClientScopes is a list of client scope names linked to the client as default scopes.
Omit the field to leave the default client scopes unmanaged.
With reconciliationStrategy full, the client keeps exactly the listed default scopes:
every other default scope is unlinked, including scopes Keycloak linked itself, such as the realm
defaults and service_account of a service-account client. An empty list unlinks every default scope.
A listed scope linked as optional moves to default only in full mode with optionalClientScopes set;
otherwise it stays optional and the ClientScopesSynced message names it.
With addOnly the listed scopes are linked and none is unlinked.
The scopes must exist; create them with KeycloakClientScope. Names must not be empty or in both lists.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>description</b></td>
        <td>string</td>
        <td>
          Description is a client description.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>directAccess</b></td>
        <td>boolean</td>
        <td>
          DirectAccess is a flag to set client as direct access.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>enabled</b></td>
        <td>boolean</td>
        <td>
          Enabled is a flag to enable client.<br/>
          <br/>
            <i>Default</i>: true<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>frontChannelLogout</b></td>
        <td>boolean</td>
        <td>
          FrontChannelLogout is a flag to enable front channel logout.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>fullScopeAllowed</b></td>
        <td>boolean</td>
        <td>
          FullScopeAllowed is a flag to enable full scope.<br/>
          <br/>
            <i>Default</i>: true<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>homeUrl</b></td>
        <td>string</td>
        <td>
          HomeUrl is a client home url.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>implicitFlowEnabled</b></td>
        <td>boolean</td>
        <td>
          ImplicitFlowEnabled is a flag to enable support for OpenID Connect redirect based authentication without authorization code.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name is a client name.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>optionalClientScopes</b></td>
        <td>[]string</td>
        <td>
          OptionalClientScopes is a list of client scope names linked to the client as optional scopes.
Omit the field to leave the optional client scopes unmanaged.
With reconciliationStrategy full, the client keeps exactly the listed optional scopes:
every other optional scope is unlinked, including scopes Keycloak linked itself, such as the realm
optional scopes. An empty list unlinks every optional scope.
A listed scope linked as default moves to optional only in full mode with defaultClientScopes set;
otherwise it stays default and the ClientScopesSynced message names it.
Keycloak moves service_account back to default on every client update of a service-account client;
list it in defaultClientScopes.
With addOnly the listed scopes are linked and none is unlinked.
The scopes must exist; create them with KeycloakClientScope. Names must not be empty or in both lists.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#keycloakclientspecpermission">permission</a></b></td>
        <td>object</td>
        <td>
          Permission is a client permissions configuration<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>protocol</b></td>
        <td>string</td>
        <td>
          Protocol is a client protocol.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#keycloakclientspecprotocolmappersindex">protocolMappers</a></b></td>
        <td>[]object</td>
        <td>
          ProtocolMappers is a list of protocol mappers assigned to client.
Omit the field to leave the client's protocol mappers unmanaged; set it to an empty list to
remove every protocol mapper. When set, a mapper not listed is removed unless
reconciliationStrategy is addOnly.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>public</b></td>
        <td>boolean</td>
        <td>
          Public is a flag to set client as public.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#keycloakclientspecrealmrolesindex">realmRoles</a></b></td>
        <td>[]object</td>
        <td>
          RealmRoles is a list of realm roles to create in the client's realm.
A role is created only if it does not exist; an existing role is never updated, and removing
an entry does not delete the role. The roles are not assigned to the client.

Deprecated: use KeycloakRealmRole instead; it takes over a role created by this field.
This field will be removed in a future API version.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>reconciliationStrategy</b></td>
        <td>enum</td>
        <td>
          ReconciliationStrategy is a strategy to reconcile client.<br/>
          <br/>
            <i>Enum</i>: full, addOnly<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>redirectUris</b></td>
        <td>[]string</td>
        <td>
          RedirectUris is a list of valid URI pattern a browser can redirect to after a successful login.
Simple wildcards are allowed such as 'https://example.com/*'.
Relative path can be specified too, such as /my/relative/path/*. Relative paths are relative to the client root URL.
Omit the field to use spec.webUrl + "/*"; without spec.webUrl Keycloak keeps its current list.
Set it to an empty list to remove every redirect URI.
With reconciliationStrategy addOnly, the listed URIs are added, URIs Keycloak already holds are kept,
and an empty list changes nothing. The value derived from spec.webUrl is added the same way;
after a spec.webUrl change the old derived value stays.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#keycloakclientspecscopemappings">scopeMappings</a></b></td>
        <td>object</td>
        <td>
          ScopeMappings lists the roles in this client's scope (dedicated scope). They limit token
roles only when fullScopeAllowed is false. Omit the field to leave scope mappings unmanaged.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>secret</b></td>
        <td>string</td>
        <td>
          Secret is kubernetes secret name where the client's secret will be stored.
Secret should have the following format: $secretName:secretKey.
If not specified, a client secret will be generated and stored in a secret with the name keycloak-client-{metadata.name}-secret.
If keycloak client is public, secret property will be ignored.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#keycloakclientspecserviceaccount">serviceAccount</a></b></td>
        <td>object</td>
        <td>
          ServiceAccount is a service account configuration.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>standardFlowEnabled</b></td>
        <td>boolean</td>
        <td>
          StandardFlowEnabled is a flag to enable standard flow.<br/>
          <br/>
            <i>Default</i>: true<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>surrogateAuthRequired</b></td>
        <td>boolean</td>
        <td>
          SurrogateAuthRequired is a flag to enable surrogate auth.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>webOrigins</b></td>
        <td>[]string</td>
        <td>
          WebOrigins is a list of allowed CORS origins.
To permit all origins of Valid Redirect URIs, add '+'. This does not include the '*' wildcard though.
To permit all origins, explicitly add '*'.
Omit the field to use spec.webUrl; with the defaulting webhook enabled, [spec.webUrl] is written into the spec.
Without spec.webUrl Keycloak keeps its current list.
Set it to an empty list to remove every origin.
With reconciliationStrategy addOnly, the listed origins are added, origins Keycloak already holds are kept,
and an empty list changes nothing. The value derived from spec.webUrl is added the same way;
after a spec.webUrl change the old derived value stays.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>webUrl</b></td>
        <td>string</td>
        <td>
          WebUrl is a client web url.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakClient.spec.realmRef
<sup><sup>[↩ Parent](#keycloakclientspec)</sup></sup>



RealmRef is reference to Realm custom resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name specifies the name of the Keycloak resource.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>kind</b></td>
        <td>enum</td>
        <td>
          Kind specifies the kind of the Keycloak resource.<br/>
          <br/>
            <i>Enum</i>: KeycloakRealm, ClusterKeycloakRealm<br/>
            <i>Default</i>: KeycloakRealm<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakClient.spec.advancedSettings
<sup><sup>[↩ Parent](#keycloakclientspec)</sup></sup>



AdvancedSettings contains advanced client configuration.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>accessTokenLifespan</b></td>
        <td>integer</td>
        <td>
          AccessTokenLifespan is the access token lifespan in seconds for this client.
Overrides the realm-level access token lifespan.
If not set, the realm default is used.<br/>
          <br/>
            <i>Minimum</i>: 0<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakClient.spec.authenticationFlowBindingOverrides
<sup><sup>[↩ Parent](#keycloakclientspec)</sup></sup>



AuthenticationFlowBindingOverrides client auth flow overrides

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>browser</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>directGrant</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakClient.spec.authorization
<sup><sup>[↩ Parent](#keycloakclientspec)</sup></sup>



Authorization is a client authorization configuration.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#keycloakclientspecauthorizationpermissionsindex">permissions</a></b></td>
        <td>[]object</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#keycloakclientspecauthorizationpoliciesindex">policies</a></b></td>
        <td>[]object</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#keycloakclientspecauthorizationresourcesindex">resources</a></b></td>
        <td>[]object</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>scopes</b></td>
        <td>[]string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakClient.spec.authorization.permissions[index]
<sup><sup>[↩ Parent](#keycloakclientspecauthorization)</sup></sup>





<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name is a permission name.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>type</b></td>
        <td>enum</td>
        <td>
          Type is a permission type.<br/>
          <br/>
            <i>Enum</i>: resource, scope<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>decisionStrategy</b></td>
        <td>enum</td>
        <td>
          DecisionStrategy is a permission decision strategy.<br/>
          <br/>
            <i>Enum</i>: UNANIMOUS, AFFIRMATIVE, CONSENSUS<br/>
            <i>Default</i>: UNANIMOUS<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>description</b></td>
        <td>string</td>
        <td>
          Description is a permission description.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>logic</b></td>
        <td>enum</td>
        <td>
          Logic is a permission logic.<br/>
          <br/>
            <i>Enum</i>: POSITIVE, NEGATIVE<br/>
            <i>Default</i>: POSITIVE<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>policies</b></td>
        <td>[]string</td>
        <td>
          Policies is a list of policies names.
Specifies all the policies that must be applied to the scopes defined by this policy or permission.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>resources</b></td>
        <td>[]string</td>
        <td>
          Resources is a list of resources names.
Specifies that this permission must be applied to all resource instances of a given type.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>scopes</b></td>
        <td>[]string</td>
        <td>
          Scopes is a list of authorization scopes names.
Specifies that this permission must be applied to one or more scopes.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakClient.spec.authorization.policies[index]
<sup><sup>[↩ Parent](#keycloakclientspecauthorization)</sup></sup>



Policy represents a client authorization policy.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name is a policy name.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>type</b></td>
        <td>enum</td>
        <td>
          Type is a policy type.<br/>
          <br/>
            <i>Enum</i>: aggregate, client, client-scope, group, role, time, user<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#keycloakclientspecauthorizationpoliciesindexaggregatedpolicy">aggregatedPolicy</a></b></td>
        <td>object</td>
        <td>
          AggregatedPolicy is an aggregated policy settings.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#keycloakclientspecauthorizationpoliciesindexclientpolicy">clientPolicy</a></b></td>
        <td>object</td>
        <td>
          ClientPolicy is a client policy settings.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#keycloakclientspecauthorizationpoliciesindexclientscopepolicy">clientScopePolicy</a></b></td>
        <td>object</td>
        <td>
          ClientScopePolicy is a client scope policy settings.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>decisionStrategy</b></td>
        <td>enum</td>
        <td>
          DecisionStrategy is a policy decision strategy.<br/>
          <br/>
            <i>Enum</i>: UNANIMOUS, AFFIRMATIVE, CONSENSUS<br/>
            <i>Default</i>: UNANIMOUS<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>description</b></td>
        <td>string</td>
        <td>
          Description is a policy description.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#keycloakclientspecauthorizationpoliciesindexgrouppolicy">groupPolicy</a></b></td>
        <td>object</td>
        <td>
          GroupPolicy is a group policy settings.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>logic</b></td>
        <td>enum</td>
        <td>
          Logic is a policy logic.<br/>
          <br/>
            <i>Enum</i>: POSITIVE, NEGATIVE<br/>
            <i>Default</i>: POSITIVE<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#keycloakclientspecauthorizationpoliciesindexrolepolicy">rolePolicy</a></b></td>
        <td>object</td>
        <td>
          RolePolicy is a role policy settings.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#keycloakclientspecauthorizationpoliciesindextimepolicy">timePolicy</a></b></td>
        <td>object</td>
        <td>
          TimePolicy is a time policy settings.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#keycloakclientspecauthorizationpoliciesindexuserpolicy">userPolicy</a></b></td>
        <td>object</td>
        <td>
          UserPolicy is a user policy settings.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakClient.spec.authorization.policies[index].aggregatedPolicy
<sup><sup>[↩ Parent](#keycloakclientspecauthorizationpoliciesindex)</sup></sup>



AggregatedPolicy is an aggregated policy settings.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>policies</b></td>
        <td>[]string</td>
        <td>
          Policies is a list of aggregated policies names.
Specifies all the policies that must be applied to the scopes defined by this policy or permission.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### KeycloakClient.spec.authorization.policies[index].clientPolicy
<sup><sup>[↩ Parent](#keycloakclientspecauthorizationpoliciesindex)</sup></sup>



ClientPolicy is a client policy settings.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>clients</b></td>
        <td>[]string</td>
        <td>
          Clients is a list of client names. Specifies which client(s) are allowed by this policy.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### KeycloakClient.spec.authorization.policies[index].clientScopePolicy
<sup><sup>[↩ Parent](#keycloakclientspecauthorizationpoliciesindex)</sup></sup>



ClientScopePolicy is a client scope policy settings.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#keycloakclientspecauthorizationpoliciesindexclientscopepolicyclientscopesindex">clientScopes</a></b></td>
        <td>[]object</td>
        <td>
          ClientScopes is a list of realm client scopes. Each client scope must exist in the realm; manage it with a KeycloakClientScope.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### KeycloakClient.spec.authorization.policies[index].clientScopePolicy.clientScopes[index]
<sup><sup>[↩ Parent](#keycloakclientspecauthorizationpoliciesindexclientscopepolicy)</sup></sup>



ClientScopeDefinition represents a client scope in a ClientScopePolicyData.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name is a realm client scope name.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>required</b></td>
        <td>boolean</td>
        <td>
          Required is a flag that specifies whether the client scope is required.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakClient.spec.authorization.policies[index].groupPolicy
<sup><sup>[↩ Parent](#keycloakclientspecauthorizationpoliciesindex)</sup></sup>



GroupPolicy is a group policy settings.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#keycloakclientspecauthorizationpoliciesindexgrouppolicygroupsindex">groups</a></b></td>
        <td>[]object</td>
        <td>
          Groups is a list of group names. Specifies which group(s) are allowed by this policy.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>groupsClaim</b></td>
        <td>string</td>
        <td>
          GroupsClaim is a group claim.
If defined, the policy will fetch user's groups from the given claim
within an access token or ID token representing the identity asking permissions.
If not defined, user's groups are obtained from your realm configuration.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakClient.spec.authorization.policies[index].groupPolicy.groups[index]
<sup><sup>[↩ Parent](#keycloakclientspecauthorizationpoliciesindexgrouppolicy)</sup></sup>



GroupDefinition represents a group in a GroupPolicyData.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name is a group name.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>extendChildren</b></td>
        <td>boolean</td>
        <td>
          ExtendChildren is a flag that specifies whether to extend children.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakClient.spec.authorization.policies[index].rolePolicy
<sup><sup>[↩ Parent](#keycloakclientspecauthorizationpoliciesindex)</sup></sup>



RolePolicy is a role policy settings.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#keycloakclientspecauthorizationpoliciesindexrolepolicyrolesindex">roles</a></b></td>
        <td>[]object</td>
        <td>
          Roles is a list of role.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### KeycloakClient.spec.authorization.policies[index].rolePolicy.roles[index]
<sup><sup>[↩ Parent](#keycloakclientspecauthorizationpoliciesindexrolepolicy)</sup></sup>



RoleDefinition represents a role in a RolePolicyData.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name is a role name.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>required</b></td>
        <td>boolean</td>
        <td>
          Required is a flag that specifies whether the role is required.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakClient.spec.authorization.policies[index].timePolicy
<sup><sup>[↩ Parent](#keycloakclientspecauthorizationpoliciesindex)</sup></sup>



TimePolicy is a time policy settings.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>notBefore</b></td>
        <td>string</td>
        <td>
          NotBefore defines the time before which the policy MUST NOT be granted.
Only granted if current date/time is after or equal to this value.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>notOnOrAfter</b></td>
        <td>string</td>
        <td>
          NotOnOrAfter defines the time after which the policy MUST NOT be granted.
Only granted if current date/time is before or equal to this value.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>dayMonth</b></td>
        <td>string</td>
        <td>
          Day defines the month which the policy MUST be granted.
You can also provide a range by filling the dayMonthEnd field.
In this case, permission is granted only if current month is between or equal to the two values you provided.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>dayMonthEnd</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>hour</b></td>
        <td>string</td>
        <td>
          Hour defines the hour when the policy MUST be granted.
You can also provide a range by filling the hourEnd.
In this case, permission is granted only if current hour is between or equal to the two values you provided.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>hourEnd</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>minute</b></td>
        <td>string</td>
        <td>
          Minute defines the minute when the policy MUST be granted.
You can also provide a range by filling the minuteEnd field.
In this case, permission is granted only if current minute is between or equal to the two values you provided.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>minuteEnd</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>month</b></td>
        <td>string</td>
        <td>
          Month defines the month which the policy MUST be granted.
You can also provide a range by filling the monthEnd.
In this case, permission is granted only if current month is between or equal to the two values you provided.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>monthEnd</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakClient.spec.authorization.policies[index].userPolicy
<sup><sup>[↩ Parent](#keycloakclientspecauthorizationpoliciesindex)</sup></sup>



UserPolicy is a user policy settings.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>users</b></td>
        <td>[]string</td>
        <td>
          Users is a list of usernames. Specifies which user(s) are allowed by this policy.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### KeycloakClient.spec.authorization.resources[index]
<sup><sup>[↩ Parent](#keycloakclientspecauthorization)</sup></sup>





<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>displayName</b></td>
        <td>string</td>
        <td>
          DisplayName for Identity Providers.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name is unique resource name.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>attributes</b></td>
        <td>map[string][]string</td>
        <td>
          Attributes is a map of resource attributes.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>iconUri</b></td>
        <td>string</td>
        <td>
          IconURI pointing to an icon.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>ownerManagedAccess</b></td>
        <td>boolean</td>
        <td>
          OwnerManagedAccess if enabled, the access to this resource can be managed by the resource owner.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>scopes</b></td>
        <td>[]string</td>
        <td>
          Scopes requested or assigned in advance to the client to determine whether the policy is applied to this client.
Condition is evaluated during OpenID Connect authorization request and/or token request.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>type</b></td>
        <td>string</td>
        <td>
          Type of this resource. It can be used to group different resource instances with the same type.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>uris</b></td>
        <td>[]string</td>
        <td>
          URIs which are protected by resource.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakClient.spec.clientRolesV2[index]
<sup><sup>[↩ Parent](#keycloakclientspec)</sup></sup>





<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name is a client role name.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>associatedClientRoles</b></td>
        <td>[]string</td>
        <td>
          AssociatedClientRoles is a list of client roles names associated with the current role.
These roles won't be created automatically, user should specify them separately in clientRolesV2.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>description</b></td>
        <td>string</td>
        <td>
          Description is a client role description.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakClient.spec.permission
<sup><sup>[↩ Parent](#keycloakclientspec)</sup></sup>



Permission is a client permissions configuration

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#keycloakclientspecpermissionscopepermissionsindex">scopePermissions</a></b></td>
        <td>[]object</td>
        <td>
          ScopePermissions mapping of scope and the policies attached<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakClient.spec.permission.scopePermissions[index]
<sup><sup>[↩ Parent](#keycloakclientspecpermission)</sup></sup>





<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>policies</b></td>
        <td>[]string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakClient.spec.protocolMappers[index]
<sup><sup>[↩ Parent](#keycloakclientspec)</sup></sup>





<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>config</b></td>
        <td>map[string]string</td>
        <td>
          Config is a map of protocol mapper configuration.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name is a protocol mapper name.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>protocol</b></td>
        <td>string</td>
        <td>
          Protocol is a protocol name.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>protocolMapper</b></td>
        <td>string</td>
        <td>
          ProtocolMapper is a protocol mapper name.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakClient.spec.realmRoles[index]
<sup><sup>[↩ Parent](#keycloakclientspec)</sup></sup>





<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>composite</b></td>
        <td>string</td>
        <td>
          Composite is an existing realm role that the created role is added to as a composite.
If a KeycloakRealmRole with composite: true manages it, list the created role in its composites.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name is a realm role name.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakClient.spec.scopeMappings
<sup><sup>[↩ Parent](#keycloakclientspec)</sup></sup>



ScopeMappings lists the roles in this client's scope (dedicated scope). They limit token
roles only when fullScopeAllowed is false. Omit the field to leave scope mappings unmanaged.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#keycloakclientspecscopemappingsclientrolesindex">clientRoles</a></b></td>
        <td>[]object</td>
        <td>
          ClientRoles lists client roles in the client's scope, per client that owns them.
A client not listed keeps its scope mappings. Each clientId appears at most once.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>realmRoles</b></td>
        <td>[]string</td>
        <td>
          RealmRoles is a list of realm role names in the client's scope.
Omit the field to leave realm scope mappings unmanaged; set it to an empty list to remove
every realm scope mapping. The roles must exist; create them with KeycloakRealmRole.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakClient.spec.scopeMappings.clientRoles[index]
<sup><sup>[↩ Parent](#keycloakclientspecscopemappings)</sup></sup>





<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>clientId</b></td>
        <td>string</td>
        <td>
          ClientID is a client ID.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>roles</b></td>
        <td>[]string</td>
        <td>
          Roles is a list of client roles names assigned to user.
Omit the field to leave this client's role mappings unmanaged; set it to an empty list to
remove every mapping for the client.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakClient.spec.serviceAccount
<sup><sup>[↩ Parent](#keycloakclientspec)</sup></sup>



ServiceAccount is a service account configuration.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>attributes</b></td>
        <td>map[string]string</td>
        <td>
          Attributes is a map of service account attributes.
Deprecated: Use AttributesV2 instead.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>attributesV2</b></td>
        <td>map[string][]string</td>
        <td>
          AttributesV2 is a map of service account attributes.
Each attribute can have multiple values.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#keycloakclientspecserviceaccountclientrolesindex">clientRoles</a></b></td>
        <td>[]object</td>
        <td>
          ClientRoles is a list of client roles assigned to service account.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>enabled</b></td>
        <td>boolean</td>
        <td>
          Enabled is a flag to enable service account.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>groups</b></td>
        <td>[]string</td>
        <td>
          Groups is a list of groups assigned to service account<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>realmRoles</b></td>
        <td>[]string</td>
        <td>
          RealmRoles is a list of realm roles assigned to service account.
Omit the field to leave the service account's realm roles unmanaged; set it to an empty
list to remove every realm role.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakClient.spec.serviceAccount.clientRoles[index]
<sup><sup>[↩ Parent](#keycloakclientspecserviceaccount)</sup></sup>





<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>clientId</b></td>
        <td>string</td>
        <td>
          ClientID is a client ID.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>roles</b></td>
        <td>[]string</td>
        <td>
          Roles is a list of client roles names assigned to user.
Omit the field to leave this client's role mappings unmanaged; set it to an empty list to
remove every mapping for the client.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakClient.status
<sup><sup>[↩ Parent](#keycloakclient)</sup></sup>



KeycloakClientStatus defines the observed state of KeycloakClient.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>clientId</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#keycloakclientstatusconditionsindex">conditions</a></b></td>
        <td>[]object</td>
        <td>
          Conditions represent the latest available observations of an object's state.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>configSecretsHash</b></td>
        <td>string</td>
        <td>
          ConfigSecretsHash is a hash of referenced secret versions from the last successful reconcile; it contains no secret-derived data.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>failureCount</b></td>
        <td>integer</td>
        <td>
          <br/>
          <br/>
            <i>Format</i>: int64<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>observedGeneration</b></td>
        <td>integer</td>
        <td>
          ObservedGeneration is the generation last successfully reconciled to Keycloak.<br/>
          <br/>
            <i>Format</i>: int64<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>value</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakClient.status.conditions[index]
<sup><sup>[↩ Parent](#keycloakclientstatus)</sup></sup>



Condition contains details for one aspect of the current state of this API Resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>lastTransitionTime</b></td>
        <td>string</td>
        <td>
          lastTransitionTime is the last time the condition transitioned from one status to another.
This should be when the underlying condition changed.  If that is not known, then using the time when the API field changed is acceptable.<br/>
          <br/>
            <i>Format</i>: date-time<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>message</b></td>
        <td>string</td>
        <td>
          message is a human readable message indicating details about the transition.
This may be an empty string.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>reason</b></td>
        <td>string</td>
        <td>
          reason contains a programmatic identifier indicating the reason for the condition's last transition.
Producers of specific condition types may define expected values and meanings for this field,
and whether the values are considered a guaranteed API.
The value should be a CamelCase string.
This field may not be empty.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>status</b></td>
        <td>enum</td>
        <td>
          status of the condition, one of True, False, Unknown.<br/>
          <br/>
            <i>Enum</i>: True, False, Unknown<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>type</b></td>
        <td>string</td>
        <td>
          type of condition in CamelCase or in foo.example.com/CamelCase.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>observedGeneration</b></td>
        <td>integer</td>
        <td>
          observedGeneration represents the .metadata.generation that the condition was set based upon.
For instance, if .metadata.generation is currently 12, but the .status.conditions[x].observedGeneration is 9, the condition is out of date
with respect to the current state of the instance.<br/>
          <br/>
            <i>Format</i>: int64<br/>
            <i>Minimum</i>: 0<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>

## KeycloakClientScope
<sup><sup>[↩ Parent](#v1edpepamcomv1 )</sup></sup>






KeycloakClientScope is the Schema for the keycloakclientscopes API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
      <td><b>apiVersion</b></td>
      <td>string</td>
      <td>v1.edp.epam.com/v1</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b>kind</b></td>
      <td>string</td>
      <td>KeycloakClientScope</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b><a href="https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.27/#objectmeta-v1-meta">metadata</a></b></td>
      <td>object</td>
      <td>Refer to the Kubernetes API documentation for the fields of the `metadata` field.</td>
      <td>true</td>
      </tr><tr>
        <td><b><a href="#keycloakclientscopespec">spec</a></b></td>
        <td>object</td>
        <td>
          KeycloakClientScopeSpec defines the desired state of KeycloakClientScope.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#keycloakclientscopestatus">status</a></b></td>
        <td>object</td>
        <td>
          KeycloakClientScopeStatus defines the observed state of KeycloakClientScope.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakClientScope.spec
<sup><sup>[↩ Parent](#keycloakclientscope)</sup></sup>



KeycloakClientScopeSpec defines the desired state of KeycloakClientScope.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of keycloak client scope.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>protocol</b></td>
        <td>string</td>
        <td>
          Protocol is SSO protocol configuration which is being supplied by this client scope.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#keycloakclientscopespecrealmref">realmRef</a></b></td>
        <td>object</td>
        <td>
          RealmRef is reference to Realm custom resource.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>attributes</b></td>
        <td>map[string]string</td>
        <td>
          Attributes is a map of client scope attributes.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>default</b></td>
        <td>boolean</td>
        <td>
          Default is a flag to set client scope as default.
Deprecated: Use Type: default instead.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>description</b></td>
        <td>string</td>
        <td>
          Description is a description of client scope.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#keycloakclientscopespecprotocolmappersindex">protocolMappers</a></b></td>
        <td>[]object</td>
        <td>
          ProtocolMappers is a list of protocol mappers assigned to client scope.
Omit the field or set it to null to leave the client scope's protocol mappers unmanaged; set it to an
empty list to remove every protocol mapper. When set, a mapper not listed is removed.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>type</b></td>
        <td>enum</td>
        <td>
          Type of the client scope.
If set to "default", the client scope is assigned to all clients by default.
If set to "optional", the client scope can be assigned to clients on demand.
If set to "none", the client scope is not assigned to any clients by default.<br/>
          <br/>
            <i>Enum</i>: default, optional, none<br/>
            <i>Default</i>: none<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakClientScope.spec.realmRef
<sup><sup>[↩ Parent](#keycloakclientscopespec)</sup></sup>



RealmRef is reference to Realm custom resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name specifies the name of the Keycloak resource.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>kind</b></td>
        <td>enum</td>
        <td>
          Kind specifies the kind of the Keycloak resource.<br/>
          <br/>
            <i>Enum</i>: KeycloakRealm, ClusterKeycloakRealm<br/>
            <i>Default</i>: KeycloakRealm<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakClientScope.spec.protocolMappers[index]
<sup><sup>[↩ Parent](#keycloakclientscopespec)</sup></sup>





<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>config</b></td>
        <td>map[string]string</td>
        <td>
          Config is a map of protocol mapper configuration.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name is a protocol mapper name.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>protocol</b></td>
        <td>string</td>
        <td>
          Protocol is a protocol name.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>protocolMapper</b></td>
        <td>string</td>
        <td>
          ProtocolMapper is a protocol mapper name.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakClientScope.status
<sup><sup>[↩ Parent](#keycloakclientscope)</sup></sup>



KeycloakClientScopeStatus defines the observed state of KeycloakClientScope.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>failureCount</b></td>
        <td>integer</td>
        <td>
          <br/>
          <br/>
            <i>Format</i>: int64<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>id</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>observedGeneration</b></td>
        <td>integer</td>
        <td>
          ObservedGeneration is the generation last successfully reconciled to Keycloak.<br/>
          <br/>
            <i>Format</i>: int64<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>value</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>

## KeycloakRealmComponent
<sup><sup>[↩ Parent](#v1edpepamcomv1 )</sup></sup>






KeycloakRealmComponent is the Schema for the keycloak component API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
      <td><b>apiVersion</b></td>
      <td>string</td>
      <td>v1.edp.epam.com/v1</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b>kind</b></td>
      <td>string</td>
      <td>KeycloakRealmComponent</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b><a href="https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.27/#objectmeta-v1-meta">metadata</a></b></td>
      <td>object</td>
      <td>Refer to the Kubernetes API documentation for the fields of the `metadata` field.</td>
      <td>true</td>
      </tr><tr>
        <td><b><a href="#keycloakrealmcomponentspec">spec</a></b></td>
        <td>object</td>
        <td>
          KeycloakComponentSpec defines the desired state of KeycloakRealmComponent.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#keycloakrealmcomponentstatus">status</a></b></td>
        <td>object</td>
        <td>
          KeycloakComponentStatus defines the observed state of KeycloakRealmComponent.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakRealmComponent.spec
<sup><sup>[↩ Parent](#keycloakrealmcomponent)</sup></sup>



KeycloakComponentSpec defines the desired state of KeycloakRealmComponent.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of keycloak component.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>providerId</b></td>
        <td>string</td>
        <td>
          ProviderID is a provider ID of component.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>providerType</b></td>
        <td>string</td>
        <td>
          ProviderType is a provider type of component.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#keycloakrealmcomponentspecrealmref">realmRef</a></b></td>
        <td>object</td>
        <td>
          RealmRef is reference to Realm custom resource.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>config</b></td>
        <td>map[string][]string</td>
        <td>
          Config is a map of component configuration.
Map key is a name of configuration property, map value is an array value of configuration properties.
Any configuration property can be a reference to k8s secret, in this case the property should be in format $secretName:secretKey.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#keycloakrealmcomponentspecparentref">parentRef</a></b></td>
        <td>object</td>
        <td>
          ParentRef specifies a parent resource.
If not specified, then parent is realm specified in realm field.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakRealmComponent.spec.realmRef
<sup><sup>[↩ Parent](#keycloakrealmcomponentspec)</sup></sup>



RealmRef is reference to Realm custom resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name specifies the name of the Keycloak resource.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>kind</b></td>
        <td>enum</td>
        <td>
          Kind specifies the kind of the Keycloak resource.<br/>
          <br/>
            <i>Enum</i>: KeycloakRealm, ClusterKeycloakRealm<br/>
            <i>Default</i>: KeycloakRealm<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakRealmComponent.spec.parentRef
<sup><sup>[↩ Parent](#keycloakrealmcomponentspec)</sup></sup>



ParentRef specifies a parent resource.
If not specified, then parent is realm specified in realm field.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name is the metadata.name of the parent custom resource in the same namespace.
For Kind KeycloakRealmComponent, it is the parent KeycloakRealmComponent metadata.name, not its spec.name.
For Kind KeycloakRealm, it must equal spec.realmRef.name.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>kind</b></td>
        <td>enum</td>
        <td>
          Kind is a kind of parent component. By default, it is KeycloakRealm.<br/>
          <br/>
            <i>Enum</i>: KeycloakRealm, KeycloakRealmComponent<br/>
            <i>Default</i>: KeycloakRealm<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakRealmComponent.status
<sup><sup>[↩ Parent](#keycloakrealmcomponent)</sup></sup>



KeycloakComponentStatus defines the observed state of KeycloakRealmComponent.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>configSecretsHash</b></td>
        <td>string</td>
        <td>
          ConfigSecretsHash is a hash of referenced secret versions from the last successful reconcile; it contains no secret-derived data.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>id</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>observedGeneration</b></td>
        <td>integer</td>
        <td>
          ObservedGeneration is the generation last successfully reconciled to Keycloak.<br/>
          <br/>
            <i>Format</i>: int64<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>value</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>

## KeycloakRealmGroup
<sup><sup>[↩ Parent](#v1edpepamcomv1 )</sup></sup>






KeycloakRealmGroup is the Schema for the keycloak group API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
      <td><b>apiVersion</b></td>
      <td>string</td>
      <td>v1.edp.epam.com/v1</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b>kind</b></td>
      <td>string</td>
      <td>KeycloakRealmGroup</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b><a href="https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.27/#objectmeta-v1-meta">metadata</a></b></td>
      <td>object</td>
      <td>Refer to the Kubernetes API documentation for the fields of the `metadata` field.</td>
      <td>true</td>
      </tr><tr>
        <td><b><a href="#keycloakrealmgroupspec">spec</a></b></td>
        <td>object</td>
        <td>
          KeycloakRealmGroupSpec defines the desired state of KeycloakRealmGroup.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#keycloakrealmgroupstatus">status</a></b></td>
        <td>object</td>
        <td>
          KeycloakRealmGroupStatus defines the observed state of KeycloakRealmGroup.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakRealmGroup.spec
<sup><sup>[↩ Parent](#keycloakrealmgroup)</sup></sup>



KeycloakRealmGroupSpec defines the desired state of KeycloakRealmGroup.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of keycloak group.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#keycloakrealmgroupspecrealmref">realmRef</a></b></td>
        <td>object</td>
        <td>
          RealmRef is reference to Realm custom resource.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>access</b></td>
        <td>map[string]boolean</td>
        <td>
          Access is a map of group access.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>attributes</b></td>
        <td>map[string][]string</td>
        <td>
          Attributes is a map of group attributes.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#keycloakrealmgroupspecclientrolesindex">clientRoles</a></b></td>
        <td>[]object</td>
        <td>
          ClientRoles is a list of client roles assigned to group.
Omit the field to leave the group's client roles unmanaged; set it to an empty list to
remove every client role. When set, a client not listed loses its role mappings.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>description</b></td>
        <td>string</td>
        <td>
          Description is a group description.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#keycloakrealmgroupspecparentgroup">parentGroup</a></b></td>
        <td>object</td>
        <td>
          ParentGroup is a reference to a parent KeycloakRealmGroup custom resource.
If specified, this group will be created as a child group of the referenced parent.
The parent KeycloakRealmGroup must exist in the same namespace.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>path</b></td>
        <td>string</td>
        <td>
          Path is a group path.
Read-only. Keycloak derives the path from the group name and its parent, and ignores
this field on both create and update.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>realmRoles</b></td>
        <td>[]string</td>
        <td>
          RealmRoles is a list of realm roles assigned to group.
Omit the field to leave the group's realm roles unmanaged; set it to an empty list to
remove every realm role.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>subGroups</b></td>
        <td>[]string</td>
        <td>
          SubGroups is a list of subgroups assigned to group.
Deprecated: This filed doesn't allow to fully support child groups. Use ParentGroup approach instead.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakRealmGroup.spec.realmRef
<sup><sup>[↩ Parent](#keycloakrealmgroupspec)</sup></sup>



RealmRef is reference to Realm custom resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name specifies the name of the Keycloak resource.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>kind</b></td>
        <td>enum</td>
        <td>
          Kind specifies the kind of the Keycloak resource.<br/>
          <br/>
            <i>Enum</i>: KeycloakRealm, ClusterKeycloakRealm<br/>
            <i>Default</i>: KeycloakRealm<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakRealmGroup.spec.clientRoles[index]
<sup><sup>[↩ Parent](#keycloakrealmgroupspec)</sup></sup>





<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>clientId</b></td>
        <td>string</td>
        <td>
          ClientID is a client ID.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>roles</b></td>
        <td>[]string</td>
        <td>
          Roles is a list of client roles names assigned to user.
Omit the field to leave this client's role mappings unmanaged; set it to an empty list to
remove every mapping for the client.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakRealmGroup.spec.parentGroup
<sup><sup>[↩ Parent](#keycloakrealmgroupspec)</sup></sup>



ParentGroup is a reference to a parent KeycloakRealmGroup custom resource.
If specified, this group will be created as a child group of the referenced parent.
The parent KeycloakRealmGroup must exist in the same namespace.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name specifies the name of the KeycloakRealmGroup custom resource.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### KeycloakRealmGroup.status
<sup><sup>[↩ Parent](#keycloakrealmgroup)</sup></sup>



KeycloakRealmGroupStatus defines the observed state of KeycloakRealmGroup.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>failureCount</b></td>
        <td>integer</td>
        <td>
          <br/>
          <br/>
            <i>Format</i>: int64<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>id</b></td>
        <td>string</td>
        <td>
          ID is a group ID.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>value</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>

## KeycloakRealmIdentityProvider
<sup><sup>[↩ Parent](#v1edpepamcomv1 )</sup></sup>






KeycloakRealmIdentityProvider is the Schema for the keycloak realm identity provider API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
      <td><b>apiVersion</b></td>
      <td>string</td>
      <td>v1.edp.epam.com/v1</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b>kind</b></td>
      <td>string</td>
      <td>KeycloakRealmIdentityProvider</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b><a href="https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.27/#objectmeta-v1-meta">metadata</a></b></td>
      <td>object</td>
      <td>Refer to the Kubernetes API documentation for the fields of the `metadata` field.</td>
      <td>true</td>
      </tr><tr>
        <td><b><a href="#keycloakrealmidentityproviderspec">spec</a></b></td>
        <td>object</td>
        <td>
          KeycloakRealmIdentityProviderSpec defines the desired state of KeycloakRealmIdentityProvider.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#keycloakrealmidentityproviderstatus">status</a></b></td>
        <td>object</td>
        <td>
          KeycloakRealmIdentityProviderStatus defines the observed state of KeycloakRealmIdentityProvider.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakRealmIdentityProvider.spec
<sup><sup>[↩ Parent](#keycloakrealmidentityprovider)</sup></sup>



KeycloakRealmIdentityProviderSpec defines the desired state of KeycloakRealmIdentityProvider.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>alias</b></td>
        <td>string</td>
        <td>
          Alias is a alias of identity provider.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>config</b></td>
        <td>map[string]string</td>
        <td>
          Config is a map of identity provider configuration.
Map key is a name of configuration property, map value is a value of configuration property.
Any value can be a reference to k8s secret, in this case value should be in format $secretName:secretKey.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>enabled</b></td>
        <td>boolean</td>
        <td>
          Enabled is a flag to enable/disable identity provider.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>providerId</b></td>
        <td>string</td>
        <td>
          ProviderID is a provider ID of identity provider.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#keycloakrealmidentityproviderspecrealmref">realmRef</a></b></td>
        <td>object</td>
        <td>
          RealmRef is reference to Realm custom resource.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>addReadTokenRoleOnCreate</b></td>
        <td>boolean</td>
        <td>
          AddReadTokenRoleOnCreate is a flag to add read token role on create.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>adminFineGrainedPermissionsEnabled</b></td>
        <td>boolean</td>
        <td>
          AdminFineGrainedPermissionsEnabled enable/disable fine-grained admin permissions for an identity provider.
Feature flag admin-fine-grained-authz:v1 should be enabled in Keycloak server.
Important: FGAP:V1 Keycloak feature remains in preview and may be deprecated and removed in a future releases.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>authenticateByDefault</b></td>
        <td>boolean</td>
        <td>
          AuthenticateByDefault is a flag to authenticate by default.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>displayName</b></td>
        <td>string</td>
        <td>
          DisplayName is a display name of identity provider.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>firstBrokerLoginFlowAlias</b></td>
        <td>string</td>
        <td>
          FirstBrokerLoginFlowAlias is a first broker login flow alias.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>hideOnLogin</b></td>
        <td>boolean</td>
        <td>
          HideOnLogin is a flag to hide the idp from the login page.
If hidden, login with this provider is possible only if requested explicitly, for example using the 'kc_idp_hint' parameter.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>linkOnly</b></td>
        <td>boolean</td>
        <td>
          LinkOnly is a flag to link only.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#keycloakrealmidentityproviderspecmappersindex">mappers</a></b></td>
        <td>[]object</td>
        <td>
          Mappers is a list of identity provider mappers.
Omitted: existing mappers are left untouched. Set (even empty): the operator owns mapper state and removes mappers absent from the list.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#keycloakrealmidentityproviderspecpermission">permission</a></b></td>
        <td>object</td>
        <td>
          Permission is a identity provider permissions configuration<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>postBrokerLoginFlowAlias</b></td>
        <td>string</td>
        <td>
          PostBrokerLoginFlowAlias is a post broker login flow alias.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>storeToken</b></td>
        <td>boolean</td>
        <td>
          StoreToken is a flag to store token.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>trustEmail</b></td>
        <td>boolean</td>
        <td>
          TrustEmail is a flag to trust email.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakRealmIdentityProvider.spec.realmRef
<sup><sup>[↩ Parent](#keycloakrealmidentityproviderspec)</sup></sup>



RealmRef is reference to Realm custom resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name specifies the name of the Keycloak resource.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>kind</b></td>
        <td>enum</td>
        <td>
          Kind specifies the kind of the Keycloak resource.<br/>
          <br/>
            <i>Enum</i>: KeycloakRealm, ClusterKeycloakRealm<br/>
            <i>Default</i>: KeycloakRealm<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakRealmIdentityProvider.spec.mappers[index]
<sup><sup>[↩ Parent](#keycloakrealmidentityproviderspec)</sup></sup>





<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>identityProviderMapper</b></td>
        <td>string</td>
        <td>
          IdentityProviderMapper is the mapper type (Keycloak provider ID), for example hardcoded-attribute-idp-mapper.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name is the mapper name. The operator matches Keycloak mappers by name.
Must be unique in the list; a duplicate fails the reconcile.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>config</b></td>
        <td>map[string]string</td>
        <td>
          Config is a map of identity provider mapper configuration.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>identityProviderAlias</b></td>
        <td>string</td>
        <td>
          IdentityProviderAlias is the alias of the identity provider that owns the mapper.
Leave it empty or set it to spec.alias. Any other value fails the reconcile before any Keycloak write.
The operator always sends spec.alias.

Deprecated: omit this field. It will be removed in a future API version.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakRealmIdentityProvider.spec.permission
<sup><sup>[↩ Parent](#keycloakrealmidentityproviderspec)</sup></sup>



Permission is a identity provider permissions configuration

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#keycloakrealmidentityproviderspecpermissionscopepermissionsindex">scopePermissions</a></b></td>
        <td>[]object</td>
        <td>
          ScopePermissions mapping of scope and the policies attached<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakRealmIdentityProvider.spec.permission.scopePermissions[index]
<sup><sup>[↩ Parent](#keycloakrealmidentityproviderspecpermission)</sup></sup>





<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>policies</b></td>
        <td>[]string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakRealmIdentityProvider.status
<sup><sup>[↩ Parent](#keycloakrealmidentityprovider)</sup></sup>



KeycloakRealmIdentityProviderStatus defines the observed state of KeycloakRealmIdentityProvider.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>configSecretsHash</b></td>
        <td>string</td>
        <td>
          ConfigSecretsHash is a hash of referenced secret versions from the last successful reconcile; it contains no secret-derived data.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>failureCount</b></td>
        <td>integer</td>
        <td>
          <br/>
          <br/>
            <i>Format</i>: int64<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>observedGeneration</b></td>
        <td>integer</td>
        <td>
          ObservedGeneration is the generation last successfully reconciled to Keycloak.<br/>
          <br/>
            <i>Format</i>: int64<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>value</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>

## KeycloakRealmRoleBatch
<sup><sup>[↩ Parent](#v1edpepamcomv1 )</sup></sup>






KeycloakRealmRoleBatch is the Schema for the keycloak roles API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
      <td><b>apiVersion</b></td>
      <td>string</td>
      <td>v1.edp.epam.com/v1</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b>kind</b></td>
      <td>string</td>
      <td>KeycloakRealmRoleBatch</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b><a href="https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.27/#objectmeta-v1-meta">metadata</a></b></td>
      <td>object</td>
      <td>Refer to the Kubernetes API documentation for the fields of the `metadata` field.</td>
      <td>true</td>
      </tr><tr>
        <td><b><a href="#keycloakrealmrolebatchspec">spec</a></b></td>
        <td>object</td>
        <td>
          KeycloakRealmRoleBatchSpec defines the desired state of KeycloakRealmRoleBatch.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#keycloakrealmrolebatchstatus">status</a></b></td>
        <td>object</td>
        <td>
          KeycloakRealmRoleBatchStatus defines the observed state of KeycloakRealmRoleBatch.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakRealmRoleBatch.spec
<sup><sup>[↩ Parent](#keycloakrealmrolebatch)</sup></sup>



KeycloakRealmRoleBatchSpec defines the desired state of KeycloakRealmRoleBatch.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#keycloakrealmrolebatchspecrealmref">realmRef</a></b></td>
        <td>object</td>
        <td>
          RealmRef is reference to Realm custom resource.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#keycloakrealmrolebatchspecrolesindex">roles</a></b></td>
        <td>[]object</td>
        <td>
          Roles is a list of roles to be created.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### KeycloakRealmRoleBatch.spec.realmRef
<sup><sup>[↩ Parent](#keycloakrealmrolebatchspec)</sup></sup>



RealmRef is reference to Realm custom resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name specifies the name of the Keycloak resource.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>kind</b></td>
        <td>enum</td>
        <td>
          Kind specifies the kind of the Keycloak resource.<br/>
          <br/>
            <i>Enum</i>: KeycloakRealm, ClusterKeycloakRealm<br/>
            <i>Default</i>: KeycloakRealm<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakRealmRoleBatch.spec.roles[index]
<sup><sup>[↩ Parent](#keycloakrealmrolebatchspec)</sup></sup>





<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of keycloak role.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>attributes</b></td>
        <td>map[string][]string</td>
        <td>
          Attributes is a map of role attributes.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>composite</b></td>
        <td>boolean</td>
        <td>
          Composite is a flag if role is composite.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#keycloakrealmrolebatchspecrolesindexcompositesindex">composites</a></b></td>
        <td>[]object</td>
        <td>
          Composites is a list of composites roles assigned to role.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>description</b></td>
        <td>string</td>
        <td>
          Description is a role description.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>isDefault</b></td>
        <td>boolean</td>
        <td>
          IsDefault is a flag if role is default.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakRealmRoleBatch.spec.roles[index].composites[index]
<sup><sup>[↩ Parent](#keycloakrealmrolebatchspecrolesindex)</sup></sup>





<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name is a name of composite role.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### KeycloakRealmRoleBatch.status
<sup><sup>[↩ Parent](#keycloakrealmrolebatch)</sup></sup>



KeycloakRealmRoleBatchStatus defines the observed state of KeycloakRealmRoleBatch.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>failureCount</b></td>
        <td>integer</td>
        <td>
          <br/>
          <br/>
            <i>Format</i>: int64<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>value</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>

## KeycloakRealmRole
<sup><sup>[↩ Parent](#v1edpepamcomv1 )</sup></sup>






KeycloakRealmRole is the Schema for the keycloak group API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
      <td><b>apiVersion</b></td>
      <td>string</td>
      <td>v1.edp.epam.com/v1</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b>kind</b></td>
      <td>string</td>
      <td>KeycloakRealmRole</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b><a href="https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.27/#objectmeta-v1-meta">metadata</a></b></td>
      <td>object</td>
      <td>Refer to the Kubernetes API documentation for the fields of the `metadata` field.</td>
      <td>true</td>
      </tr><tr>
        <td><b><a href="#keycloakrealmrolespec">spec</a></b></td>
        <td>object</td>
        <td>
          KeycloakRealmRoleSpec defines the desired state of KeycloakRealmRole.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#keycloakrealmrolestatus">status</a></b></td>
        <td>object</td>
        <td>
          KeycloakRealmRoleStatus defines the observed state of KeycloakRealmRole.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakRealmRole.spec
<sup><sup>[↩ Parent](#keycloakrealmrole)</sup></sup>



KeycloakRealmRoleSpec defines the desired state of KeycloakRealmRole.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of keycloak role.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#keycloakrealmrolespecrealmref">realmRef</a></b></td>
        <td>object</td>
        <td>
          RealmRef is reference to Realm custom resource.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>attributes</b></td>
        <td>map[string][]string</td>
        <td>
          Attributes is a map of role attributes.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>composite</b></td>
        <td>boolean</td>
        <td>
          Composite is a flag if role is composite.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#keycloakrealmrolespeccompositesindex">composites</a></b></td>
        <td>[]object</td>
        <td>
          Composites is a list of composites roles assigned to role.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#keycloakrealmrolespeccompositesclientroleskeyindex">compositesClientRoles</a></b></td>
        <td>map[string][]object</td>
        <td>
          CompositesClientRoles is a map of composites client roles assigned to role.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>description</b></td>
        <td>string</td>
        <td>
          Description is a role description.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>isDefault</b></td>
        <td>boolean</td>
        <td>
          IsDefault is a flag if role is default.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakRealmRole.spec.realmRef
<sup><sup>[↩ Parent](#keycloakrealmrolespec)</sup></sup>



RealmRef is reference to Realm custom resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name specifies the name of the Keycloak resource.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>kind</b></td>
        <td>enum</td>
        <td>
          Kind specifies the kind of the Keycloak resource.<br/>
          <br/>
            <i>Enum</i>: KeycloakRealm, ClusterKeycloakRealm<br/>
            <i>Default</i>: KeycloakRealm<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakRealmRole.spec.composites[index]
<sup><sup>[↩ Parent](#keycloakrealmrolespec)</sup></sup>





<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name is a name of composite role.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### KeycloakRealmRole.spec.compositesClientRoles[key][index]
<sup><sup>[↩ Parent](#keycloakrealmrolespec)</sup></sup>





<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name is a name of composite role.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### KeycloakRealmRole.status
<sup><sup>[↩ Parent](#keycloakrealmrole)</sup></sup>



KeycloakRealmRoleStatus defines the observed state of KeycloakRealmRole.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>failureCount</b></td>
        <td>integer</td>
        <td>
          <br/>
          <br/>
            <i>Format</i>: int64<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>id</b></td>
        <td>string</td>
        <td>
          ID is a role ID.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>value</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>

## KeycloakRealm
<sup><sup>[↩ Parent](#v1edpepamcomv1 )</sup></sup>






KeycloakRealm is the Schema for the keycloak realms API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
      <td><b>apiVersion</b></td>
      <td>string</td>
      <td>v1.edp.epam.com/v1</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b>kind</b></td>
      <td>string</td>
      <td>KeycloakRealm</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b><a href="https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.27/#objectmeta-v1-meta">metadata</a></b></td>
      <td>object</td>
      <td>Refer to the Kubernetes API documentation for the fields of the `metadata` field.</td>
      <td>true</td>
      </tr><tr>
        <td><b><a href="#keycloakrealmspec">spec</a></b></td>
        <td>object</td>
        <td>
          KeycloakRealmSpec defines the desired state of KeycloakRealm.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#keycloakrealmstatus">status</a></b></td>
        <td>object</td>
        <td>
          KeycloakRealmStatus defines the observed state of KeycloakRealm.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakRealm.spec
<sup><sup>[↩ Parent](#keycloakrealm)</sup></sup>



KeycloakRealmSpec defines the desired state of KeycloakRealm.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#keycloakrealmspeckeycloakref">keycloakRef</a></b></td>
        <td>object</td>
        <td>
          KeycloakRef is reference to Keycloak custom resource.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>realmName</b></td>
        <td>string</td>
        <td>
          RealmName specifies the name of the realm.
The master realm is never deleted from Keycloak; removing its custom resource only stops managing it.<br/>
          <br/>
            <i>Validations</i>:<li>self == oldSelf: Value is immutable</li>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>browserFlow</b></td>
        <td>string</td>
        <td>
          BrowserFlow is the alias of the top-level flow bound as the realm's browser flow.
Unset or empty leaves the binding unchanged. Removing the field does not restore the built-in flow;
set the alias `browser` to rebind it.
The flow must exist as a top-level flow: a KeycloakAuthFlow with topLevel true, or a built-in flow.
While any changed binding names a missing flow, no flow binding of the realm changes.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>browserSecurityHeaders</b></td>
        <td>map[string]string</td>
        <td>
          BrowserSecurityHeaders is a map of security headers to apply to HTTP responses from the realm's browser clients.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#keycloakrealmspecbruteforcedetection">bruteForceDetection</a></b></td>
        <td>object</td>
        <td>
          BruteForceDetection configures brute force attack detection for the realm.
The realm's "Brute Force Mode" is derived from a combination of fields on this struct rather than being a single value:
Disabled - BruteForceProtected is false.
Lockout permanently - BruteForceProtected is true and PermanentLockout is true.
Lockout temporarily - BruteForceProtected is true, PermanentLockout is false, and MaxTemporaryLockouts is 0 or unset.
Lockout permanently after temporary lockout - BruteForceProtected is true, PermanentLockout is false, and MaxTemporaryLockouts is greater than 0.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>clientAuthenticationFlow</b></td>
        <td>string</td>
        <td>
          ClientAuthenticationFlow is the alias of the top-level flow bound as the realm's client authentication flow.
The flow must have providerId client-flow, like the built-in `clients` flow; neither Keycloak nor the
operator checks the type when binding.
Unset or empty leaves the binding unchanged. Removing the field does not restore the built-in flow;
set the alias `clients` to rebind it.
The flow must exist as a top-level flow: a KeycloakAuthFlow with topLevel true, or a built-in flow.
While any changed binding names a missing flow, no flow binding of the realm changes.
A top-level KeycloakAuthFlow bound here cannot be deleted until another flow is bound.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>directGrantFlow</b></td>
        <td>string</td>
        <td>
          DirectGrantFlow is the alias of the top-level flow bound as the realm's direct grant flow.
Unset or empty leaves the binding unchanged. Removing the field does not restore the built-in flow;
set the alias `direct grant` to rebind it.
The flow must exist as a top-level flow: a KeycloakAuthFlow with topLevel true, or a built-in flow.
While any changed binding names a missing flow, no flow binding of the realm changes.
A top-level KeycloakAuthFlow bound here cannot be deleted until another flow is bound.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>displayHtmlName</b></td>
        <td>string</td>
        <td>
          DisplayHTMLName name to render in the UI.
Set to an empty string to clear the value in Keycloak.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>displayName</b></td>
        <td>string</td>
        <td>
          DisplayName is the display name of the realm.
Set to an empty string to clear the value in Keycloak.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>dockerAuthenticationFlow</b></td>
        <td>string</td>
        <td>
          DockerAuthenticationFlow is the alias of the top-level flow bound as the realm's Docker authentication flow.
Unset or empty leaves the binding unchanged. Removing the field does not restore the built-in flow;
set the alias `docker auth` to rebind it.
The flow must exist as a top-level flow: a KeycloakAuthFlow with topLevel true, or a built-in flow.
While any changed binding names a missing flow, no flow binding of the realm changes.
A top-level KeycloakAuthFlow bound here cannot be deleted until another flow is bound.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>firstBrokerLoginFlow</b></td>
        <td>string</td>
        <td>
          FirstBrokerLoginFlow is the alias of the top-level flow bound as the realm's first broker login flow.
Unset or empty leaves the binding unchanged. Removing the field does not restore the built-in flow;
set the alias `first broker login` to rebind it.
The flow must exist as a top-level flow: a KeycloakAuthFlow with topLevel true, or a built-in flow.
While any changed binding names a missing flow, no flow binding of the realm changes.
A top-level KeycloakAuthFlow bound here cannot be deleted until another flow is bound.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>frontendUrl</b></td>
        <td>string</td>
        <td>
          FrontendURL Set the frontend URL for the realm. Use in combination with the default hostname provider to override the base URL for frontend requests for a specific realm.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>id</b></td>
        <td>string</td>
        <td>
          ID is the ID of the realm.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#keycloakrealmspeclocalization">localization</a></b></td>
        <td>object</td>
        <td>
          Localization configures supported/default locales and custom message bundles (realm export field `localizationTexts`).<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#keycloakrealmspeclogin">login</a></b></td>
        <td>object</td>
        <td>
          Login settings for the realm.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>organizationsEnabled</b></td>
        <td>boolean</td>
        <td>
          OrganizationsEnabled enables Keycloak Organizations feature for this realm.
When enabled, this realm can support Organization resources for multi-tenant scenarios,
identity provider groupings, and domain-based user routing.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#keycloakrealmspecpasswordpolicyindex">passwordPolicy</a></b></td>
        <td>[]object</td>
        <td>
          PasswordPolicies is a list of password policies to apply to the realm.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#keycloakrealmspecrealmeventconfig">realmEventConfig</a></b></td>
        <td>object</td>
        <td>
          RealmEventConfig is the configuration for events in the realm.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>registrationFlow</b></td>
        <td>string</td>
        <td>
          RegistrationFlow is the alias of the top-level flow bound as the realm's registration flow.
Unset or empty leaves the binding unchanged. Removing the field does not restore the built-in flow;
set the alias `registration` to rebind it.
The flow must exist as a top-level flow: a KeycloakAuthFlow with topLevel true, or a built-in flow.
While any changed binding names a missing flow, no flow binding of the realm changes.
A top-level KeycloakAuthFlow bound here cannot be deleted until another flow is bound.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>resetCredentialsFlow</b></td>
        <td>string</td>
        <td>
          ResetCredentialsFlow is the alias of the top-level flow bound as the realm's reset credentials flow.
Unset or empty leaves the binding unchanged. Removing the field does not restore the built-in flow;
set the alias `reset credentials` to rebind it.
The flow must exist as a top-level flow: a KeycloakAuthFlow with topLevel true, or a built-in flow.
While any changed binding names a missing flow, no flow binding of the realm changes.
A top-level KeycloakAuthFlow bound here cannot be deleted until another flow is bound.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#keycloakrealmspecsessions">sessions</a></b></td>
        <td>object</td>
        <td>
          Sessions defines the session settings for the realm.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#keycloakrealmspecsmtp">smtp</a></b></td>
        <td>object</td>
        <td>
          Smtp is the configuration for email in the realm.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#keycloakrealmspecthemes">themes</a></b></td>
        <td>object</td>
        <td>
          Themes is a map of themes to apply to the realm.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#keycloakrealmspectokensettings">tokenSettings</a></b></td>
        <td>object</td>
        <td>
          TokenSettings is the configuration for tokens in the realm.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#keycloakrealmspecuserprofileconfig">userProfileConfig</a></b></td>
        <td>object</td>
        <td>
          UserProfileConfig is the configuration for user profiles in the realm.
Attributes and groups will be added to the current realm configuration.
Deletion of attributes and groups is not supported.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#keycloakrealmspecusersindex">users</a></b></td>
        <td>[]object</td>
        <td>
          Users is a list of users to create in the realm.
Roles listed in users[].realmRoles are created only when the operator creates the realm;
on an existing realm each role must already exist.

Deprecated: use KeycloakRealmUser and KeycloakRealmRole instead. This field will be removed
in a future API version. Do not manage the same user with both; their role syncs undo each other.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakRealm.spec.keycloakRef
<sup><sup>[↩ Parent](#keycloakrealmspec)</sup></sup>



KeycloakRef is reference to Keycloak custom resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name specifies the name of the Keycloak resource.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>kind</b></td>
        <td>enum</td>
        <td>
          Kind specifies the kind of the Keycloak resource.<br/>
          <br/>
            <i>Enum</i>: Keycloak, ClusterKeycloak<br/>
            <i>Default</i>: Keycloak<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakRealm.spec.bruteForceDetection
<sup><sup>[↩ Parent](#keycloakrealmspec)</sup></sup>



BruteForceDetection configures brute force attack detection for the realm.
The realm's "Brute Force Mode" is derived from a combination of fields on this struct rather than being a single value:
Disabled - BruteForceProtected is false.
Lockout permanently - BruteForceProtected is true and PermanentLockout is true.
Lockout temporarily - BruteForceProtected is true, PermanentLockout is false, and MaxTemporaryLockouts is 0 or unset.
Lockout permanently after temporary lockout - BruteForceProtected is true, PermanentLockout is false, and MaxTemporaryLockouts is greater than 0.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>bruteForceProtected</b></td>
        <td>boolean</td>
        <td>
          BruteForceProtected enables/disables brute force detection for the realm.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>bruteForceStrategy</b></td>
        <td>enum</td>
        <td>
          BruteForceStrategy determines how the failure count and wait time are calculated once detection triggers.<br/>
          <br/>
            <i>Enum</i>: LINEAR, MULTIPLE<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>failureFactor</b></td>
        <td>integer</td>
        <td>
          FailureFactor is the number of login failures before an account is locked out.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>maxDeltaTimeSeconds</b></td>
        <td>integer</td>
        <td>
          MaxDeltaTimeSeconds is the time period, in seconds, over which failures are tracked before the counter resets.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>maxFailureWaitSeconds</b></td>
        <td>integer</td>
        <td>
          MaxFailureWaitSeconds is the max time, in seconds, a user is locked out for.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>maxTemporaryLockouts</b></td>
        <td>integer</td>
        <td>
          MaxTemporaryLockouts is the number of temporary lockouts allowed before the account is locked out permanently.
A value of 0 disables permanent lockout after temporary lockouts.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>minimumQuickLoginWaitSeconds</b></td>
        <td>integer</td>
        <td>
          MinimumQuickLoginWaitSeconds is the wait time applied when a "quick" failure occurs (a failure soon after the previous one).<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>permanentLockout</b></td>
        <td>boolean</td>
        <td>
          PermanentLockout locks a user out permanently once the failure threshold is exceeded, requiring admin intervention to unlock.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>quickLoginCheckMilliSeconds</b></td>
        <td>integer</td>
        <td>
          QuickLoginCheckMilliSeconds is the time window, in milliseconds, within which a login failure is considered a "quick" failure.<br/>
          <br/>
            <i>Format</i>: int64<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>waitIncrementSeconds</b></td>
        <td>integer</td>
        <td>
          WaitIncrementSeconds is the amount of time added to the lockout wait for each subsequent failure.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakRealm.spec.localization
<sup><sup>[↩ Parent](#keycloakrealmspec)</sup></sup>



Localization configures supported/default locales and custom message bundles (realm export field `localizationTexts`).

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>defaultLocale</b></td>
        <td>string</td>
        <td>
          DefaultLocale is the realm default locale tag.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>internationalizationEnabled</b></td>
        <td>boolean</td>
        <td>
          InternationalizationEnabled enables the realm internationalization feature.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>localizationTexts</b></td>
        <td>map[string]map[string]string</td>
        <td>
          LocalizationTexts maps locale code to message key → translated text (same shape as Keycloak `localizationTexts` in a realm export).<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>supportedLocales</b></td>
        <td>[]string</td>
        <td>
          SupportedLocales lists locale tags offered to users (BCP 47).<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakRealm.spec.login
<sup><sup>[↩ Parent](#keycloakrealmspec)</sup></sup>



Login settings for the realm.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>duplicateEmails</b></td>
        <td>boolean</td>
        <td>
          DuplicateEmails allows multiple users to have the same email address.<br/>
          <br/>
            <i>Default</i>: false<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>editUsername</b></td>
        <td>boolean</td>
        <td>
          EditUsername allows to edit username.<br/>
          <br/>
            <i>Default</i>: false<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>emailAsUsername</b></td>
        <td>boolean</td>
        <td>
          EmailAsUsername allows users to set email as username.<br/>
          <br/>
            <i>Default</i>: false<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>forgotPassword</b></td>
        <td>boolean</td>
        <td>
          ForgotPassword shows a link on the login page for users who have forgotten their credentials.<br/>
          <br/>
            <i>Default</i>: false<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>loginWithEmail</b></td>
        <td>boolean</td>
        <td>
          LoginWithEmail allows users to log in with their email address.<br/>
          <br/>
            <i>Default</i>: true<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>rememberMe</b></td>
        <td>boolean</td>
        <td>
          RememberMe shows checkbox on the login page to allow the user to remain logged in between browser restarts until the session expires.<br/>
          <br/>
            <i>Default</i>: false<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>userRegistration</b></td>
        <td>boolean</td>
        <td>
          UserRegistration enables/disables the registration page. A link for registration will show on the login page too.<br/>
          <br/>
            <i>Default</i>: false<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>verifyEmail</b></td>
        <td>boolean</td>
        <td>
          VerifyEmail requires user to verify their email address after initial login or after address changes are submitted.<br/>
          <br/>
            <i>Default</i>: false<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakRealm.spec.passwordPolicy[index]
<sup><sup>[↩ Parent](#keycloakrealmspec)</sup></sup>



PasswordPolicy defines a single password policy rule for a realm.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>type</b></td>
        <td>string</td>
        <td>
          Type of password policy.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>value</b></td>
        <td>string</td>
        <td>
          Value of password policy.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### KeycloakRealm.spec.realmEventConfig
<sup><sup>[↩ Parent](#keycloakrealmspec)</sup></sup>



RealmEventConfig is the configuration for events in the realm.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>adminEventsDetailsEnabled</b></td>
        <td>boolean</td>
        <td>
          AdminEventsDetailsEnabled indicates whether to enable detailed admin events.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>adminEventsEnabled</b></td>
        <td>boolean</td>
        <td>
          AdminEventsEnabled indicates whether to enable admin events.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>adminEventsExpiration</b></td>
        <td>integer</td>
        <td>
          AdminEventsExpiration sets the expiration for events in seconds.
Expired events are periodically deleted from the database.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>enabledEventTypes</b></td>
        <td>[]string</td>
        <td>
          EnabledEventTypes is a list of event types to enable.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>eventsEnabled</b></td>
        <td>boolean</td>
        <td>
          EventsEnabled indicates whether to enable events.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>eventsExpiration</b></td>
        <td>integer</td>
        <td>
          EventsExpiration is the number of seconds after which events expire.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>eventsListeners</b></td>
        <td>[]string</td>
        <td>
          EventsListeners is a list of event listeners to enable.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakRealm.spec.sessions
<sup><sup>[↩ Parent](#keycloakrealmspec)</sup></sup>



Sessions defines the session settings for the realm.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#keycloakrealmspecsessionsssologinsettings">ssoLoginSettings</a></b></td>
        <td>object</td>
        <td>
          SSOLoginSettings defines the SSO login settings for the realm.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#keycloakrealmspecsessionsssoofflinesessionsettings">ssoOfflineSessionSettings</a></b></td>
        <td>object</td>
        <td>
          SSOOfflineSessionSettings defines the SSO offline session settings for the realm.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#keycloakrealmspecsessionsssosessionsettings">ssoSessionSettings</a></b></td>
        <td>object</td>
        <td>
          SSOSessionSettings defines the SSO session settings for the realm.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakRealm.spec.sessions.ssoLoginSettings
<sup><sup>[↩ Parent](#keycloakrealmspecsessions)</sup></sup>



SSOLoginSettings defines the SSO login settings for the realm.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>accessCodeLifespanLogin</b></td>
        <td>integer</td>
        <td>
          AccessCodeLifespanLogin represents the max time a user has to complete a login. This is recommended to be relatively long, such as 30 minutes or more.<br/>
          <br/>
            <i>Default</i>: 1800<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>accessCodeLifespanUserAction</b></td>
        <td>integer</td>
        <td>
          AccessCodeLifespanUserAction represents the max time a user has to complete login related actions like update password or configure totp. This is recommended to be relatively long, such as 5 minutes or more.<br/>
          <br/>
            <i>Default</i>: 300<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakRealm.spec.sessions.ssoOfflineSessionSettings
<sup><sup>[↩ Parent](#keycloakrealmspecsessions)</sup></sup>



SSOOfflineSessionSettings defines the SSO offline session settings for the realm.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>idleTimeout</b></td>
        <td>integer</td>
        <td>
          IdleTimeout represents the time an offline session is allowed to be idle before it expires.
You need to use offline token to refresh at least once within this period; otherwise offline session will expire.<br/>
          <br/>
            <i>Default</i>: 2592000<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>maxLifespan</b></td>
        <td>integer</td>
        <td>
          MaxLifespan represents the max time before an offline session is expired regardless of activity.<br/>
          <br/>
            <i>Default</i>: 5184000<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>maxLifespanEnabled</b></td>
        <td>boolean</td>
        <td>
          MaxLifespanEnabled enables the offline session maximum lifetime.<br/>
          <br/>
            <i>Default</i>: false<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakRealm.spec.sessions.ssoSessionSettings
<sup><sup>[↩ Parent](#keycloakrealmspecsessions)</sup></sup>



SSOSessionSettings defines the SSO session settings for the realm.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>idleTimeout</b></td>
        <td>integer</td>
        <td>
          IdleTimeout represents the time a session is allowed to be idle before it expires.
Tokens and browser sessions are invalidated when a session is expired.<br/>
          <br/>
            <i>Default</i>: 1800<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>idleTimeoutRememberMe</b></td>
        <td>integer</td>
        <td>
          IdleTimeoutRememberMe represents the time a session is allowed to be idle before it expires.
Tokens and browser sessions are invalidated when a session is expired.
If not set it uses the standard ssoSessionIdle value.<br/>
          <br/>
            <i>Default</i>: 0<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>maxLifespan</b></td>
        <td>integer</td>
        <td>
          MaxLifespan represents the max time before a session is expired.
Tokens and browser sessions are invalidated when a session is expired.<br/>
          <br/>
            <i>Default</i>: 36000<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>maxLifespanRememberMe</b></td>
        <td>integer</td>
        <td>
          MaxLifespanRememberMe represents the max time before a session is expired when a user has set the remember me option.
Tokens and browser sessions are invalidated when a session is expired.
If not set it uses the standard ssoSessionMax value.<br/>
          <br/>
            <i>Default</i>: 0<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakRealm.spec.smtp
<sup><sup>[↩ Parent](#keycloakrealmspec)</sup></sup>



Smtp is the configuration for email in the realm.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#keycloakrealmspecsmtpconnection">connection</a></b></td>
        <td>object</td>
        <td>
          Connection specifies the email connection configuration.<br/>
          <br/>
            <i>Validations</i>:<li>has(self.host) != has(self.hostRef): exactly one of host or hostRef must be set</li><li>!(has(self.port) && has(self.portRef)): port and portRef are mutually exclusive</li>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#keycloakrealmspecsmtptemplate">template</a></b></td>
        <td>object</td>
        <td>
          Template specifies the email template configuration.<br/>
          <br/>
            <i>Validations</i>:<li>has(self.from) != has(self.fromRef): exactly one of from or fromRef must be set</li>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### KeycloakRealm.spec.smtp.connection
<sup><sup>[↩ Parent](#keycloakrealmspecsmtp)</sup></sup>



Connection specifies the email connection configuration.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#keycloakrealmspecsmtpconnectionauthentication">authentication</a></b></td>
        <td>object</td>
        <td>
          Authentication specifies the email authentication configuration.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>enableSSL</b></td>
        <td>boolean</td>
        <td>
          EnableSSL specifies if SSL is enabled.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>enableStartTLS</b></td>
        <td>boolean</td>
        <td>
          EnableStartTLS specifies if StartTLS is enabled.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>host</b></td>
        <td>string</td>
        <td>
          Host specifies the email server host.
Set either host or hostRef.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#keycloakrealmspecsmtpconnectionhostref">hostRef</a></b></td>
        <td>object</td>
        <td>
          HostRef reads the email server host from a key in a ConfigMap or a Secret.
Set either host or hostRef. The resolved value is checked against the allowed
destination hosts like host.<br/>
          <br/>
            <i>Validations</i>:<li>has(self.configMapKeyRef) != has(self.secretKeyRef): exactly one of configMapKeyRef or secretKeyRef must be set</li>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>port</b></td>
        <td>integer</td>
        <td>
          Port specifies the email server port.
If neither port nor portRef is set, Keycloak uses 465 when SSL is enabled and 25 otherwise.
Set it explicitly for STARTTLS submission, typically 587.<br/>
          <br/>
            <i>Minimum</i>: 1<br/>
            <i>Maximum</i>: 65535<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#keycloakrealmspecsmtpconnectionportref">portRef</a></b></td>
        <td>object</td>
        <td>
          PortRef reads the email server port from a key in a ConfigMap or a Secret.
The value must be a decimal number from 1 to 65535. Mutually exclusive with port.<br/>
          <br/>
            <i>Validations</i>:<li>has(self.configMapKeyRef) != has(self.secretKeyRef): exactly one of configMapKeyRef or secretKeyRef must be set</li>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakRealm.spec.smtp.connection.authentication
<sup><sup>[↩ Parent](#keycloakrealmspecsmtpconnection)</sup></sup>



Authentication specifies the email authentication configuration.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#keycloakrealmspecsmtpconnectionauthenticationpassword">password</a></b></td>
        <td>object</td>
        <td>
          Password specifies login password.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#keycloakrealmspecsmtpconnectionauthenticationusername">username</a></b></td>
        <td>object</td>
        <td>
          Username specifies login username.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### KeycloakRealm.spec.smtp.connection.authentication.password
<sup><sup>[↩ Parent](#keycloakrealmspecsmtpconnectionauthentication)</sup></sup>



Password specifies login password.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#keycloakrealmspecsmtpconnectionauthenticationpasswordconfigmapkeyref">configMapKeyRef</a></b></td>
        <td>object</td>
        <td>
          Selects a key of a ConfigMap.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#keycloakrealmspecsmtpconnectionauthenticationpasswordsecretkeyref">secretKeyRef</a></b></td>
        <td>object</td>
        <td>
          Selects a key of a secret.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakRealm.spec.smtp.connection.authentication.password.configMapKeyRef
<sup><sup>[↩ Parent](#keycloakrealmspecsmtpconnectionauthenticationpassword)</sup></sup>



Selects a key of a ConfigMap.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>key</b></td>
        <td>string</td>
        <td>
          The key to select.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the referent.
This field is effectively required, but due to backwards compatibility is
allowed to be empty. Instances of this type with an empty value here are
almost certainly wrong.
More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names<br/>
          <br/>
            <i>Default</i>: <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakRealm.spec.smtp.connection.authentication.password.secretKeyRef
<sup><sup>[↩ Parent](#keycloakrealmspecsmtpconnectionauthenticationpassword)</sup></sup>



Selects a key of a secret.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>key</b></td>
        <td>string</td>
        <td>
          The key of the secret to select from.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the referent.
This field is effectively required, but due to backwards compatibility is
allowed to be empty. Instances of this type with an empty value here are
almost certainly wrong.
More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names<br/>
          <br/>
            <i>Default</i>: <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakRealm.spec.smtp.connection.authentication.username
<sup><sup>[↩ Parent](#keycloakrealmspecsmtpconnectionauthentication)</sup></sup>



Username specifies login username.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#keycloakrealmspecsmtpconnectionauthenticationusernameconfigmapkeyref">configMapKeyRef</a></b></td>
        <td>object</td>
        <td>
          Selects a key of a ConfigMap.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#keycloakrealmspecsmtpconnectionauthenticationusernamesecretkeyref">secretKeyRef</a></b></td>
        <td>object</td>
        <td>
          Selects a key of a secret.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>value</b></td>
        <td>string</td>
        <td>
          Directly specifies a value.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakRealm.spec.smtp.connection.authentication.username.configMapKeyRef
<sup><sup>[↩ Parent](#keycloakrealmspecsmtpconnectionauthenticationusername)</sup></sup>



Selects a key of a ConfigMap.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>key</b></td>
        <td>string</td>
        <td>
          The key to select.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the referent.
This field is effectively required, but due to backwards compatibility is
allowed to be empty. Instances of this type with an empty value here are
almost certainly wrong.
More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names<br/>
          <br/>
            <i>Default</i>: <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakRealm.spec.smtp.connection.authentication.username.secretKeyRef
<sup><sup>[↩ Parent](#keycloakrealmspecsmtpconnectionauthenticationusername)</sup></sup>



Selects a key of a secret.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>key</b></td>
        <td>string</td>
        <td>
          The key of the secret to select from.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the referent.
This field is effectively required, but due to backwards compatibility is
allowed to be empty. Instances of this type with an empty value here are
almost certainly wrong.
More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names<br/>
          <br/>
            <i>Default</i>: <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakRealm.spec.smtp.connection.hostRef
<sup><sup>[↩ Parent](#keycloakrealmspecsmtpconnection)</sup></sup>



HostRef reads the email server host from a key in a ConfigMap or a Secret.
Set either host or hostRef. The resolved value is checked against the allowed
destination hosts like host.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#keycloakrealmspecsmtpconnectionhostrefconfigmapkeyref">configMapKeyRef</a></b></td>
        <td>object</td>
        <td>
          Selects a key of a ConfigMap.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#keycloakrealmspecsmtpconnectionhostrefsecretkeyref">secretKeyRef</a></b></td>
        <td>object</td>
        <td>
          Selects a key of a secret.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakRealm.spec.smtp.connection.hostRef.configMapKeyRef
<sup><sup>[↩ Parent](#keycloakrealmspecsmtpconnectionhostref)</sup></sup>



Selects a key of a ConfigMap.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>key</b></td>
        <td>string</td>
        <td>
          The key to select.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the referent.
This field is effectively required, but due to backwards compatibility is
allowed to be empty. Instances of this type with an empty value here are
almost certainly wrong.
More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names<br/>
          <br/>
            <i>Default</i>: <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakRealm.spec.smtp.connection.hostRef.secretKeyRef
<sup><sup>[↩ Parent](#keycloakrealmspecsmtpconnectionhostref)</sup></sup>



Selects a key of a secret.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>key</b></td>
        <td>string</td>
        <td>
          The key of the secret to select from.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the referent.
This field is effectively required, but due to backwards compatibility is
allowed to be empty. Instances of this type with an empty value here are
almost certainly wrong.
More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names<br/>
          <br/>
            <i>Default</i>: <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakRealm.spec.smtp.connection.portRef
<sup><sup>[↩ Parent](#keycloakrealmspecsmtpconnection)</sup></sup>



PortRef reads the email server port from a key in a ConfigMap or a Secret.
The value must be a decimal number from 1 to 65535. Mutually exclusive with port.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#keycloakrealmspecsmtpconnectionportrefconfigmapkeyref">configMapKeyRef</a></b></td>
        <td>object</td>
        <td>
          Selects a key of a ConfigMap.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#keycloakrealmspecsmtpconnectionportrefsecretkeyref">secretKeyRef</a></b></td>
        <td>object</td>
        <td>
          Selects a key of a secret.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakRealm.spec.smtp.connection.portRef.configMapKeyRef
<sup><sup>[↩ Parent](#keycloakrealmspecsmtpconnectionportref)</sup></sup>



Selects a key of a ConfigMap.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>key</b></td>
        <td>string</td>
        <td>
          The key to select.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the referent.
This field is effectively required, but due to backwards compatibility is
allowed to be empty. Instances of this type with an empty value here are
almost certainly wrong.
More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names<br/>
          <br/>
            <i>Default</i>: <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakRealm.spec.smtp.connection.portRef.secretKeyRef
<sup><sup>[↩ Parent](#keycloakrealmspecsmtpconnectionportref)</sup></sup>



Selects a key of a secret.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>key</b></td>
        <td>string</td>
        <td>
          The key of the secret to select from.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the referent.
This field is effectively required, but due to backwards compatibility is
allowed to be empty. Instances of this type with an empty value here are
almost certainly wrong.
More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names<br/>
          <br/>
            <i>Default</i>: <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakRealm.spec.smtp.template
<sup><sup>[↩ Parent](#keycloakrealmspecsmtp)</sup></sup>



Template specifies the email template configuration.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>envelopeFrom</b></td>
        <td>string</td>
        <td>
          EnvelopeFrom is an email address used for bounces .<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>from</b></td>
        <td>string</td>
        <td>
          From specifies the sender email address.
Set either from or fromRef.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>fromDisplayName</b></td>
        <td>string</td>
        <td>
          FromDisplayName specifies the sender display for sender email address.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#keycloakrealmspecsmtptemplatefromref">fromRef</a></b></td>
        <td>object</td>
        <td>
          FromRef reads the sender email address from a key in a ConfigMap or a Secret.
Set either from or fromRef.<br/>
          <br/>
            <i>Validations</i>:<li>has(self.configMapKeyRef) != has(self.secretKeyRef): exactly one of configMapKeyRef or secretKeyRef must be set</li>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>replyTo</b></td>
        <td>string</td>
        <td>
          ReplyTo specifies the reply-to email address.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>replyToDisplayName</b></td>
        <td>string</td>
        <td>
          ReplyToDisplayName specifies display name for reply-to email address.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakRealm.spec.smtp.template.fromRef
<sup><sup>[↩ Parent](#keycloakrealmspecsmtptemplate)</sup></sup>



FromRef reads the sender email address from a key in a ConfigMap or a Secret.
Set either from or fromRef.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#keycloakrealmspecsmtptemplatefromrefconfigmapkeyref">configMapKeyRef</a></b></td>
        <td>object</td>
        <td>
          Selects a key of a ConfigMap.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#keycloakrealmspecsmtptemplatefromrefsecretkeyref">secretKeyRef</a></b></td>
        <td>object</td>
        <td>
          Selects a key of a secret.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakRealm.spec.smtp.template.fromRef.configMapKeyRef
<sup><sup>[↩ Parent](#keycloakrealmspecsmtptemplatefromref)</sup></sup>



Selects a key of a ConfigMap.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>key</b></td>
        <td>string</td>
        <td>
          The key to select.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the referent.
This field is effectively required, but due to backwards compatibility is
allowed to be empty. Instances of this type with an empty value here are
almost certainly wrong.
More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names<br/>
          <br/>
            <i>Default</i>: <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakRealm.spec.smtp.template.fromRef.secretKeyRef
<sup><sup>[↩ Parent](#keycloakrealmspecsmtptemplatefromref)</sup></sup>



Selects a key of a secret.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>key</b></td>
        <td>string</td>
        <td>
          The key of the secret to select from.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the referent.
This field is effectively required, but due to backwards compatibility is
allowed to be empty. Instances of this type with an empty value here are
almost certainly wrong.
More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names<br/>
          <br/>
            <i>Default</i>: <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakRealm.spec.themes
<sup><sup>[↩ Parent](#keycloakrealmspec)</sup></sup>



Themes is a map of themes to apply to the realm.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>accountTheme</b></td>
        <td>string</td>
        <td>
          AccountTheme specifies the account theme to use for the realm.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>adminConsoleTheme</b></td>
        <td>string</td>
        <td>
          AdminConsoleTheme specifies the admin console theme to use for the realm.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>emailTheme</b></td>
        <td>string</td>
        <td>
          EmailTheme specifies the email theme to use for the realm.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>internationalizationEnabled</b></td>
        <td>boolean</td>
        <td>
          InternationalizationEnabled indicates whether to enable internationalization.

Deprecated: use spec.localization.internationalizationEnabled instead. This field duplicates
that setting and will be removed in a future API version. If both are set, spec.localization wins.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>loginTheme</b></td>
        <td>string</td>
        <td>
          LoginTheme specifies the login theme to use for the realm.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakRealm.spec.tokenSettings
<sup><sup>[↩ Parent](#keycloakrealmspec)</sup></sup>



TokenSettings is the configuration for tokens in the realm.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>accessCodeLifespan</b></td>
        <td>integer</td>
        <td>
          AccessCodeLifespan specifies max time(in seconds)a client has to finish the access token protocol.
This should normally be 1 minute.<br/>
          <br/>
            <i>Default</i>: 60<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>accessToken</b></td>
        <td>integer</td>
        <td>
          AccessTokenLifespanForImplicitFlow specifies max time(in seconds) before an access token is expired for implicit flow.<br/>
          <br/>
            <i>Default</i>: 900<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>accessTokenLifespan</b></td>
        <td>integer</td>
        <td>
          AccessTokenLifespan specifies max time(in seconds) before an access token is expired.
This value is recommended to be short relative to the SSO timeout.<br/>
          <br/>
            <i>Default</i>: 300<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>actionTokenGeneratedByAdminLifespan</b></td>
        <td>integer</td>
        <td>
          ActionTokenGeneratedByAdminLifespan specifies max time(in seconds) before an action permit sent to a user by administrator is expired.
This value is recommended to be long to allow administrators to send e-mails for users that are currently offline.
The default timeout can be overridden immediately before issuing the token.<br/>
          <br/>
            <i>Default</i>: 43200<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>actionTokenGeneratedByUserLifespan</b></td>
        <td>integer</td>
        <td>
          AccessCodeLifespanUserAction specifies max time(in seconds) before an action permit sent by a user (such as a forgot password e-mail) is expired.
This value is recommended to be short because it's expected that the user would react to self-created action quickly.<br/>
          <br/>
            <i>Default</i>: 300<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>defaultSignatureAlgorithm</b></td>
        <td>enum</td>
        <td>
          DefaultSignatureAlgorithm specifies the default algorithm used to sign tokens for the realm<br/>
          <br/>
            <i>Enum</i>: ES256, ES384, ES512, EdDSA, HS256, HS384, HS512, PS256, PS384, PS512, RS256, RS384, RS512<br/>
            <i>Default</i>: RS256<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>refreshTokenMaxReuse</b></td>
        <td>integer</td>
        <td>
          RefreshTokenMaxReuse specifies maximum number of times a refresh token can be reused.
When a different token is used, revocation is immediate.<br/>
          <br/>
            <i>Default</i>: 0<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>revokeRefreshToken</b></td>
        <td>boolean</td>
        <td>
          RevokeRefreshToken if enabled a refresh token can only be used up to 'refreshTokenMaxReuse' and
is revoked when a different token is used.
Otherwise, refresh tokens are not revoked when used and can be used multiple times.<br/>
          <br/>
            <i>Default</i>: false<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakRealm.spec.userProfileConfig
<sup><sup>[↩ Parent](#keycloakrealmspec)</sup></sup>



UserProfileConfig is the configuration for user profiles in the realm.
Attributes and groups will be added to the current realm configuration.
Deletion of attributes and groups is not supported.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#keycloakrealmspecuserprofileconfigattributesindex">attributes</a></b></td>
        <td>[]object</td>
        <td>
          Attributes specifies the list of user profile attributes.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#keycloakrealmspecuserprofileconfiggroupsindex">groups</a></b></td>
        <td>[]object</td>
        <td>
          Groups specifies the list of user profile groups.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>unmanagedAttributePolicy</b></td>
        <td>string</td>
        <td>
          UnmanagedAttributePolicy are user attributes not explicitly defined in the user profile configuration.
Empty value means that unmanaged attributes are disabled.
Possible values:
ENABLED - unmanaged attributes are allowed.
ADMIN_VIEW - unmanaged attributes are read-only and only available through the administration console and API.
ADMIN_EDIT - unmanaged attributes can be managed only through the administration console and API.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakRealm.spec.userProfileConfig.attributes[index]
<sup><sup>[↩ Parent](#keycloakrealmspecuserprofileconfig)</sup></sup>





<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the user attribute, used to uniquely identify an attribute.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>annotations</b></td>
        <td>map[string]string</td>
        <td>
          Annotations specifies the annotations for the attribute.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>displayName</b></td>
        <td>string</td>
        <td>
          Display name for the attribute.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>group</b></td>
        <td>string</td>
        <td>
          Group to which the attribute belongs.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>multivalued</b></td>
        <td>boolean</td>
        <td>
          Multivalued specifies if this attribute supports multiple values.
This setting is an indicator and does not enable any validation<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#keycloakrealmspecuserprofileconfigattributesindexpermissions">permissions</a></b></td>
        <td>object</td>
        <td>
          Permissions specifies the permissions for the attribute.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#keycloakrealmspecuserprofileconfigattributesindexrequired">required</a></b></td>
        <td>object</td>
        <td>
          Required indicates that the attribute must be set by users and administrators.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#keycloakrealmspecuserprofileconfigattributesindexselector">selector</a></b></td>
        <td>object</td>
        <td>
          Selector specifies the scopes for which the attribute is available.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#keycloakrealmspecuserprofileconfigattributesindexvalidationskeykey">validations</a></b></td>
        <td>map[string]map[string]object</td>
        <td>
          Validations specifies the validations for the attribute.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakRealm.spec.userProfileConfig.attributes[index].permissions
<sup><sup>[↩ Parent](#keycloakrealmspecuserprofileconfigattributesindex)</sup></sup>



Permissions specifies the permissions for the attribute.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>edit</b></td>
        <td>[]string</td>
        <td>
          Edit specifies who can edit the attribute.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>view</b></td>
        <td>[]string</td>
        <td>
          View specifies who can view the attribute.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakRealm.spec.userProfileConfig.attributes[index].required
<sup><sup>[↩ Parent](#keycloakrealmspecuserprofileconfigattributesindex)</sup></sup>



Required indicates that the attribute must be set by users and administrators.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>roles</b></td>
        <td>[]string</td>
        <td>
          Roles specifies the roles for whom the attribute is required.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>scopes</b></td>
        <td>[]string</td>
        <td>
          Scopes specifies the scopes when the attribute is required.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakRealm.spec.userProfileConfig.attributes[index].selector
<sup><sup>[↩ Parent](#keycloakrealmspecuserprofileconfigattributesindex)</sup></sup>



Selector specifies the scopes for which the attribute is available.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>scopes</b></td>
        <td>[]string</td>
        <td>
          Scopes specifies the scopes for which the attribute is available.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakRealm.spec.userProfileConfig.attributes[index].validations[key][key]
<sup><sup>[↩ Parent](#keycloakrealmspecuserprofileconfigattributesindex)</sup></sup>





<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>intVal</b></td>
        <td>integer</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>mapVal</b></td>
        <td>map[string]string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>sliceVal</b></td>
        <td>[]string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>stringVal</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakRealm.spec.userProfileConfig.groups[index]
<sup><sup>[↩ Parent](#keycloakrealmspecuserprofileconfig)</sup></sup>





<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name is unique name of the group.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>annotations</b></td>
        <td>map[string]string</td>
        <td>
          Annotations specifies the annotations for the group.
nullable<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>displayDescription</b></td>
        <td>string</td>
        <td>
          DisplayDescription specifies a user-friendly name for the group that should be used when rendering a group of attributes in user-facing forms.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>displayHeader</b></td>
        <td>string</td>
        <td>
          DisplayHeader specifies a text that should be used as a header when rendering user-facing forms.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakRealm.spec.users[index]
<sup><sup>[↩ Parent](#keycloakrealmspec)</sup></sup>





<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>username</b></td>
        <td>string</td>
        <td>
          Username of keycloak user.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>realmRoles</b></td>
        <td>[]string</td>
        <td>
          RealmRoles is a list of roles attached to keycloak user.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakRealm.status
<sup><sup>[↩ Parent](#keycloakrealm)</sup></sup>



KeycloakRealmStatus defines the observed state of KeycloakRealm.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>available</b></td>
        <td>boolean</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>configSecretsHash</b></td>
        <td>string</td>
        <td>
          ConfigSecretsHash is a hash of referenced secret versions from the last successful reconcile; it contains no secret-derived data.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>failureCount</b></td>
        <td>integer</td>
        <td>
          <br/>
          <br/>
            <i>Format</i>: int64<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>id</b></td>
        <td>string</td>
        <td>
          ID is the internal ID Keycloak assigned to the realm; empty until the operator has read the realm from Keycloak.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>observedGeneration</b></td>
        <td>integer</td>
        <td>
          ObservedGeneration is the generation last successfully reconciled to Keycloak.<br/>
          <br/>
            <i>Format</i>: int64<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>value</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>

## KeycloakRealmUser
<sup><sup>[↩ Parent](#v1edpepamcomv1 )</sup></sup>






KeycloakRealmUser is the Schema for the keycloak user API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
      <td><b>apiVersion</b></td>
      <td>string</td>
      <td>v1.edp.epam.com/v1</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b>kind</b></td>
      <td>string</td>
      <td>KeycloakRealmUser</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b><a href="https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.27/#objectmeta-v1-meta">metadata</a></b></td>
      <td>object</td>
      <td>Refer to the Kubernetes API documentation for the fields of the `metadata` field.</td>
      <td>true</td>
      </tr><tr>
        <td><b><a href="#keycloakrealmuserspec">spec</a></b></td>
        <td>object</td>
        <td>
          KeycloakRealmUserSpec defines the desired state of KeycloakRealmUser.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#keycloakrealmuserstatus">status</a></b></td>
        <td>object</td>
        <td>
          KeycloakRealmUserStatus defines the observed state of KeycloakRealmUser.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakRealmUser.spec
<sup><sup>[↩ Parent](#keycloakrealmuser)</sup></sup>



KeycloakRealmUserSpec defines the desired state of KeycloakRealmUser.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#keycloakrealmuserspecrealmref">realmRef</a></b></td>
        <td>object</td>
        <td>
          RealmRef is reference to Realm custom resource.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>username</b></td>
        <td>string</td>
        <td>
          Username is a username in keycloak.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>attributes</b></td>
        <td>map[string]string</td>
        <td>
          Attributes is a map of user attributes.
Deprecated: Use AttributesV2 instead.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>attributesV2</b></td>
        <td>map[string][]string</td>
        <td>
          AttributesV2 is a map of user attributes. Each attribute can have multiple values.
Keycloak 24 and later store only attributes the realm user profile allows. Realms created on
Keycloak 24+ allow none by default: set userProfileConfig.unmanagedAttributePolicy to ADMIN_EDIT
or ENABLED on the realm, or declare the attributes in userProfileConfig.attributes.
Values Keycloak did not store as specified are reported in status; removal of a whole attribute is not checked.
locale is stored only when the realm has internationalization enabled.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#keycloakrealmuserspecclientrolesindex">clientRoles</a></b></td>
        <td>[]object</td>
        <td>
          ClientRoles is a list of client roles assigned to user.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>email</b></td>
        <td>string</td>
        <td>
          Email is a user email.
Omitted: the operator does not change the email of an existing user.
Set: written on create and on update. Set to an empty string to clear the value in Keycloak;
an empty string fails when the realm user profile requires the attribute.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>emailVerified</b></td>
        <td>boolean</td>
        <td>
          EmailVerified is a user email verified flag.
Omitted: a new user is created unverified; the operator does not change the flag of an existing user.
Set: written on create, and on update when it differs from Keycloak.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>enabled</b></td>
        <td>boolean</td>
        <td>
          Enabled is a user enabled flag.
Omitted: a new user is created enabled; the operator does not change the flag of an existing user.
Set: written on create, and on update when it differs from Keycloak.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>firstName</b></td>
        <td>string</td>
        <td>
          FirstName is a user first name.
Omitted: the operator does not change the first name of an existing user.
Set: written on create and on update. Set to an empty string to clear the value in Keycloak;
an empty string fails when the realm user profile requires the attribute.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>groups</b></td>
        <td>[]string</td>
        <td>
          Groups is a list of groups assigned to user.
Each entry is either a plain group name (e.g. "developers") or a slash-separated
path (e.g. "/developers", "/parent/child"), where each segment represents a level
in the group hierarchy.
A plain name resolves against top-level groups only, because the Keycloak name search
returns the top-level ancestor of a match. Use a path to reference a nested group.
Omit the field to leave the user's group memberships unmanaged; set it to an empty list
to remove every membership.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>identityProviders</b></td>
        <td>[]string</td>
        <td>
          IdentityProviders is a list of identity providers aliases linked to the user.
Omit the field to leave the links unmanaged. Set it to an empty list to unlink every identity provider.
With reconciliationStrategy addOnly, the listed providers are linked and no link is removed.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>keepResource</b></td>
        <td>boolean</td>
        <td>
          KeepResource, when set to false, results in the deletion of the KeycloakRealmUser Custom Resource (CR)
from the cluster after the corresponding user is created in Keycloak. The user will continue to exist in Keycloak.
When set to true, the CR will not be deleted after processing.<br/>
          <br/>
            <i>Default</i>: true<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>lastName</b></td>
        <td>string</td>
        <td>
          LastName is a user last name.
Omitted: the operator does not change the last name of an existing user.
Set: written on create and on update. Set to an empty string to clear the value in Keycloak;
an empty string fails when the realm user profile requires the attribute.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>password</b></td>
        <td>string</td>
        <td>
          Password is a user password. Allows to keep user password within Custom Resource. For security concerns, it is recommended to use PasswordSecret instead.
Deperecated: use PasswordSecret instead.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#keycloakrealmuserspecpasswordsecret">passwordSecret</a></b></td>
        <td>object</td>
        <td>
          PasswordSecret defines Kubernetes secret Name and Key, which holds User secret.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>reconciliationStrategy</b></td>
        <td>string</td>
        <td>
          ReconciliationStrategy is a strategy for reconciliation. Possible values: full, addOnly.
Default value: full. Both values create the user when it does not exist and update an existing user.
full: a set roles, groups, identityProviders or requiredUserActions list holds exactly its entries,
and so do the roles of each clientRoles entry that sets roles. A non-empty attributesV2 holds exactly its keys.
requiredUserActions keeps UPDATE_PASSWORD held in Keycloak.
addOnly: the listed entries are added and none is removed; attributesV2 values are merged.
Both values: a clientRoles entry without roles and an empty attributesV2 change nothing;
set scalar fields are written.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>requiredUserActions</b></td>
        <td>[]string</td>
        <td>
          RequiredUserActions is a list of actions the user must complete at the next login,
for example CONFIGURE_TOTP, UPDATE_PASSWORD, UPDATE_PROFILE, VERIFY_EMAIL.
Omit the field to leave the user's required actions unmanaged; set it to an empty list to
remove every required action. When set, an action not listed is removed, except UPDATE_PASSWORD held in Keycloak.
With reconciliationStrategy addOnly, the listed actions are added and no action is removed.
A listed action is set again on each reconcile, also after the user completed it.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>roles</b></td>
        <td>[]string</td>
        <td>
          Roles is a list of realm roles assigned to user.
Omit the field to leave the user's realm roles unmanaged; set it to an empty list to
remove every realm role.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakRealmUser.spec.realmRef
<sup><sup>[↩ Parent](#keycloakrealmuserspec)</sup></sup>



RealmRef is reference to Realm custom resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name specifies the name of the Keycloak resource.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>kind</b></td>
        <td>enum</td>
        <td>
          Kind specifies the kind of the Keycloak resource.<br/>
          <br/>
            <i>Enum</i>: KeycloakRealm, ClusterKeycloakRealm<br/>
            <i>Default</i>: KeycloakRealm<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakRealmUser.spec.clientRoles[index]
<sup><sup>[↩ Parent](#keycloakrealmuserspec)</sup></sup>





<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>clientId</b></td>
        <td>string</td>
        <td>
          ClientID is a client ID.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>roles</b></td>
        <td>[]string</td>
        <td>
          Roles is a list of client roles names assigned to user.
Omit the field to leave this client's role mappings unmanaged; set it to an empty list to
remove every mapping for the client.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakRealmUser.spec.passwordSecret
<sup><sup>[↩ Parent](#keycloakrealmuserspec)</sup></sup>



PasswordSecret defines Kubernetes secret Name and Key, which holds User secret.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>key</b></td>
        <td>string</td>
        <td>
          Key is the key in the secret.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name is the name of the secret.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>temporary</b></td>
        <td>boolean</td>
        <td>
          Temporary indicates whether the password is temporary.
A temporary password is written once per source: Secret name, key, temporary flag and target user.<br/>
          <br/>
            <i>Default</i>: false<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakRealmUser.status
<sup><sup>[↩ Parent](#keycloakrealmuser)</sup></sup>



KeycloakRealmUserStatus defines the observed state of KeycloakRealmUser.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#keycloakrealmuserstatusconditionsindex">conditions</a></b></td>
        <td>[]object</td>
        <td>
          Conditions represent the latest available observations of an object's state.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>failureCount</b></td>
        <td>integer</td>
        <td>
          <br/>
          <br/>
            <i>Format</i>: int64<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>lastSyncedPasswordSecretVersion</b></td>
        <td>string</td>
        <td>
          LastSyncedPasswordSecretVersion stores the ResourceVersion of the password secret
that was last written to Keycloak. Read for upgrade adoption of users synced before passwordSecretHash.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>passwordSecretHash</b></td>
        <td>string</td>
        <td>
          PasswordSecretHash is a hash of the passwordSecret source written to Keycloak or adopted on upgrade:
Secret name, key, temporary flag, realm name and Keycloak user ID,
plus the Secret UID and resourceVersion for a non-temporary password.
It contains no secret-derived data.
Empty when the password comes from spec.password or no password was written from passwordSecret.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>value</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### KeycloakRealmUser.status.conditions[index]
<sup><sup>[↩ Parent](#keycloakrealmuserstatus)</sup></sup>



Condition contains details for one aspect of the current state of this API Resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>lastTransitionTime</b></td>
        <td>string</td>
        <td>
          lastTransitionTime is the last time the condition transitioned from one status to another.
This should be when the underlying condition changed.  If that is not known, then using the time when the API field changed is acceptable.<br/>
          <br/>
            <i>Format</i>: date-time<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>message</b></td>
        <td>string</td>
        <td>
          message is a human readable message indicating details about the transition.
This may be an empty string.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>reason</b></td>
        <td>string</td>
        <td>
          reason contains a programmatic identifier indicating the reason for the condition's last transition.
Producers of specific condition types may define expected values and meanings for this field,
and whether the values are considered a guaranteed API.
The value should be a CamelCase string.
This field may not be empty.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>status</b></td>
        <td>enum</td>
        <td>
          status of the condition, one of True, False, Unknown.<br/>
          <br/>
            <i>Enum</i>: True, False, Unknown<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>type</b></td>
        <td>string</td>
        <td>
          type of condition in CamelCase or in foo.example.com/CamelCase.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>observedGeneration</b></td>
        <td>integer</td>
        <td>
          observedGeneration represents the .metadata.generation that the condition was set based upon.
For instance, if .metadata.generation is currently 12, but the .status.conditions[x].observedGeneration is 9, the condition is out of date
with respect to the current state of the instance.<br/>
          <br/>
            <i>Format</i>: int64<br/>
            <i>Minimum</i>: 0<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>

## Keycloak
<sup><sup>[↩ Parent](#v1edpepamcomv1 )</sup></sup>






Keycloak is the Schema for the keycloaks API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
      <td><b>apiVersion</b></td>
      <td>string</td>
      <td>v1.edp.epam.com/v1</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b>kind</b></td>
      <td>string</td>
      <td>Keycloak</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b><a href="https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.27/#objectmeta-v1-meta">metadata</a></b></td>
      <td>object</td>
      <td>Refer to the Kubernetes API documentation for the fields of the `metadata` field.</td>
      <td>true</td>
      </tr><tr>
        <td><b><a href="#keycloakspec">spec</a></b></td>
        <td>object</td>
        <td>
          KeycloakSpec defines the desired state of Keycloak.<br/>
          <br/>
            <i>Validations</i>:<li>!has(self.tlsServerName) || size(self.tlsServerName) == 0 || self.url.lowerAscii().startsWith('https://'): tlsServerName requires an https url</li>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#keycloakstatus">status</a></b></td>
        <td>object</td>
        <td>
          KeycloakStatus defines the observed state of Keycloak.<br/>
          <br/>
            <i>Default</i>: map[connected:false]<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Keycloak.spec
<sup><sup>[↩ Parent](#keycloak)</sup></sup>



KeycloakSpec defines the desired state of Keycloak.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>url</b></td>
        <td>string</td>
        <td>
          URL of keycloak service.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>adminType</b></td>
        <td>enum</td>
        <td>
          AdminType can be user or serviceAccount, if serviceAccount was specified, then client_credentials grant type should be used for getting admin realm token.
Deprecated: Use Auth instead. When Auth is set, this field is ignored.<br/>
          <br/>
            <i>Enum</i>: serviceAccount, user<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#keycloakspecauth">auth</a></b></td>
        <td>object</td>
        <td>
          Auth defines the authentication configuration for connecting to Keycloak.
When set, Secret and AdminType fields are ignored.<br/>
          <br/>
            <i>Validations</i>:<li>has(self.passwordGrant) || has(self.clientCredentials): one of passwordGrant or clientCredentials must be set</li><li>!(has(self.passwordGrant) && has(self.clientCredentials)): passwordGrant and clientCredentials are mutually exclusive</li>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#keycloakspeccacert">caCert</a></b></td>
        <td>object</td>
        <td>
          CACert defines the root certificate authority
that api client use when verifying server certificates.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>insecureSkipVerify</b></td>
        <td>boolean</td>
        <td>
          InsecureSkipVerify controls whether api client verifies the server's
certificate chain and host name. If InsecureSkipVerify is true, api client
accepts any certificate presented by the server and any host name in that
certificate.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>secret</b></td>
        <td>string</td>
        <td>
          Secret is a secret name which contains admin credentials.
Deprecated: Use Auth instead. When Auth is set, this field is ignored.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>tlsServerName</b></td>
        <td>string</td>
        <td>
          TLSServerName is the name the server certificate is verified against instead of the Url host,
for example when Url is the in-cluster Service. A host name is also sent as SNI; an IP address is not.
The connection address and the Host header are unchanged. With InsecureSkipVerify the certificate is not
verified, but a host name is still sent as SNI.
Must be listed in allowedDestinationHosts when that list is set.<br/>
          <br/>
            <i>Validations</i>:<li>size(self) == 0 || isIP(self) || (!format.dns1123Subdomain().validate(self.lowerAscii()).hasValue() && !self.matches('^[0-9.]+$')): must be a host name or IP address without a port or brackets</li>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Keycloak.spec.auth
<sup><sup>[↩ Parent](#keycloakspec)</sup></sup>



Auth defines the authentication configuration for connecting to Keycloak.
When set, Secret and AdminType fields are ignored.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#keycloakspecauthclientcredentials">clientCredentials</a></b></td>
        <td>object</td>
        <td>
          ClientCredentials configures OAuth2 client credentials grant authentication.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#keycloakspecauthpasswordgrant">passwordGrant</a></b></td>
        <td>object</td>
        <td>
          PasswordGrant configures resource owner password grant authentication.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Keycloak.spec.auth.clientCredentials
<sup><sup>[↩ Parent](#keycloakspecauth)</sup></sup>



ClientCredentials configures OAuth2 client credentials grant authentication.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#keycloakspecauthclientcredentialsclientid">clientId</a></b></td>
        <td>object</td>
        <td>
          ClientID is the OAuth2 client ID for authentication.
Can be a direct value or a reference to a key in a Secret or ConfigMap.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#keycloakspecauthclientcredentialsclientsecretref">clientSecretRef</a></b></td>
        <td>object</td>
        <td>
          ClientSecretRef is a reference to a secret key containing the client secret.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Keycloak.spec.auth.clientCredentials.clientId
<sup><sup>[↩ Parent](#keycloakspecauthclientcredentials)</sup></sup>



ClientID is the OAuth2 client ID for authentication.
Can be a direct value or a reference to a key in a Secret or ConfigMap.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#keycloakspecauthclientcredentialsclientidconfigmapkeyref">configMapKeyRef</a></b></td>
        <td>object</td>
        <td>
          Selects a key of a ConfigMap.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#keycloakspecauthclientcredentialsclientidsecretkeyref">secretKeyRef</a></b></td>
        <td>object</td>
        <td>
          Selects a key of a secret.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>value</b></td>
        <td>string</td>
        <td>
          Directly specifies a value.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Keycloak.spec.auth.clientCredentials.clientId.configMapKeyRef
<sup><sup>[↩ Parent](#keycloakspecauthclientcredentialsclientid)</sup></sup>



Selects a key of a ConfigMap.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>key</b></td>
        <td>string</td>
        <td>
          The key to select.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the referent.
This field is effectively required, but due to backwards compatibility is
allowed to be empty. Instances of this type with an empty value here are
almost certainly wrong.
More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names<br/>
          <br/>
            <i>Default</i>: <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Keycloak.spec.auth.clientCredentials.clientId.secretKeyRef
<sup><sup>[↩ Parent](#keycloakspecauthclientcredentialsclientid)</sup></sup>



Selects a key of a secret.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>key</b></td>
        <td>string</td>
        <td>
          The key of the secret to select from.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the referent.
This field is effectively required, but due to backwards compatibility is
allowed to be empty. Instances of this type with an empty value here are
almost certainly wrong.
More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names<br/>
          <br/>
            <i>Default</i>: <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Keycloak.spec.auth.clientCredentials.clientSecretRef
<sup><sup>[↩ Parent](#keycloakspecauthclientcredentials)</sup></sup>



ClientSecretRef is a reference to a secret key containing the client secret.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>key</b></td>
        <td>string</td>
        <td>
          The key of the secret to select from.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the referent.
This field is effectively required, but due to backwards compatibility is
allowed to be empty. Instances of this type with an empty value here are
almost certainly wrong.
More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names<br/>
          <br/>
            <i>Default</i>: <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Keycloak.spec.auth.passwordGrant
<sup><sup>[↩ Parent](#keycloakspecauth)</sup></sup>



PasswordGrant configures resource owner password grant authentication.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#keycloakspecauthpasswordgrantpasswordref">passwordRef</a></b></td>
        <td>object</td>
        <td>
          PasswordRef is a reference to a secret key containing the password.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#keycloakspecauthpasswordgrantusername">username</a></b></td>
        <td>object</td>
        <td>
          Username is the admin username for password grant authentication.
Can be a direct value or a reference to a key in a Secret or ConfigMap.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Keycloak.spec.auth.passwordGrant.passwordRef
<sup><sup>[↩ Parent](#keycloakspecauthpasswordgrant)</sup></sup>



PasswordRef is a reference to a secret key containing the password.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>key</b></td>
        <td>string</td>
        <td>
          The key of the secret to select from.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the referent.
This field is effectively required, but due to backwards compatibility is
allowed to be empty. Instances of this type with an empty value here are
almost certainly wrong.
More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names<br/>
          <br/>
            <i>Default</i>: <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Keycloak.spec.auth.passwordGrant.username
<sup><sup>[↩ Parent](#keycloakspecauthpasswordgrant)</sup></sup>



Username is the admin username for password grant authentication.
Can be a direct value or a reference to a key in a Secret or ConfigMap.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#keycloakspecauthpasswordgrantusernameconfigmapkeyref">configMapKeyRef</a></b></td>
        <td>object</td>
        <td>
          Selects a key of a ConfigMap.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#keycloakspecauthpasswordgrantusernamesecretkeyref">secretKeyRef</a></b></td>
        <td>object</td>
        <td>
          Selects a key of a secret.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>value</b></td>
        <td>string</td>
        <td>
          Directly specifies a value.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Keycloak.spec.auth.passwordGrant.username.configMapKeyRef
<sup><sup>[↩ Parent](#keycloakspecauthpasswordgrantusername)</sup></sup>



Selects a key of a ConfigMap.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>key</b></td>
        <td>string</td>
        <td>
          The key to select.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the referent.
This field is effectively required, but due to backwards compatibility is
allowed to be empty. Instances of this type with an empty value here are
almost certainly wrong.
More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names<br/>
          <br/>
            <i>Default</i>: <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Keycloak.spec.auth.passwordGrant.username.secretKeyRef
<sup><sup>[↩ Parent](#keycloakspecauthpasswordgrantusername)</sup></sup>



Selects a key of a secret.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>key</b></td>
        <td>string</td>
        <td>
          The key of the secret to select from.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the referent.
This field is effectively required, but due to backwards compatibility is
allowed to be empty. Instances of this type with an empty value here are
almost certainly wrong.
More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names<br/>
          <br/>
            <i>Default</i>: <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Keycloak.spec.caCert
<sup><sup>[↩ Parent](#keycloakspec)</sup></sup>



CACert defines the root certificate authority
that api client use when verifying server certificates.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#keycloakspeccacertconfigmapkeyref">configMapKeyRef</a></b></td>
        <td>object</td>
        <td>
          Selects a key of a ConfigMap.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#keycloakspeccacertsecretkeyref">secretKeyRef</a></b></td>
        <td>object</td>
        <td>
          Selects a key of a secret.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Keycloak.spec.caCert.configMapKeyRef
<sup><sup>[↩ Parent](#keycloakspeccacert)</sup></sup>



Selects a key of a ConfigMap.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>key</b></td>
        <td>string</td>
        <td>
          The key to select.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the referent.
This field is effectively required, but due to backwards compatibility is
allowed to be empty. Instances of this type with an empty value here are
almost certainly wrong.
More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names<br/>
          <br/>
            <i>Default</i>: <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Keycloak.spec.caCert.secretKeyRef
<sup><sup>[↩ Parent](#keycloakspeccacert)</sup></sup>



Selects a key of a secret.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>key</b></td>
        <td>string</td>
        <td>
          The key of the secret to select from.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the referent.
This field is effectively required, but due to backwards compatibility is
allowed to be empty. Instances of this type with an empty value here are
almost certainly wrong.
More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names<br/>
          <br/>
            <i>Default</i>: <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Keycloak.status
<sup><sup>[↩ Parent](#keycloak)</sup></sup>



KeycloakStatus defines the observed state of Keycloak.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>connected</b></td>
        <td>boolean</td>
        <td>
          Connected shows if keycloak service is up and running.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>value</b></td>
        <td>string</td>
        <td>
          Value is the status message: OK, or the error of the last connection attempt.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>
