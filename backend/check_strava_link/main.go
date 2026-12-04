package main

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

type DynamoDBAPI interface {
	GetItem(ctx context.Context, params *dynamodb.GetItemInput, optFns ...func(*dynamodb.Options)) (*dynamodb.GetItemOutput, error)
}

type Request struct {
	CognitoSub string `json:"cognitoSub"`
}

type Response struct {
	IsLinked bool   `json:"isLinked"`
	Error     string `json:"error,omitempty"`
}

type App struct {
	Client    DynamoDBAPI
	TableName string
}

func (app *App) Handler(ctx context.Context, req Request) (Response, error) {
	if req.CognitoSub == "" {
		return Response{}, errors.New("cognitoSub is required")
	}

	result, err := app.Client.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(app.TableName),
		Key: map[string]types.AttributeValue{
			"PK": &types.AttributeValueMemberS{Value: "USER#" + req.CognitoSub},
			"SK": &types.AttributeValueMemberS{Value: "PROVIDER#STRAVA"},
		},
		ConsistentRead:       aws.Bool(true),
		ProjectionExpression: aws.String("PK"),
	})

	if err != nil {
		return Response{}, fmt.Errorf("get link item: %w", err)
	}

	return Response{IsLinked: len(result.Item) > 0}, nil
}

func main() {
	cfg, err := config.LoadDefaultConfig(context.TODO())
	if err != nil {
		panic(err)
	}

	tableName := os.Getenv("TABLE_NAME")
	if tableName == "" {
		panic("TABLE_NAME environment variable is not set")
	}

	app := &App{
		Client:    dynamodb.NewFromConfig(cfg),
		TableName: tableName,
	}

	lambda.Start(app.Handler)
}
