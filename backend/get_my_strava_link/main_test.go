package main

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

type mockDynamoDB struct {
	getItem func(context.Context, *dynamodb.GetItemInput) (*dynamodb.GetItemOutput, error)
}

func (mock *mockDynamoDB) GetItem(ctx context.Context, input *dynamodb.GetItemInput, _ ...func(*dynamodb.Options)) (*dynamodb.GetItemOutput, error) {
	return mock.getItem(ctx, input)
}

func TestHandlerReturnsLinkStatusForVerifiedCognitoSubject(t *testing.T) {
	tests := []struct {
		name           string
		item           map[string]types.AttributeValue
		expectedLinked bool
	}{
		{
			name: "linked user",
			item: map[string]types.AttributeValue{
				"PK": &types.AttributeValueMemberS{Value: "USER#verified-sub"},
			},
			expectedLinked: true,
		},
		{
			name:           "unlinked user",
			item:           nil,
			expectedLinked: false,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var receivedInput *dynamodb.GetItemInput
			app := &App{
				Client: &mockDynamoDB{
					getItem: func(_ context.Context, input *dynamodb.GetItemInput) (*dynamodb.GetItemOutput, error) {
						receivedInput = input
						return &dynamodb.GetItemOutput{Item: test.item}, nil
					},
				},
				TableName: "UserLinks",
			}

			request := authorizedRequest("verified-sub")
			request.Body = `{"cognitoSub":"attacker-sub"}`
			request.QueryStringParameters = map[string]string{"cognitoSub": "attacker-sub"}

			response, err := app.Handler(context.Background(), request)
			if err != nil {
				t.Fatalf("Handler() error = %v", err)
			}
			if response.StatusCode != 200 {
				t.Fatalf("Handler() status = %d, want 200; body = %s", response.StatusCode, response.Body)
			}
			if response.Headers["Content-Type"] != "application/json" {
				t.Errorf("Content-Type = %q, want application/json", response.Headers["Content-Type"])
			}

			var body StravaLinkStatus
			if err := json.Unmarshal([]byte(response.Body), &body); err != nil {
				t.Fatalf("decode response body: %v", err)
			}
			if body.Linked != test.expectedLinked {
				t.Errorf("linked = %t, want %t", body.Linked, test.expectedLinked)
			}

			if receivedInput == nil {
				t.Fatal("DynamoDB GetItem was not called")
			}
			if got, want := *receivedInput.TableName, "UserLinks"; got != want {
				t.Errorf("TableName = %q, want %q", got, want)
			}
			if got, want := receivedInput.Key["PK"].(*types.AttributeValueMemberS).Value, "USER#verified-sub"; got != want {
				t.Errorf("partition key = %q, want %q", got, want)
			}
			if got, want := receivedInput.Key["SK"].(*types.AttributeValueMemberS).Value, "PROVIDER#STRAVA"; got != want {
				t.Errorf("sort key = %q, want %q", got, want)
			}
			if !*receivedInput.ConsistentRead {
				t.Error("GetItem should use a consistent read")
			}
			if got, want := *receivedInput.ProjectionExpression, "PK"; got != want {
				t.Errorf("ProjectionExpression = %q, want %q", got, want)
			}
		})
	}
}

func TestHandlerRejectsMissingCognitoSubject(t *testing.T) {
	tests := []struct {
		name    string
		request events.APIGatewayV2HTTPRequest
	}{
		{
			name:    "missing authorizer",
			request: events.APIGatewayV2HTTPRequest{},
		},
		{
			name:    "missing subject claim",
			request: authorizedRequest(""),
		},
		{
			name:    "blank subject claim",
			request: authorizedRequest("  "),
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			called := false
			app := &App{
				Client: &mockDynamoDB{
					getItem: func(context.Context, *dynamodb.GetItemInput) (*dynamodb.GetItemOutput, error) {
						called = true
						return nil, nil
					},
				},
				TableName: "UserLinks",
			}

			response, err := app.Handler(context.Background(), test.request)
			if err != nil {
				t.Fatalf("Handler() error = %v", err)
			}
			if response.StatusCode != 401 {
				t.Errorf("Handler() status = %d, want 401", response.StatusCode)
			}
			if called {
				t.Error("DynamoDB should not be called without a Cognito subject")
			}
		})
	}
}

func TestHandlerReturnsGenericServerErrorWhenDynamoDBFails(t *testing.T) {
	app := &App{
		Client: &mockDynamoDB{
			getItem: func(context.Context, *dynamodb.GetItemInput) (*dynamodb.GetItemOutput, error) {
				return nil, errors.New("sensitive internal detail")
			},
		},
		TableName: "UserLinks",
	}

	response, err := app.Handler(context.Background(), authorizedRequest("verified-sub"))
	if err != nil {
		t.Fatalf("Handler() error = %v", err)
	}
	if response.StatusCode != 500 {
		t.Fatalf("Handler() status = %d, want 500", response.StatusCode)
	}
	if got, want := response.Body, `{"code":"internal_error","message":"The request could not be completed."}`; got != want {
		t.Errorf("response body = %s, want %s", got, want)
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
