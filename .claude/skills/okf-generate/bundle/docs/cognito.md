---
type: Infrastructure
title: Amazon Cognito Setup
description: Configuration details for the Amazon Cognito user pool and client used by the lightning-fitness-challenge route.
tags: [auth, cognito, lightning-fitness-challenge]
resource: infra/template.yaml
generated: { by: ai:qwen3.5:9b, at: "2026-11-30T14:30:00Z" }
verified: { by: human:kristopher, at: "2026-11-30T14:30:00Z" }
sources:
  - id: infra-template
    resource: infra/template.yaml
    title: AWS Infrastructure Template
author: team:aws-devops
last_modified: "2026-11-30T00:00:00Z"
---

# Cognito Configuration

This document outlines the Amazon Cognito setup for the `lightning-fitness-challenge` route.

## Infrastructure Overview

The Cognito setup consists of the following AWS resources defined in [`infra/template.yaml`](../infra/template.yaml):

- **User Pool**: `LFC-Runners` (region: `us-east-1`)
- **User Pool Client**: `Lightning Fitness Challenge`
- **User Pool Domain**: Custom authentication domain with managed login

[^cognito-user-pool]: Cognito user pool for fitness challenge application
[^cognito-client]: User pool client configuration for OAuth flows
[^cognito-domain]: Custom authentication domain with branding

[^cognito-user-pool]: User Pool `LFC-Runners` stores authenticated users for the app
[^cognito-client]: User Pool Client enables code grant OAuth flow with refresh tokens
[^cognito-domain]: Custom domain provides branded login experience at auth.kwagner.dev

## User Pool Details

### Configuration

| Property | Value |
|----------|-------|
| Name | `LFC-Runners` |
| Username Attribute | `email` |
| MFA Configuration | `OPTIONAL` |
| Minimum Password Length | `16` characters |
| Password History Size | `2` |

### Password Policy Requirements

The following character requirements are enforced:

- ✓ Must contain at least one uppercase letter
- ✓ Must contain at least one lowercase letter
- ✓ Must contain at least one number
- ✓ Must contain at least one symbol
- ✓ Temporary password valid for 7 days (if used)

### Email Configuration

| Property | Value |
|----------|-------|
| Sending Account | `DEVELOPER` |
| From Address | `Kristopher Wagner <hello@kwagner.dev>` |
| SES Identity ARN | `arn:aws:ses:us-east-1:575108915575:identity/hello@kwagner.dev` |

### Admin Configuration

- Admin-created users must be allowed via admin-only flag (`AllowAdminCreateUserOnly: true`)

[^password-policy]: Password requirements enforce strong authentication
[^ses-email]: SES configured for account creation email notifications

[^password-policy]: Strong password policy with minimum 16 characters and complexity rules
[^ses-email]: Development SES identity for sending account creation emails

## User Pool Client Details

### OAuth Configuration

| Property | Value |
|----------|-------|
| App Client Name | `Lightning Fitness Challenge` |
| Allowed OAuth Flows | `code` |
| Allowed OAuth Scopes | `email`, `openid`, `profile` |
| Allowed as User Pool Client | Yes |

### Redirect URIs

| Type | URI |
|------|-----|
| Default Redirect URI | `https://kwagner.dev/lightning-fitness-challenge` |
| Callback URL | `http://localhost:3000/lightning-fitness-challenge` |
| Logout URL 1 | `http://localhost:3000` |
| Logout URL 2 | `https://kwagner.dev` |

### Explicit Auth Flows Enabled

- `ALLOW_USER_PASSWORD_AUTH` - Allows user password authentication
- `ALLOW_REFRESH_TOKEN_AUTH` - Allows refresh token authentication

### Identity Providers

- Supported: Cognito identity provider (`COGNITO`)

### Security Settings

| Setting | Value |
|---------|-------|
| Prevent User Existence Errors | Enabled |
| Default Redirect URI | `https://kwagner.dev/lightning-fitness-challenge` |

[^oauth-scopes]: OAuth scopes include email, openid, and profile for user identification
[^redirect-config]: Multiple redirect URIs support development and production environments

[^oauth-scopes]: Email and profile scopes enable user identification across services
[^redirect-config]: Default redirect uses production domain; callback supports local development

## User Pool Domain Details

### Domain Configuration

| Property | Value |
|----------|-------|
| Custom Domain | `auth.kwagner.dev` (configurable) |
| Certificate ARN | `arn:aws:acm:us-east-1:575108915575:certificate/9c3ce001-1ff7-44e5-9884-dba1a3611ab8` |
| Security Policy | `TLS_V1_2_2021` |
| Managed Login Version | 2 |

### Branding Configuration

- Uses Cognito-provided branding values (`UseCognitoProvidedValues: true`)

[^custom-domain]: Custom domain for branded authentication experience
[^acm-certificate]: ACM certificate manages custom domain TLS termination

[^custom-domain]: Authentication domain at auth.kwagner.dev provides secure login flow
[^acm-certificate]: AWS Certificate Manager validates and renews domain certificates

## Authentication Flow

### User Journey

1. **Entry**: User visits `kwagner.dev/lightning-fitness-challenge`
2. **Redirect**: The application redirects the user to the authentication domain (customizable via `DomainName` parameter)
3. **Authentication**: User logs in on the auth domain
4. **Return**: Upon successful login, the user is redirected back to `kwagner.dev/lightning-fitness-challenge`

### Account Management

- **No Self-Registration**: Public account sign-up is disabled (`AllowAdminCreateUserOnly: true`)
- **Provisioning**: Accounts are manually provisioned by an administrator
- **Notification**: When an account is created, the user receives an email from `hello@kwagner.dev` containing their login credentials

[^auth-flow]: Authentication domain redirects users to Amazon Cognito for secure login
[^admin-provisioning]: Admin-only provisioning prevents unauthorized account creation
[^email-notification]: SES sends welcome email with login credentials upon account creation

[^auth-flow]: Multi-step auth flow: entry → redirect → login → return
[^admin-provisioning]: Admin provisioned accounts ensure controlled access
[^email-notification]: Welcome emails sent via SES developer account

## Outputs

The following values are exported from the CloudFormation template for integration:

| Output | Description |
|--------|-------------|
| `UserPoolId` | The ID of the Cognito User Pool |
| `UserPoolClientId` | The ID of the Cognito App Client |
| `DomainName` | The Custom Domain assigned to the User Pool |

## Deployment

To deploy this configuration, apply the [`infra/template.yaml`](../infra/template.yaml) file using AWS SAM or CloudFormation in the `us-east-1` region.

[^deployment]: AWS SAM/CloudFormation deployment provisions Cognito infrastructure

[^deployment]: Infrastructure as code template enables reproducible Cognito setup
