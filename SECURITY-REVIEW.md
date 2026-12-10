# Security Review: Lightning Fitness Challenge

**Reviewed:** 2026-12-10

**Scope:** Current `infra/template.yaml` and the implemented link-status Lambda. This is a repository/template review; the live AWS stack was not inspected.

## Current security controls

- The HTTP API uses a Cognito JWT authorizer by default. The `GET /v1/me/strava-link` route explicitly uses it.
- The Lambda derives the user subject from the verified JWT authorizer claims. Its role permits only `dynamodb:GetItem` on the user-links table and writes to its CloudWatch log group.
- API CORS allows the production frontend origin only. The API custom domain uses a regional ACM certificate and TLS 1.2.
- DynamoDB has server-side encryption, point-in-time recovery, deletion protection, and TTL configured for future OAuth state.
- The link-status Lambda returns only a boolean; it does not return provider credentials.

## Current findings

| # | Severity | File | Lines | Vulnerability | Confidence |
|---|----------|------|-------|---------------|------------|
| 1 | 🟡 MEDIUM | [infra/template.yaml](infra/template.yaml) | 34 | Cognito MFA is disabled, so an account takeover after password compromise has no MFA barrier. Consider enabling TOTP MFA, based on the user experience and recovery policy. | 9/10 |
| 2 | 🟡 MEDIUM | [infra/template.yaml](infra/template.yaml) | 98, 110 | Cognito A/AAAA DNS records point to a hardcoded CloudFront hostname. If the Cognito domain is replaced, DNS can remain pointed at the old distribution. Use the supported distribution attribute from the Cognito domain resource. | 9/10 |
| 3 | 🟡 MEDIUM | [infra/template.yaml](infra/template.yaml) | 14-17, 33, 77 | The hosted-zone ID, SES identity ARN, and Cognito certificate ARN are account/environment-specific values. This is a portability and deployment risk when creating another environment or account; parameterize values that should vary. | 10/10 |
| 4 | 🟡 MEDIUM | [infra/template.yaml](infra/template.yaml) | 23-45 | The Cognito User Pool has no deletion protection, although the DynamoDB table is protected. Accidental stack changes could remove the pool and user accounts. Enable User Pool deletion protection for production. | 9/10 |

No high-severity issue was identified in the implemented link-status route during this static review.

## Remaining plan requirements

These are not current exposed-route vulnerabilities; they are controls to implement before enabling the future Strava OAuth routes:

- The OAuth start, callback, and dashboard data routes are not implemented. The API currently exposes only the protected link-status route.
- The Strava client credentials are not provisioned. When implementing OAuth, use Lambda environment variables populated through a protected deployment secret, restrict access to the OAuth Lambda, and never put the secret value in the template, repository, or logs. Environment-variable access is still available to principals permitted to inspect the Lambda configuration.
- The future callback must be public to accept Strava's redirect, but must validate, expire, and conditionally consume one-time state bound to the initiating Cognito subject. DynamoDB TTL cleanup is asynchronous, so the callback must enforce expiry itself.
- Add `dynamodb:TransactWriteItems` only to the future callback/link Lambda when implementing the atomic link and reverse-mapping write. Do not broaden the current status Lambda's role.
- Configure throttling, bounded Strava HTTP timeouts, and operational alarms when the OAuth and dashboard handlers are added. Never log OAuth codes, state, provider tokens, or raw provider error descriptions.

## References

- [Amazon API Gateway HTTP API JWT authorizers](https://docs.aws.amazon.com/apigateway/latest/developerguide/http-api-jwt-authorizer.html)
- [Securing Lambda environment variables](https://docs.aws.amazon.com/lambda/latest/dg/configuration-envvars-encryption.html)
- [DynamoDB TTL](https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/TTL.html)
