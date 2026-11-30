---
type: Infrastructure
title: DynamoDB Setup
description: Configuration details for the Amazon DynamoDB tables used by the lightning-fitness-challenge route.
tags: [database, dynamodb, lightning-fitness]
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

# DynamoDB Setup for Lightning Fitness Challenge

## Overview

This project uses AWS DynamoDB to store user link relationships between Amazon Cognito and Strava. The database is provisioned via AWS SAM (Serverless Application Model).

[^dynamodb-overview]: DynamoDB tables manage Cognito-Strava user linking
[^sam-deployment]: AWS SAM infrastructure as code for reproducible database setup

[^dynamodb-overview]: DynamoDB persists OAuth tokens and athlete data for linked users
[^sam-deployment]: Infrastructure template provisions tables with CloudFormation

## Table Schema

### `lfc-user-links` - User Linking Table

**Purpose:** Store the relationship between Cognito users and their linked Strava accounts.

**Primary Key Design:** Composite key

- **Hash Key:** `cognitoUsername` (String) - Cognito user's email address
- **Range Key:** `stravaUserId` (Number) - Strava athlete ID

**Schema Attributes:**

| Attribute | Type | Description | Notes |
|-----------|------|-------------|--------|
| cognitoUsername | String | Hash key - Cognito username/email | Unique per row, identifies Cognito user |
| stravaUserId | Number \| NULL | Range key - Strava athlete ID | NULL if no Strava link exists yet |
| accessToken | String | OAuth 2.0 access token JWT | Token value from Strava API |
| refreshToken | String | OAuth refresh token | Used to obtain new access tokens |
| accessTokenExpiresAt | Number (Unix Timestamp) | When access token expires | Used for on-demand token refresh logic |

**No TTL configured:** User linking is a permanent relationship. Token expiry handled via application logic (checking expiration timestamps before API calls).

[^table-schema]: Composite primary key enables efficient user lookups by Cognito email
[^null-range-key]: NULL range key allows storing users without Strava links yet
[^access-token-field]: JWT access tokens stored for authorized Strava API access
[^refresh-token-field]: Refresh tokens enable token renewal without re-authentication
[^token-expiration-track]: Unix timestamp tracks when OAuth access tokens expire

[^table-schema]: Hash/range composite key enables O(1) lookup by Cognito email and athlete ID
[^null-range-key]: NULL range key accommodates users pending Strava authorization
[^access-token-field]: JWT format requires secure storage in encrypted DynamoDB items
[^refresh-token-field]: Refresh tokens have longer validity; store with expiration metadata
[^token-expiration-track]: Application checks expiration timestamp before each API call

## Global Secondary Index (GSI)

**No GSIs are configured for this table.**

The `lfc-user-links` table does not use any global secondary indexes. All queries use the composite primary key (`cognitoUsername` as hash, `stravaUserId` as range).

[^no-gsis]: Simple table design avoids complexity; all queries use primary key
[^primary-key-queries]: Composite key enables direct lookups without additional indexes

[^no-gsis]: Table design prioritizes simplicity and cost over complex querying patterns
[^primary-key-queries]: Application handles user linking workflows sequentially

## Token Management Strategy

**Encryption Note:** DynamoDB uses AWS-managed Server-Side Encryption (AES-256) for all data at rest. OAuth tokens are stored as plain text values in DynamoDB items but are protected by infrastructure-level encryption. Application-layer token encryption is not implemented.

### Access Token Lifecycle

Strava's OAuth 2.0 tokens follow this pattern:

- **Access token expiry:** Typically 6 hours (some scopes allow longer)
- **Refresh token:** Persistent until revoked or after 120 days of inactivity
- **Inactivity window:** Refresh tokens may expire if no API requests made for 120 days

### On-Demand Refresh Logic

No cron jobs are scheduled. Instead:

1. **Before making Strava API calls**, check the `accessTokenExpiresAt` attribute
2. If token is expired or near expiry, use `refreshToken` to obtain new tokens via `/oauth/token` endpoint
3. Update DynamoDB item with new tokens and updated expiration timestamps
4. If refresh fails or user has been inactive for 120+ days → they need to reauthorize

[^token-lifecycle]: OAuth token lifecycles follow Strava API specifications
[^on-demand-refresh]: Event-driven refresh prevents unnecessary API calls and costs
[^refresh-failure]: Refresh failures indicate revoked authorization or security issues

[^token-lifecycle]: Access tokens have short lifetimes requiring frequent renewal
[^on-demand-refresh]: Check expiration before each API call; renew only when needed
[^refresh-failure]: Failed refresh requires user to re-authorize with Strava

## Deployment

To deploy this configuration, apply the [`infra/template.yaml`](../infra/template.yaml) file using AWS SAM or CloudFormation in the `us-east-1` region.

[^deployment-instructions]: Apply infrastructure template to provision DynamoDB tables

[^deployment-instructions]: Infrastructure-as-code ensures consistent database setup across environments
