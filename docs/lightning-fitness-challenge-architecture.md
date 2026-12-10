# Lightning Fitness Challenge: AWS API and OAuth Design

**Status:** Proposed design; this document does not implement the resources or application changes.

## Goal and scope

After signing in with Cognito, a user with an existing Strava link goes directly to:

`https://kwagner.dev/lightning-fitness-challenge/dashboard`

A user without a link authorizes the application at Strava, has the required Strava credentials associated with their Cognito identity, and then reaches the same dashboard. The dashboard route is treated as an existing frontend feature; this design covers the authentication/linking flow and the backend API it needs.

## Proposed AWS stack

| Concern | AWS/service choice | Responsibility |
| --- | --- | --- |
| Web application | Existing static hosting and CloudFront distribution | Serve the React application at `kwagner.dev`; keep hosting unchanged. |
| User sign-in | Existing Amazon Cognito User Pool, app client, and managed login domain | Sign users in using the existing OIDC authorization-code flow. |
| API | API Gateway HTTP API with a Regional custom domain such as `api.kwagner.dev` | Expose HTTPS routes; apply a Cognito JWT authorizer to user routes. |
| API implementation | AWS Lambda, written in Go with the existing AWS Lambda Go and AWS SDK for Go v2 dependencies | Check link status, initiate Strava authorization, process the callback, and later serve dashboard data. |
| User/provider links | Existing DynamoDB single table | Store the Cognito-to-Strava link and provider credentials, with point-in-time recovery and deletion protection. |
| Strava application credentials | AWS Secrets Manager | Keep the Strava client secret out of the frontend, source control, and Lambda environment variables. |
| Operations | CloudWatch Logs, metrics, alarms; CloudTrail for AWS API activity | Monitor errors and access without logging OAuth codes, tokens, or secrets. |

Use separate development and production configuration (and preferably separate Strava app credentials). Configure API CORS for the exact frontend origin, `https://kwagner.dev`, and only the methods and headers needed by the browser. The top-level Strava callback is a browser redirect and does not depend on CORS.

## Request and redirect flow

```mermaid
sequenceDiagram
    actor User
    participant Web as React app (kwagner.dev)
    participant Cognito as Cognito Hosted UI
    participant API as API Gateway (api.kwagner.dev)
    participant Lambda as Go Lambda
    participant DB as DynamoDB
    participant Strava

    User->>Web: Open /lightning-fitness-challenge
    Web->>Cognito: OIDC authorization-code sign-in (PKCE)
    Cognito-->>Web: Redirect to existing app callback with authorization code
    Web->>Cognito: Exchange code and establish authenticated session
    Web->>API: GET /v1/me/strava-link (Cognito access token)
    API->>Lambda: Validate JWT and invoke with verified claims
    Lambda->>DB: Get USER#CognitoSub / PROVIDER#STRAVA
    DB-->>Lambda: Link exists or not
    Lambda-->>Web: { "linked": true | false }

    alt Link exists
        Web->>Web: Navigate to /lightning-fitness-challenge/dashboard
    else No link
        Web->>API: POST /v1/me/strava/oauth/start (Cognito access token)
        API->>Lambda: Validate JWT and invoke with verified claims
        Lambda->>DB: Save short-lived, one-time OAuth state bound to sub
        Lambda-->>Web: { "authorizationUrl": "https://www.strava.com/..." }
        Web->>Strava: Top-level redirect to authorizationUrl
        Strava-->>API: GET /v1/strava/oauth/callback?code=...&state=...
        API->>Lambda: Public callback route
        Lambda->>DB: Validate and consume state, then recover Cognito sub
        Lambda->>Strava: Exchange code for tokens (server-to-server)
        Strava-->>Lambda: Athlete, granted scopes, access and refresh tokens
        Lambda->>DB: Transactionally save link and reverse mapping
        Lambda-->>Web: 302 to /lightning-fitness-challenge/dashboard
    end
```

### Sequence details

1. Keep the existing Cognito sign-in callback on the application route (`/lightning-fitness-challenge`). After `react-oidc-context` completes sign-in, the frontend calls the link-status endpoint with the **Cognito access token** in `Authorization: Bearer ...`.
2. The API Gateway JWT authorizer validates the Cognito issuer, signature, expiry, and app-client audience. The backend obtains the user identity from the authorizer's verified `sub` claim; it must not trust a subject supplied by the browser.
3. If the link is missing, the frontend requests an authorization URL from the API and navigates the browser to Strava. This keeps Strava's client secret and OAuth state generation on the server.
4. Strava redirects to the exact registered callback URL on the API domain. The callback validates one-time state to recover the initiating Cognito subject; it does not depend on a Cognito bearer token being present on this cross-site redirect.
5. The callback exchanges the one-time authorization code directly with Strava, validates the granted scopes, and persists the link. On success it redirects to the dashboard. On cancellation or failure, it redirects to the challenge route with a non-sensitive status so the frontend can explain the issue and offer a retry. Never place authorization codes, tokens, or raw provider errors in the final frontend URL.

## API contract

All paths are relative to `https://api.kwagner.dev`. JSON responses use `application/json`.

| Method and path | Authentication | Purpose and response |
| --- | --- | --- |
| `GET /v1/me/strava-link` | Cognito JWT | Return `200 { "linked": true }` or `200 { "linked": false }`. Do not return provider tokens. |
| `POST /v1/me/strava/oauth/start` | Cognito JWT | Create a short-lived OAuth state record and return `200 { "authorizationUrl": "..." }`. Return `409` if the account is already linked. |
| `GET /v1/strava/oauth/callback` | Public; guarded by one-time state | Process Strava's `code`, `scope`, `state`, or `error` query parameters. On success, redirect to the dashboard; on denial or failure, redirect to the challenge route with a safe status. |
| `GET /v1/me/dashboard` | Cognito JWT | Future dashboard data endpoint. Resolve the linked Strava account server-side, refresh its access token as needed, and return only the activity/profile fields the UI needs. Never return Strava tokens. |

Expected behavior:

- `401` for missing or invalid Cognito authentication on protected routes; `403` for a valid identity that is not permitted to perform the operation.
- The callback rejects absent, expired, malformed, or already-consumed state and handles Strava's `error=access_denied` without saving a link.
- The callback verifies that the granted scope includes the minimum required scope. If it does not, do not persist a usable link; report that authorization must be retried with the required permission.
- Use generic, safe error responses to the browser. Log an operation/correlation ID and failure category, not OAuth query strings, authorization codes, access tokens, refresh tokens, or client secrets.

## Strava OAuth settings

Register a Strava application and configure its callback domain to allow the production API host. The registered production redirect URI must exactly match the URI used in the authorize request, for example:

`https://api.kwagner.dev/v1/strava/oauth/callback`

Use Strava's web authorization endpoint with `response_type=code`, `client_id`, the exact `redirect_uri`, a cryptographically random `state`, and `approval_prompt=auto`. Request only the scopes required by the challenge:

- `activity:read` permits reading activities visible to Everyone and Followers.
- Use `activity:read_all` only if the product must read private activities, and clearly explain this to users before sending them to Strava.

Strava users can decline requested scopes, so compare the returned/granted scopes with the product's actual requirements before accepting the link. Exchange the code at Strava's token endpoint from Lambda using the Strava client secret; do not make that request from the browser.

Strava issues a short-lived access token and a refresh token. The access token expires after about six hours, and Strava may rotate the refresh token on refresh. Store the expiration time and granted scopes, refresh shortly before expiry when a dashboard request needs Strava data, and persist the newly issued token pair atomically. Prevent concurrent refreshes for one account from overwriting a rotated refresh token (for example, conditional writes/versioning and a retry that reloads the current record). If Strava deauthorizes the app or refresh fails permanently, mark the link unusable and require reauthorization.

Reference: [Strava API Authentication](https://developers.strava.com/docs/authentication/).

## DynamoDB records

The existing table uses string partition/sort keys and already documents these access patterns:

| Purpose | Key | Suggested attributes |
| --- | --- | --- |
| Cognito user's Strava link | `PK=USER#<cognitoSub>`, `SK=PROVIDER#STRAVA` | `stravaAthleteId`, `accessToken`, `refreshToken`, `expiresAt`, `grantedScopes`, `updatedAt`, and a token/version number. |
| Reverse uniqueness mapping | `PK=STRAVA#<athleteId>`, `SK=LINK` | `cognitoSub`; no credentials. |
| Pending OAuth state | `PK=OAUTH#STRAVA#<stateDigest>`, `SK=PENDING` | `cognitoSub`, `expiresAt`, and creation time. Store a digest of a high-entropy random state value rather than the raw state. Configure DynamoDB TTL on `expiresAt`, and still enforce expiry in the callback because TTL removal is asynchronous. |

Create the user link and reverse mapping in one conditional transaction so one Strava athlete cannot silently be linked to two Cognito users. Make token updates conditional/versioned so they cannot overwrite a newer refresh-token rotation. Consume pending state once, with a conditional operation, to prevent replay. The callback must not create records until the code exchange and scope validation succeed.

Treat provider tokens as credentials: restrict table access to the relevant Lambda roles, retain encryption at rest, and do not expose credentials in API responses or logs. Consider a customer-managed KMS key for DynamoDB encryption based on the deployment's key-management requirements.

## Security and operations

- Use OIDC authorization code with PKCE for the browser-to-Cognito login. Keep only the Cognito session material needed by the frontend auth library; never put the Strava token in browser storage.
- Apply the JWT authorizer to every user-data route. Route code uses the validated authorizer claims' `sub`; it does not accept a user ID from request JSON, query parameters, or headers other than the verified bearer token.
- Keep the callback public because Strava redirects the browser there, but require valid, short-lived, one-use state bound to the Cognito subject. Do not use the state value as an open redirect target.
- Store Strava client credentials in Secrets Manager and grant `GetSecretValue` only to Lambdas that require them. Rotate the secret if exposed. Keep the OAuth callback URI and frontend redirect destinations fixed in configuration rather than accepting arbitrary values from callers.
- Give each Lambda only the DynamoDB and Secrets Manager actions it needs. If link creation uses a DynamoDB transaction, include the required transaction permission and scope it to the existing table.
- Set API throttling and Lambda timeouts; use bounded outbound HTTP timeouts for Strava. Add alarms for callback/token-exchange failures, Lambda errors/throttles, and API 5xx responses. Avoid logging sensitive query parameters on the callback route.
- Use HTTPS for the API custom domain and exact-origin CORS. Configure the Strava developer application with the production callback domain and keep dev/test credentials and callback configuration separate.

## Fit with the repository

- [infra/template.yaml](../infra/template.yaml) creates the Cognito User Pool/app client/domain and DynamoDB link table, including point-in-time recovery, deletion protection, and TTL for future OAuth state. It also defines the HTTP API, Cognito JWT authorizer, protected link-status Lambda, and API custom domain/DNS. Strava client credentials are not yet provisioned; choose a secret store when implementing the OAuth routes.
- The existing Cognito callback is `https://kwagner.dev/lightning-fitness-challenge`; keep it as the OIDC return route unless the frontend auth flow is deliberately changed. The Strava callback is a separate API URL and must be registered with Strava.
- [backend/get_my_strava_link/main.go](../backend/get_my_strava_link/main.go) implements the link-status route and derives the subject from API Gateway's verified JWT authorizer claims.
- The OAuth start and callback routes and dashboard data endpoint remain planned and are not yet defined in the SAM template.

## References

- [Strava API Authentication](https://developers.strava.com/docs/authentication/)
- [Amazon API Gateway HTTP API JWT authorizers](https://docs.aws.amazon.com/apigateway/latest/developerguide/http-api-jwt-authorizer.html)
- [Amazon Cognito user-pool app clients](https://docs.aws.amazon.com/cognito/latest/developerguide/user-pool-settings-client-apps.html)
- [DynamoDB TTL](https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/TTL.html)
- [AWS Secrets Manager](https://docs.aws.amazon.com/secretsmanager/latest/userguide/intro.html)
