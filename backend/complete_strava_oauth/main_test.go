package main

import (
	"context"
	"io"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/aws/aws-sdk-go-v2/service/ssm"
	ssmtypes "github.com/aws/aws-sdk-go-v2/service/ssm/types"
)

type mockDynamoDB struct {
	deleteItem         func(context.Context, *dynamodb.DeleteItemInput) (*dynamodb.DeleteItemOutput, error)
	transactWriteItems func(context.Context, *dynamodb.TransactWriteItemsInput) (*dynamodb.TransactWriteItemsOutput, error)
}

func (mock *mockDynamoDB) DeleteItem(ctx context.Context, input *dynamodb.DeleteItemInput, _ ...func(*dynamodb.Options)) (*dynamodb.DeleteItemOutput, error) {
	return mock.deleteItem(ctx, input)
}

func (mock *mockDynamoDB) TransactWriteItems(ctx context.Context, input *dynamodb.TransactWriteItemsInput, _ ...func(*dynamodb.Options)) (*dynamodb.TransactWriteItemsOutput, error) {
	return mock.transactWriteItems(ctx, input)
}

type mockSSM struct {
	getParameter func(context.Context, *ssm.GetParameterInput) (*ssm.GetParameterOutput, error)
}

func (mock *mockSSM) GetParameter(ctx context.Context, input *ssm.GetParameterInput, _ ...func(*ssm.Options)) (*ssm.GetParameterOutput, error) {
	return mock.getParameter(ctx, input)
}

type mockHTTPClient struct {
	do func(*http.Request) (*http.Response, error)
}

func (mock *mockHTTPClient) Do(req *http.Request) (*http.Response, error) {
	return mock.do(req)
}

func TestHandlerExchangesCodeStoresLinkTransactionallyAndRedirects(t *testing.T) {
	fixedNow := time.Date(2026, 12, 27, 14, 0, 0, 0, time.UTC)
	var transactInput *dynamodb.TransactWriteItemsInput
	var receivedBody string

	app := &App{
		DynamoDB: &mockDynamoDB{
			deleteItem: func(_ context.Context, input *dynamodb.DeleteItemInput) (*dynamodb.DeleteItemOutput, error) {
				if got, want := input.Key["PK"].(*types.AttributeValueMemberS).Value, "OAUTH#STRAVA#"+hashState("valid-state"); got != want {
					t.Errorf("delete PK = %q, want %q", got, want)
				}
				return &dynamodb.DeleteItemOutput{
					Attributes: map[string]types.AttributeValue{
						"cognitoSub": &types.AttributeValueMemberS{Value: "verified-sub"},
						"expiresAt":  &types.AttributeValueMemberN{Value: strconv.FormatInt(fixedNow.Add(5*time.Minute).Unix(), 10)},
					},
				}, nil
			},
			transactWriteItems: func(_ context.Context, input *dynamodb.TransactWriteItemsInput) (*dynamodb.TransactWriteItemsOutput, error) {
				transactInput = input
				return &dynamodb.TransactWriteItemsOutput{}, nil
			},
		},
		SSM: &mockSSM{
			getParameter: func(_ context.Context, input *ssm.GetParameterInput) (*ssm.GetParameterOutput, error) {
				if !*input.WithDecryption {
					t.Error("SSM GetParameter must request decryption")
				}
				return &ssm.GetParameterOutput{
					Parameter: &ssmtypes.Parameter{Value: aws.String("strava-secret")},
				}, nil
			},
		},
		HTTPClient: &mockHTTPClient{
			do: func(req *http.Request) (*http.Response, error) {
				rawBody, _ := io.ReadAll(req.Body)
				receivedBody = string(rawBody)
				return &http.Response{
					StatusCode: http.StatusOK,
					Body:       io.NopCloser(strings.NewReader(`{"access_token":"tok","refresh_token":"ref","expires_at":1900000000,"athlete":{"id":42}}`)),
				}, nil
			},
		},
		TableName:         "UserLinks",
		StravaClientID:    "12345",
		ClientSecretParam: "/lightning-fitness-challenge/strava/client-secret",
		DashboardURL:      "https://kwagner.dev/lightning-fitness-challenge/dashboard",
		ChallengeURL:      "https://kwagner.dev/lightning-fitness-challenge",
		Now:               func() time.Time { return fixedNow },
	}

	response, err := app.Handler(context.Background(), events.APIGatewayV2HTTPRequest{
		QueryStringParameters: map[string]string{
			"state": "valid-state",
			"code":  "auth-code",
			"scope": "read,activity:read",
		},
	})
	if err != nil {
		t.Fatalf("Handler() error = %v", err)
	}
	if response.StatusCode != http.StatusFound {
		t.Fatalf("status = %d, want 302; body = %s", response.StatusCode, response.Body)
	}
	if got, want := response.Headers["Location"], "https://kwagner.dev/lightning-fitness-challenge/dashboard"; got != want {
		t.Errorf("Location = %q, want %q", got, want)
	}
	if !strings.Contains(receivedBody, "code=auth-code") || !strings.Contains(receivedBody, "client_secret=strava-secret") {
		t.Errorf("unexpected token exchange form body: %s", receivedBody)
	}
	if transactInput == nil || len(transactInput.TransactItems) != 2 {
		t.Fatalf("expected 2 transactional write items, got %v", transactInput)
	}

	userItem := transactInput.TransactItems[0].Put.Item
	reverseItem := transactInput.TransactItems[1].Put.Item
	if got, want := userItem["PK"].(*types.AttributeValueMemberS).Value, "USER#verified-sub"; got != want {
		t.Errorf("user PK = %q, want %q", got, want)
	}
	if got, want := userItem["SK"].(*types.AttributeValueMemberS).Value, "PROVIDER#STRAVA"; got != want {
		t.Errorf("user SK = %q, want %q", got, want)
	}
	if got, want := reverseItem["PK"].(*types.AttributeValueMemberS).Value, "STRAVA#42"; got != want {
		t.Errorf("reverse PK = %q, want %q", got, want)
	}
	if got, want := reverseItem["SK"].(*types.AttributeValueMemberS).Value, "LINK"; got != want {
		t.Errorf("reverse SK = %q, want %q", got, want)
	}
}

func TestHandlerRejectsMissingOrExpiredState(t *testing.T) {
	fixedNow := time.Date(2026, 12, 27, 14, 0, 0, 0, time.UTC)

	tests := []struct {
		name         string
		query        map[string]string
		deleteOutput *dynamodb.DeleteItemOutput
	}{
		{
			name:  "missing state param",
			query: map[string]string{},
		},
		{
			name:         "unknown or replayed state",
			query:        map[string]string{"state": "stale"},
			deleteOutput: &dynamodb.DeleteItemOutput{},
		},
		{
			name:  "expired state",
			query: map[string]string{"state": "expired"},
			deleteOutput: &dynamodb.DeleteItemOutput{
				Attributes: map[string]types.AttributeValue{
					"cognitoSub": &types.AttributeValueMemberS{Value: "verified-sub"},
					"expiresAt":  &types.AttributeValueMemberN{Value: strconv.FormatInt(fixedNow.Add(-time.Second).Unix(), 10)},
				},
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			app := &App{
				DynamoDB: &mockDynamoDB{
					deleteItem: func(context.Context, *dynamodb.DeleteItemInput) (*dynamodb.DeleteItemOutput, error) {
						return test.deleteOutput, nil
					},
					transactWriteItems: func(context.Context, *dynamodb.TransactWriteItemsInput) (*dynamodb.TransactWriteItemsOutput, error) {
						t.Fatal("TransactWriteItems should not be called")
						return nil, nil
					},
				},
				TableName:    "UserLinks",
				DashboardURL: "https://kwagner.dev/lightning-fitness-challenge/dashboard",
				ChallengeURL: "https://kwagner.dev/lightning-fitness-challenge",
				Now:          func() time.Time { return fixedNow },
			}

			response, err := app.Handler(context.Background(), events.APIGatewayV2HTTPRequest{
				QueryStringParameters: test.query,
			})
			if err != nil {
				t.Fatalf("Handler() error = %v", err)
			}
			if response.StatusCode != 400 {
				t.Fatalf("status = %d, want 400", response.StatusCode)
			}
		})
	}
}

func TestHandlerRedirectsSafelyOnProviderDenialOrMissingScope(t *testing.T) {
	fixedNow := time.Date(2026, 12, 27, 14, 0, 0, 0, time.UTC)

	tests := []struct {
		name     string
		query    map[string]string
		location string
	}{
		{
			name: "access denied",
			query: map[string]string{
				"state":             "valid-state",
				"error":             "access_denied",
				"error_description": "sensitive details",
			},
			location: "https://kwagner.dev/lightning-fitness-challenge?strava=denied",
		},
		{
			name: "missing required scope",
			query: map[string]string{
				"state": "valid-state",
				"code":  "auth-code",
				"scope": "read",
			},
			location: "https://kwagner.dev/lightning-fitness-challenge?strava=missing_scope",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			app := &App{
				DynamoDB: &mockDynamoDB{
					deleteItem: func(context.Context, *dynamodb.DeleteItemInput) (*dynamodb.DeleteItemOutput, error) {
						return &dynamodb.DeleteItemOutput{
							Attributes: map[string]types.AttributeValue{
								"cognitoSub": &types.AttributeValueMemberS{Value: "verified-sub"},
								"expiresAt":  &types.AttributeValueMemberN{Value: strconv.FormatInt(fixedNow.Add(time.Minute).Unix(), 10)},
							},
						}, nil
					},
					transactWriteItems: func(context.Context, *dynamodb.TransactWriteItemsInput) (*dynamodb.TransactWriteItemsOutput, error) {
						t.Fatal("TransactWriteItems should not be called")
						return nil, nil
					},
				},
				TableName:    "UserLinks",
				DashboardURL: "https://kwagner.dev/lightning-fitness-challenge/dashboard",
				ChallengeURL: "https://kwagner.dev/lightning-fitness-challenge",
				Now:          func() time.Time { return fixedNow },
			}

			response, err := app.Handler(context.Background(), events.APIGatewayV2HTTPRequest{
				QueryStringParameters: test.query,
			})
			if err != nil {
				t.Fatalf("Handler() error = %v", err)
			}
			if response.StatusCode != http.StatusFound {
				t.Fatalf("status = %d, want 302", response.StatusCode)
			}
			if got := response.Headers["Location"]; got != test.location {
				t.Errorf("Location = %q, want %q", got, test.location)
			}
		})
	}
}

func TestHandlerRedirectsWhenTransactionIsCanceled(t *testing.T) {
	fixedNow := time.Date(2026, 12, 27, 14, 0, 0, 0, time.UTC)

	app := &App{
		DynamoDB: &mockDynamoDB{
			deleteItem: func(context.Context, *dynamodb.DeleteItemInput) (*dynamodb.DeleteItemOutput, error) {
				return &dynamodb.DeleteItemOutput{
					Attributes: map[string]types.AttributeValue{
						"cognitoSub": &types.AttributeValueMemberS{Value: "verified-sub"},
						"expiresAt":  &types.AttributeValueMemberN{Value: strconv.FormatInt(fixedNow.Add(time.Minute).Unix(), 10)},
					},
				}, nil
			},
			transactWriteItems: func(context.Context, *dynamodb.TransactWriteItemsInput) (*dynamodb.TransactWriteItemsOutput, error) {
				return nil, &types.TransactionCanceledException{}
			},
		},
		SSM: &mockSSM{
			getParameter: func(context.Context, *ssm.GetParameterInput) (*ssm.GetParameterOutput, error) {
				return &ssm.GetParameterOutput{
					Parameter: &ssmtypes.Parameter{Value: aws.String("strava-secret")},
				}, nil
			},
		},
		HTTPClient: &mockHTTPClient{
			do: func(*http.Request) (*http.Response, error) {
				return &http.Response{
					StatusCode: http.StatusOK,
					Body:       io.NopCloser(strings.NewReader(`{"access_token":"tok","refresh_token":"ref","expires_at":1900000000,"athlete":{"id":42}}`)),
				}, nil
			},
		},
		TableName:         "UserLinks",
		StravaClientID:    "12345",
		ClientSecretParam: "/lightning-fitness-challenge/strava/client-secret",
		DashboardURL:      "https://kwagner.dev/lightning-fitness-challenge/dashboard",
		ChallengeURL:      "https://kwagner.dev/lightning-fitness-challenge",
		Now:               func() time.Time { return fixedNow },
	}

	response, err := app.Handler(context.Background(), events.APIGatewayV2HTTPRequest{
		QueryStringParameters: map[string]string{
			"state": "valid-state",
			"code":  "auth-code",
			"scope": "activity:read_all",
		},
	})
	if err != nil {
		t.Fatalf("Handler() error = %v", err)
	}
	if response.StatusCode != http.StatusFound {
		t.Fatalf("status = %d, want 302", response.StatusCode)
	}
	if got, want := response.Headers["Location"], "https://kwagner.dev/lightning-fitness-challenge?strava=already_linked"; got != want {
		t.Errorf("Location = %q, want %q", got, want)
	}
}
