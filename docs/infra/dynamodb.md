---
type: Infrastructure
title: DynamoDB Setup
description: Configuration details for the Amazon DynamoDB table used to link Cognito users to Strava accounts in the lightning-fitness-challenge route.
tags: [database, dynamodb, strava, lightning-fitness]
resource: infra/template.yaml
generated: { by: ai:claude-sonnet-5-5, at: 2026-12-04T00:00:00Z }
---

# DynamoDB Setup for Lightning Fitness Challenge

## Overview

This project uses a single DynamoDB table (logical ID `LFCUserLinksTable`) to store the relationship between Amazon Cognito users and their linked Strava accounts, plus the Strava OAuth tokens needed to call the Strava API on their behalf. The table is provisioned by `infra/template.yaml`, a plain CloudFormation template (no SAM `Transform`), which can be deployed with either `aws cloudformation deploy` or `sam deploy`.

**Table name:** The template doesn't set `TableName`, so CloudFormation generates one. Application code must not hardcode it. Read it from the `UserLinksTableName` stack output, passed to each Lambda as an environment variable (for example `TABLE_NAME: !Ref LFCUserLinksTable`).

## Access Patterns

The schema is driven by these five operations:

| # | Operation                           | Used by                        | DynamoDB call                                                       |
| - | ----------------------------------- | ------------------------------ | ------------------------------------------------------------------- |
| 1 | Get a user's Strava link and tokens | Any route calling Strava       | `GetItem` on the link item                                          |
| 2 | Find the Cognito user for an athlete | Strava webhook handler         | `GetItem` on the reverse-lookup item                                |
| 3 | Link a Strava account to a user     | OAuth callback                 | `TransactWriteItems` (put link item + put reverse-lookup item)      |
| 4 | Refresh tokens                      | Any route calling Strava       | `UpdateItem` with a version condition                               |
| 5 | Unlink / handle deauthorization     | User action, Strava webhook    | `TransactWriteItems` (delete link item + delete reverse-lookup item) |

Every pattern is a single-item read or write, so no GSI is needed.

## Table Schema

### User links table (`LFCUserLinksTable`)

**Purpose:** Store Cognito-to-Strava links and OAuth tokens, with a reverse lookup from Strava athlete ID to Cognito user.

**Primary Key Design:** Composite key with generic key names, so other providers (for example Garmin) can be added later without a schema change.

- **Partition Key:** `PK` (String)
- **Sort Key:** `SK` (String)

Both attributes are always present on every item. Key attributes cannot be NULL in DynamoDB, and they are immutable once written.

**Identity:** Users are identified by the Cognito `sub` claim, which is immutable. Never use the email address or username as the identity key, because both can change.

### Item type: Link

One item per user and provider.

- **PK:** `USER#<cognitoSub>`
- **SK:** `PROVIDER#STRAVA`

| Attribute            | Type              | Description                                                 | Notes                                                                 |
| -------------------- | ----------------- | ----------------------------------------------------------- | --------------------------------------------------------------------- |
| PK                   | String            | `USER#<cognitoSub>`                                         | Partition key                                                         |
| SK                   | String            | `PROVIDER#STRAVA`                                           | Sort key                                                              |
| stravaUserId         | Number            | Strava athlete ID                                           | Always present, since the item only exists once the link exists       |
| accessToken          | String            | Strava OAuth access token                                   | Opaque bearer token, not a JWT                                        |
| refreshToken         | String            | Strava OAuth refresh token                                  | Can change on every refresh. Always store the newest value            |
| accessTokenExpiresAt | Number            | Unix timestamp (seconds) when the access token expires      | From the `expires_at` field of Strava's token response                |
| scope                | String            | Scopes the user actually granted                            | Users can deselect scopes on Strava's consent screen                  |
| version              | Number            | Optimistic-locking counter                                  | Incremented on every token update                                     |
| linkedAt             | Number            | Unix timestamp (seconds) when the link was created          |                                                                       |
| updatedAt            | Number            | Unix timestamp (seconds) of the last token update           |                                                                       |

### Item type: Reverse lookup

One item per linked Strava athlete.

- **PK:** `STRAVA#<athleteId>`
- **SK:** `LINK`

| Attribute  | Type   | Description                       | Notes                                              |
| ---------- | ------ | --------------------------------- | -------------------------------------------------- |
| PK         | String | `STRAVA#<athleteId>`              | Partition key                                      |
| SK         | String | `LINK`                            | Sort key                                           |
| cognitoSub | String | Cognito `sub` of the linked user  | Used by the webhook handler to find the user       |
| linkedAt   | Number | Unix timestamp (seconds)          |                                                    |

The reverse-lookup item holds no tokens.

### Linking and unlinking

Both items are always written or deleted together in one `TransactWriteItems` call.

- **Link:** put the link item and put the reverse-lookup item, with `attribute_not_exists(PK)` on the reverse-lookup item. This enforces one-to-one linking, so a Strava account can't be attached to two Cognito users.
- **Re-link to a different Strava account:** in the same transaction, delete the old reverse-lookup item, delete or overwrite the link item, and put the new reverse-lookup item.
- **Unlink:** delete both items.
- **OAuth `state`:** generate and verify a `state` parameter in the Strava OAuth flow, bound to the user's session, so a callback can't be replayed against a different user.

**No TTL configured:** The link is a permanent relationship until the user unlinks or Strava reports a deauthorization. Token expiry is handled in application logic.

## Global Secondary Index (GSI)

_No GSIs are configured._

All access patterns are served by `GetItem` on the primary key. The reverse-lookup item replaces what would otherwise be a GSI on `stravaUserId`, and unlike a GSI it can enforce uniqueness.

## Token Management Strategy

### Access Token Lifecycle

- **Access token expiry:** 6 hours. Strava returns `expires_at` (Unix seconds) with every token response, and that value is stored as `accessTokenExpiresAt`.
- **Refresh token:** Strava may return a new refresh token on each refresh. Always persist both the new `accessToken` and the new `refreshToken`.

### On-Demand Refresh Logic

No cron jobs are scheduled. Instead:

1. **Before making a Strava API call**, read the link item and check `accessTokenExpiresAt`.
2. If the token expires within 5 minutes (a skew buffer, so a token doesn't expire mid-request), call Strava's `/oauth/token` endpoint with the stored `refreshToken`.
3. Write the new `accessToken`, `refreshToken`, `accessTokenExpiresAt`, `scope` (if returned), `updatedAt`, and `version + 1` with `UpdateItem`, using the condition `version = :expectedVersion`.
4. If the conditional write fails, another invocation refreshed first. Re-read the item and use its tokens instead of retrying the refresh.
5. If the refresh itself fails with an authorization error, treat the link as revoked: delete both items and ask the user to reconnect.

The `version` condition prevents a race where two concurrent Lambda invocations both refresh, and one overwrites the other's newer refresh token with an invalid one.

### Deauthorization

Subscribe to Strava's webhook. When an athlete event reports that the user revoked access, look up the user with the reverse-lookup item, then delete both items. Strava's API agreement has data-handling requirements for disconnected users, so deleting tokens and stored data promptly is the intended behavior.

## Security

**Encryption at rest:** The table uses DynamoDB's AWS-managed server-side encryption (`SSEEnabled: true`, the `aws/dynamodb` key). It has no monthly fee, and key use is visible in CloudTrail. A customer-managed KMS key was considered and rejected: it adds about $1 per month and doesn't address the main risk below.

**Tokens are plaintext to anything that can read the table.** Encryption at rest protects against disk-level access, but any IAM principal allowed to call `GetItem` on this table receives the plaintext refresh token. A leaked refresh token is long-lived access to a user's Strava data, which can include activity locations. Mitigations in use:

- **Least-privilege IAM:** Lambda roles attach the `LFCUserLinksAccessPolicy` managed policy from the template, which allows only `GetItem`, `PutItem`, `UpdateItem`, `DeleteItem`, and `ConditionCheckItem` on this one table.
- **No token logging:** Application code must never log token values or full Strava API responses.
- **Deletion protection:** The table has deletion protection, point-in-time recovery, and a `Retain` deletion policy, so a stack delete or a mistaken replacement doesn't wipe user links.

**Possible future hardening:** A customer-managed KMS key would add key-policy control and a way to disable access in an emergency. Field-level encryption of `accessToken` and `refreshToken` (AWS Encryption SDK or the DynamoDB Encryption Client) would protect against principals that can read the table but shouldn't see tokens. Both add cost or code and are deliberately not implemented at this scale.

## Deployment

To deploy, apply `infra/template.yaml` in the `us-east-1` region. Review the CloudFormation change set first.

**Changing the key schema replaces the table.** When the schema moved from `cognitoUsername`/`stravaUserId` to `PK`/`SK`, CloudFormation created a new table and then deleted the old `lfc-user-links` table. Because the template no longer sets `TableName`, future replacements won't hit a name collision. The old table was empty, so nothing was migrated.

**Retain policy:** The table has `DeletionPolicy: Retain`. If the stack is deleted, the table stays in the account and must be deleted manually (disable deletion protection first). Because its name is generated, a redeployed stack doesn't conflict with a retained table.

## Open Items

- Confirm Strava's current token behavior against its official API docs. The 6-hour access token lifetime matches what secondary sources report. The earlier claims about "some scopes allow longer" and "120 days of inactivity" could not be confirmed and were removed.
- Confirm the exact webhook event payload for deauthorization in Strava's webhook documentation before implementing the handler.
- Add the `verified` field to the frontmatter after review.
