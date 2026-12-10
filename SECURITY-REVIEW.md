# Security Review: Lightning Fitness Challenge AWS Template

**Scope:** Read-only review of `infra/template.yaml` and the directly related link-check Lambda, against the documented Cognito-to-Strava API plan.

**Review status:** No infrastructure or application code was changed as part of the review. The API Gateway and Lambda routes are not currently defined in the SAM template, so several findings are implementation gaps rather than risks in deployed routes. The request-body identity issue becomes exploitable if the current Lambda is exposed without changing how it gets the user identity.

## Findings

| # | Severity | File | Lines | Finding | Confidence |
|---|----------|------|-------|---------|------------|
| 1 | 🟠 HIGH | `infra/template.yaml` | 67-154 | API Gateway routes and a Cognito JWT authorizer are absent. Do not expose user routes until the authorizer validates tokens and handlers derive `sub` from verified claims. | 10/10 |
| 2 | 🟠 HIGH | `backend/check_strava_link/main.go` | 26-38 | The handler trusts `cognitoSub` from request JSON. If wired to an API as-is, callers could choose another user's key. Use verified API Gateway authorizer claims instead. | 10/10 |
| 3 | 🟠 HIGH | `infra/template.yaml` | 140-154 | There is no Secrets Manager integration or permission for the Strava client secret needed by the server-side token exchange. | 10/10 |
| 4 | 🟡 MEDIUM | `infra/template.yaml` | 140-154 | The attachable DynamoDB policy grants `GetItem`, `PutItem`, `UpdateItem`, and `DeleteItem` together. Define per-Lambda least-privilege roles rather than attaching this broad policy indiscriminately. | 10/10 |
| 5 | 🟡 MEDIUM | `infra/template.yaml` | 118-136 | Pending OAuth-state TTL is not configured. Add TTL, enforce expiry in the callback, and consume state once using a conditional operation. | 10/10 |
| 6 | 🟡 MEDIUM | `infra/template.yaml` | 140-154 | The policy lacks `dynamodb:TransactWriteItems`, required for the planned atomic user-link and reverse-mapping write. Grant it only to the callback/link Lambda. | 10/10 |
| 7 | 🟡 MEDIUM | `infra/template.yaml` | 29 | Cognito MFA is explicitly disabled, increasing account-takeover risk if an invited user's password is compromised. | 9/10 |
| 8 | 🟡 MEDIUM | `infra/template.yaml` | 67-107 | The planned API custom domain, certificate, DNS, and exact-origin CORS are absent. This is a deployment/configuration gap; API Gateway's default endpoint still uses HTTPS. | 10/10 |
| 9 | 🟡 MEDIUM | `infra/template.yaml` | 93, 105 | Cognito DNS aliases hardcode a CloudFront hostname, which can leave DNS stale after domain replacement. Derive the supported distribution attribute instead. | 9/10 |
| 10 | 🟡 MEDIUM | `infra/template.yaml` | 6-14, 71-73 | Account-specific hosted-zone and certificate values impede environment isolation and can bind deployments to the wrong account. Parameterize values per environment. | 10/10 |
| 11 | 🟡 MEDIUM | `infra/template.yaml` | 18-67 | Cognito pool deletion protection is not configured, unlike the DynamoDB table's retention/deletion safeguards. | 9/10 |

## Changes to implement the plan

- Add the API Gateway HTTP API, Cognito JWT authorizer, documented routes, and Go Lambda functions. Require the JWT authorizer on every user-specific route and derive the subject only from verified claims.
- Add the API custom domain, regional ACM certificate, Route 53 records, and CORS restricted to `https://kwagner.dev` and required methods/headers. Keep the Strava callback public but protected by one-time OAuth state.
- Store Strava client credentials in Secrets Manager; grant secret access only to the Lambdas that need it.
- Replace the shared broad DynamoDB policy with role-specific least-privilege policies. Include `dynamodb:TransactWriteItems` only for the callback/link operation that needs the atomic write.
- Configure DynamoDB TTL on the OAuth-state expiry attribute. Independently validate expiry and consume state conditionally because TTL cleanup is asynchronous.
- Parameterize domain, hosted-zone, and certificate settings per environment. Replace the hardcoded Cognito CloudFront alias with the supported CloudFormation resource attribute.
- Consider enabling Cognito MFA and production User Pool deletion protection.
- Add bounded Lambda/outbound HTTP timeouts, API throttling, and CloudWatch alarms/metrics. Ensure logs never contain OAuth codes, state values, provider tokens, secrets, or raw provider error descriptions.
- Validate the Strava scopes granted, use fixed callback/frontend redirect destinations, and never accept redirect targets from callback parameters.

## Notes

- Keep the Cognito OIDC callback (`https://kwagner.dev/lightning-fitness-challenge`) separate from the Strava OAuth callback on the API domain.
- Treat provider tokens as credentials: do not return them to the frontend, and restrict table access to backend roles.
- This document records review findings and recommendations; it does not itself configure or remediate any finding.
