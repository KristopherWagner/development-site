package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

type DynamoDBAPI interface {
	GetItem(ctx context.Context, params *dynamodb.GetItemInput, optFns ...func(*dynamodb.Options)) (*dynamodb.GetItemOutput, error)
}

type App struct {
	Client    DynamoDBAPI
	TableName string
}

type StravaLinkStatus struct {
	Linked bool `json:"linked"`
}

type APIError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (app *App) Handler(ctx context.Context, request events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	sub, ok := cognitoSubject(request)
	if !ok {
		return jsonResponse(401, APIError{
			Code:    "unauthorized",
			Message: "Authentication is required.",
		})
	}

	result, err := app.Client.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(app.TableName),
		Key: map[string]types.AttributeValue{
			"PK": &types.AttributeValueMemberS{Value: "USER#" + sub},
			"SK": &types.AttributeValueMemberS{Value: "PROVIDER#STRAVA"},
		},
		ConsistentRead:       aws.Bool(true),
		ProjectionExpression: aws.String("PK"),
	})
	if err != nil {
		log.Printf("get Strava link from DynamoDB failed: %v", err)
		return jsonResponse(500, APIError{
			Code:    "internal_error",
			Message: "The request could not be completed.",
		})
	}
	if result == nil {
		log.Print("get Strava link from DynamoDB returned a nil result")
		return jsonResponse(500, APIError{
			Code:    "internal_error",
			Message: "The request could not be completed.",
		})
	}

	return jsonResponse(200, StravaLinkStatus{Linked: len(result.Item) > 0})
}

func cognitoSubject(request events.APIGatewayV2HTTPRequest) (string, bool) {
	if request.RequestContext.Authorizer == nil || request.RequestContext.Authorizer.JWT == nil {
		return "", false
	}

	sub := strings.TrimSpace(request.RequestContext.Authorizer.JWT.Claims["sub"])
	return sub, sub != ""
}

func jsonResponse(statusCode int, body any) (events.APIGatewayV2HTTPResponse, error) {
	encodedBody, err := json.Marshal(body)
	if err != nil {
		return events.APIGatewayV2HTTPResponse{}, fmt.Errorf("encode API response: %w", err)
	}

	return events.APIGatewayV2HTTPResponse{
		StatusCode: statusCode,
		Headers: map[string]string{
			"Content-Type": "application/json",
		},
		Body: string(encodedBody),
	}, nil
}

func main() {
	cfg, err := config.LoadDefaultConfig(context.Background())
	if err != nil {
		panic(fmt.Errorf("load AWS configuration: %w", err))
	}

	tableName := os.Getenv("TABLE_NAME")
	if tableName == "" {
		panic(errors.New("TABLE_NAME environment variable is not set"))
	}

	app := &App{
		Client:    dynamodb.NewFromConfig(cfg),
		TableName: tableName,
	}
	lambda.Start(app.Handler)
}
