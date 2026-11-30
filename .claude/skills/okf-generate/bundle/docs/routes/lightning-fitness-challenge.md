---
type: Route
title: Lightning Fitness Challenge
description: A fitness challenge application featuring user authentication and progress tracking.
tags: [fitness, challenge, lightning-fitness]
resource: src/routes/lightning-fitness-challenge.tsx
generated: { by: human:kristopher, at: "2026-11-30T14:30:00Z" }
verified: { by: human:kristopher, at: "2026-11-30T14:30:00Z" }
---

# Lightning Fitness Challenge Route

## Features

- User authentication via [Amazon Cognito](../cognito.md).
- Interactive fitness challenge UI.
- Progress tracking and analytics.

## Authentication/Authorization Flow

| Status | Description |
|--------|-------------|
| ✓ Done | User clicks on the `Sign in` button and is redirected to Amazon Cognito to authenticate them |
| ⏳ In progress | We check if that Cognito user is linked to a Strava User by calling Strava API with stored tokens |
| 📋 TODO | If they are, redirect them to the dashboard page; if not, redirect to authorize Strava |

## Database Design (DynamoDB)

See the [DynamoDB](../dynamodb.md) documentation for more information.

## API Reference

### Strava Authentication Flow

1. Redirect to Cognito authentication
2. After successful Cognito auth, call Strava `/oauth/token` endpoint with refresh token
3. Store returned tokens and athlete info in DynamoDB
4. User can now access Strava data via stored tokens

### Error Handling

- **401 Unauthorized:** Token expired or revoked → trigger re-authentication flow
- **Rate limit errors:** Wait 15 minutes or scale request volume
- **API unavailable:** Retry with exponential backoff

## Monitoring

Key metrics to track:

| Metric | Description |
|--------|-------------|
| Token expiration rate | Proportion of expired access tokens |
| Re-authentication frequency | Per user re-auth attempts |
| Strava API call success/failure rates | API reliability indicator |
| Lambda invocation errors | Serverless function health |

## Future Scalability

When app scales beyond current limits:

1. **Separate tables** for stats, progress data, and analytics
2. **Consider caching** frequently accessed athlete data (e.g., profile, zones)
3. **Batch operations** for bulk data exports
4. **Evaluate partition keys** for write throughput optimization

[^lfc-route]: Route handles fitness challenge with Cognito auth
[^cognito-auth]: Amazon Cognito user pool and client configuration
[^dynamodb-tables]: DynamoDB tables for user linking and progress tracking
[^strava-api]: Strava OAuth authentication endpoints

[^lfc-route]: Lightning Fitness Challenge application features user auth and progress tracking
[^cognito-auth]: See cognito.md for detailed Cognito configuration
[^dynamodb-tables]: See dynamodb.md for table schema details
[^strava-api]: Strava API integration with OAuth 2.0 flow
