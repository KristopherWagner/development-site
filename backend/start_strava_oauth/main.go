package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

const (
	stravaAuthorizeEndpoint = "https://www.strava.com/oauth/authorize"
	stravaRequiredScope     = "activity:read"
	oauthStateTTL           = 10 * time.Minute
	oauthStateByteLength    = 32
)

type DynamoDBAPI interface {
	GetItem(ctx context.Context, params *dynamodb.GetItemInput, optFns ...func(*dynamodb.Options)) (*dynamodb.GetItemOutput, error)
	PutItem(ctx context.Context, params *dynamodb.PutItemInput, optFns ...func(*dynamodb.Options)) (*dynamodb.PutItemOutput, error)
}

type App struct {
	Client         DynamoDBAPI
	TableName      string
	StravaClientID string
	RedirectURI    string
	Scope          string
	Now            func() time.Time
	GenerateState  func() (string, error)
}

type StravaOAuthStartResponse struct {
	AuthorizationURL string `json:"authorizationUrl"`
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

	existing, err := app.Client.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(app.TableName),
		Key: map[string]types.AttributeValue{
			"PK": &types.AttributeValueMemberS{Value: "USER#" + sub},
			"SK": &types.AttributeValueMemberS{Value: "PROVIDER#STRAVA"},
		},
		ConsistentRead:       aws.Bool(true),
		ProjectionExpression: aws.String("PK"),
	})
	if err != nil || existing == nil {
		log.Printf("check existing Strava link failed: %v", err)
		return jsonResponse(500, APIError{
			Code:    "internal_error",
			Message: "The request could not be completed.",
		})
	}
	if len(existing.Item) > 0 {
		return jsonResponse(409, APIError{
			Code:    "strava_already_linked",
			Message: "A Strava account is already linked.",
		})
	}

	generateState := app.GenerateState
	if generateState == nil {
		generateState = newRandomState
	}
	rawState, err := generateState()
	if err != nil {
		log.Printf("generate OAuth state failed: %v", err)
		return jsonResponse(500, APIError{
			Code:    "internal_error",
			Message: "The request could not be completed.",
		})
	}

	nowFn := app.Now
	if nowFn == nil {
		nowFn = time.Now
	}
	now := nowFn().UTC()
	expiresAt := now.Add(oauthStateTTL).Unix()

	_, err = app.Client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(app.TableName),
		Item: map[string]types.AttributeValue{
			"PK":         &types.AttributeValueMemberS{Value: "OAUTH#STRAVA#" + hashState(rawState)},
			"SK":         &types.AttributeValueMemberS{Value: "PENDING"},
			"cognitoSub": &types.AttributeValueMemberS{Value: sub},
			"createdAt":  &types.AttributeValueMemberS{Value: now.Format(time.RFC3339)},
			"expiresAt":  &types.AttributeValueMemberN{Value: strconv.FormatInt(expiresAt, 10)},
		},
		ConditionExpression: aws.String("attribute_not_exists(PK)"),
	})
	if err != nil {
		log.Printf("store OAuth state failed: %v", err)
		return jsonResponse(500, APIError{
			Code:    "internal_error",
			Message: "The request could not be completed.",
		})
	}

	scope := app.Scope
	if scope == "" {
		scope = stravaRequiredScope
	}

	authURL := buildAuthorizationURL(app.StravaClientID, app.RedirectURI, scope, rawState)
	return jsonResponse(200, StravaOAuthStartResponse{AuthorizationURL: authURL})
}

func buildAuthorizationURL(clientID, redirectURI, scope, state string) string {
	query := url.Values{}
	query.Set("client_id", clientID)
	query.Set("redirect_uri", redirectURI)
	query.Set("response_type", "code")
	query.Set("approval_prompt", "auto")
	query.Set("scope", scope)
	query.Set("state", state)
	return stravaAuthorizeEndpoint + "?" + query.Encode()
}

func newRandomState() (string, error) {
	buffer := make([]byte, oauthStateByteLength)
	if _, err := rand.Read(buffer); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buffer), nil
}

func hashState(rawState string) string {
	digest := sha256.Sum256([]byte(rawState))
	return hex.EncodeToString(digest[:])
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

func mustEnv(name string) string {
	value := strings.TrimSpace(os.Getenv(name))
	if value == "" {
		panic(errors.New(name + " environment variable is not set"))
	}
	return value
}

func main() {
	cfg, err := config.LoadDefaultConfig(context.Background())
	if err != nil {
		panic(fmt.Errorf("load AWS configuration: %w", err))
	}

	scope := strings.TrimSpace(os.Getenv("STRAVA_SCOPE"))
	if scope == "" {
		scope = stravaRequiredScope
	}

	app := &App{
		Client:         dynamodb.NewFromConfig(cfg),
		TableName:      mustEnv("TABLE_NAME"),
		StravaClientID: mustEnv("STRAVA_CLIENT_ID"),
		RedirectURI:    mustEnv("STRAVA_REDIRECT_URI"),
		Scope:          scope,
	}
	lambda.Start(app.Handler)
}
