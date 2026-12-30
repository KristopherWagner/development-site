package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"strconv"
	"testing"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

type mockDynamoDB struct {
	getItem func(context.Context, *dynamodb.GetItemInput) (*dynamodb.GetItemOutput, error)
	putItem func(context.Context, *dynamodb.PutItemInput) (*dynamodb.PutItemOutput, error)
}

func (mock *mockDynamoDB) GetItem(ctx context.Context, input *dynamodb.GetItemInput, _ ...func(*dynamodb.Options)) (*dynamodb.GetItemOutput, error) {
	return mock.getItem(ctx, input)
}

func (mock *mockDynamoDB) PutItem(ctx context.Context, input *dynamodb.PutItemInput, _ ...func(*dynamodb.Options)) (*dynamodb.PutItemOutput, error) {
	return mock.putItem(ctx, input)
}

func TestHandlerCreatesPendingStateAndReturnsAuthorizationURL(t *testing.T) {
	fixedNow := time.Date(2026, 12, 27, 14, 0, 0, 0, time.UTC)
	var putInput *dynamodb.PutItemInput

	app := &App{
		Client: &mockDynamoDB{
			getItem: func(context.Context, *dynamodb.GetItemInput) (*dynamodb.GetItemOutput, error) {
				return &dynamodb.GetItemOutput{}, nil
			},
			putItem: func(_ context.Context, input *dynamodb.PutItemInput) (*dynamodb.PutItemOutput, error) {
				putInput = input
				return &dynamodb.PutItemOutput{}, nil
			},
		},
		TableName:      "UserLinks",
		StravaClientID: "12345",
		RedirectURI:    "https://api.kwagner.dev/v1/strava/oauth/callback",
		Now:            func() time.Time { return fixedNow },
		GenerateState:  func() (string, error) { return "random-state-value", nil },
	}

	response, err := app.Handler(context.Background(), authorizedRequest("verified-sub"))
	if err != nil {
		t.Fatalf("Handler() error = %v", err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("Handler() status = %d, want 200; body = %s", response.StatusCode, response.Body)
	}

	var body StravaOAuthStartResponse
	if err := json.Unmarshal([]byte(response.Body), &body); err != nil {
		t.Fatalf("decode response body: %v", err)
	}

	parsed, err := url.Parse(body.AuthorizationURL)
	if err != nil {
		t.Fatalf("parse authorizationUrl: %v", err)
	}
	if got, want := parsed.Scheme+"://"+parsed.Host+parsed.Path, stravaAuthorizeEndpoint; got != want {
		t.Errorf("endpoint = %q, want %q", got, want)
	}
	query := parsed.Query()
	if got, want := query.Get("client_id"), "12345"; got != want {
		t.Errorf("client_id = %q, want %q", got, want)
	}
	if got, want := query.Get("redirect_uri"), "https://api.kwagner.dev/v1/strava/oauth/callback"; got != want {
		t.Errorf("redirect_uri = %q, want %q", got, want)
	}
	if got, want := query.Get("response_type"), "code"; got != want {
		t.Errorf("response_type = %q, want %q", got, want)
	}
	if got, want := query.Get("scope"), "activity:read"; got != want {
		t.Errorf("scope = %q, want %q", got, want)
	}
	if got, want := query.Get("state"), "random-state-value"; got != want {
		t.Errorf("state = %q, want %q", got, want)
	}

	if putInput == nil {
		t.Fatal("PutItem was not called")
	}
	if got, want := putInput.Item["PK"].(*types.AttributeValueMemberS).Value, "OAUTH#STRAVA#"+hashState("random-state-value"); got != want {
		t.Errorf("PK = %q, want %q", got, want)
	}
	if got, want := putInput.Item["SK"].(*types.AttributeValueMemberS).Value, "PENDING"; got != want {
		t.Errorf("SK = %q, want %q", got, want)
	}
	if got, want := putInput.Item["cognitoSub"].(*types.AttributeValueMemberS).Value, "verified-sub"; got != want {
		t.Errorf("cognitoSub = %q, want %q", got, want)
	}
	expectedExpiry := strconv.FormatInt(fixedNow.Add(oauthStateTTL).Unix(), 10)
	if got := putInput.Item["expiresAt"].(*types.AttributeValueMemberN).Value; got != expectedExpiry {
		t.Errorf("expiresAt = %q, want %q", got, expectedExpiry)
	}
	if got, want := *putInput.ConditionExpression, "attribute_not_exists(PK)"; got != want {
		t.Errorf("ConditionExpression = %q, want %q", got, want)
	}
}

func TestHandlerRejectsAlreadyLinkedUser(t *testing.T) {
	putCalled := false
	app := &App{
		Client: &mockDynamoDB{
			getItem: func(context.Context, *dynamodb.GetItemInput) (*dynamodb.GetItemOutput, error) {
				return &dynamodb.GetItemOutput{
					Item: map[string]types.AttributeValue{
						"PK": &types.AttributeValueMemberS{Value: "USER#verified-sub"},
					},
				}, nil
			},
			putItem: func(context.Context, *dynamodb.PutItemInput) (*dynamodb.PutItemOutput, error) {
				putCalled = true
				return &dynamodb.PutItemOutput{}, nil
			},
		},
		TableName:      "UserLinks",
		StravaClientID: "12345",
		RedirectURI:    "https://api.kwagner.dev/v1/strava/oauth/callback",
	}

	response, err := app.Handler(context.Background(), authorizedRequest("verified-sub"))
	if err != nil {
		t.Fatalf("Handler() error = %v", err)
	}
	if response.StatusCode != 409 {
		t.Fatalf("Handler() status = %d, want 409", response.StatusCode)
	}
	if putCalled {
		t.Error("PutItem must not be called for an already-linked user")
	}
}

func TestHandlerRejectsMissingSubject(t *testing.T) {
	app := &App{
		Client: &mockDynamoDB{
			getItem: func(context.Context, *dynamodb.GetItemInput) (*dynamodb.GetItemOutput, error) {
				t.Fatal("GetItem should not be called without subject")
				return nil, nil
			},
			putItem: func(context.Context, *dynamodb.PutItemInput) (*dynamodb.PutItemOutput, error) {
				t.Fatal("PutItem should not be called without subject")
				return nil, nil
			},
		},
		TableName:      "UserLinks",
		StravaClientID: "12345",
		RedirectURI:    "https://api.kwagner.dev/v1/strava/oauth/callback",
	}

	response, err := app.Handler(context.Background(), events.APIGatewayV2HTTPRequest{})
	if err != nil {
		t.Fatalf("Handler() error = %v", err)
	}
	if response.StatusCode != 401 {
		t.Fatalf("Handler() status = %d, want 401", response.StatusCode)
	}
}

func TestHandlerReturnsInternalErrorWhenStoreFails(t *testing.T) {
	app := &App{
		Client: &mockDynamoDB{
			getItem: func(context.Context, *dynamodb.GetItemInput) (*dynamodb.GetItemOutput, error) {
				return &dynamodb.GetItemOutput{}, nil
			},
			putItem: func(context.Context, *dynamodb.PutItemInput) (*dynamodb.PutItemOutput, error) {
				return nil, errors.New("ddb write failed")
			},
		},
		TableName:      "UserLinks",
		StravaClientID: "12345",
		RedirectURI:    "https://api.kwagner.dev/v1/strava/oauth/callback",
	}

	response, err := app.Handler(context.Background(), authorizedRequest("verified-sub"))
	if err != nil {
		t.Fatalf("Handler() error = %v", err)
	}
	if response.StatusCode != 500 {
		t.Fatalf("Handler() status = %d, want 500", response.StatusCode)
	}
}

func authorizedRequest(subject string) events.APIGatewayV2HTTPRequest {
	return events.APIGatewayV2HTTPRequest{
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{
				JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{
					Claims: map[string]string{"sub": subject},
				},
			},
		},
	}
}
