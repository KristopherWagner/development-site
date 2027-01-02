package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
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
	"github.com/aws/aws-sdk-go-v2/service/ssm"
)

const (
	stravaTokenEndpoint = "https://www.strava.com/oauth/token"
	stravaRequiredScope = "activity:read"
	stravaHTTPTimeout   = 5 * time.Second
)

type DynamoDBAPI interface {
	DeleteItem(ctx context.Context, params *dynamodb.DeleteItemInput, optFns ...func(*dynamodb.Options)) (*dynamodb.DeleteItemOutput, error)
	TransactWriteItems(ctx context.Context, params *dynamodb.TransactWriteItemsInput, optFns ...func(*dynamodb.Options)) (*dynamodb.TransactWriteItemsOutput, error)
}

type SSMAPI interface {
	GetParameter(ctx context.Context, params *ssm.GetParameterInput, optFns ...func(*ssm.Options)) (*ssm.GetParameterOutput, error)
}

type HTTPClient interface {
	Do(req *http.Request) (*http.Response, error)
}

type App struct {
	DynamoDB          DynamoDBAPI
	SSM               SSMAPI
	HTTPClient        HTTPClient
	TableName         string
	StravaClientID    string
	ClientSecretParam string
	TokenEndpoint     string
	RequiredScope     string
	DashboardURL      string
	ChallengeURL      string
	Now               func() time.Time
}

type APIError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type stravaTokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresAt    int64  `json:"expires_at"`
	Athlete      struct {
		ID int64 `json:"id"`
	} `json:"athlete"`
}

func (app *App) Handler(ctx context.Context, request events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	rawState := strings.TrimSpace(request.QueryStringParameters["state"])
	if rawState == "" {
		return invalidStateResponse()
	}

	nowFn := app.Now
	if nowFn == nil {
		nowFn = time.Now
	}
	now := nowFn().UTC()

	cognitoSub, ok, err := app.consumeState(ctx, rawState, now)
	if err != nil {
		log.Printf("consume OAuth state failed: %v", err)
		return jsonResponse(500, APIError{
			Code:    "internal_error",
			Message: "The request could not be completed.",
		})
	}
	if !ok {
		return invalidStateResponse()
	}

	if providerError := strings.TrimSpace(request.QueryStringParameters["error"]); providerError != "" {
		log.Printf("Strava OAuth returned error category=%s", providerError)
		return redirectResponse(app.challengeStatusURL("denied")), nil
	}

	code := strings.TrimSpace(request.QueryStringParameters["code"])
	if code == "" {
		return redirectResponse(app.challengeStatusURL("error")), nil
	}

	grantedScope := strings.TrimSpace(request.QueryStringParameters["scope"])
	requiredScope := app.RequiredScope
	if requiredScope == "" {
		requiredScope = stravaRequiredScope
	}
	if !hasRequiredScope(grantedScope, requiredScope) {
		log.Printf("Strava OAuth missing required scope=%s", requiredScope)
		return redirectResponse(app.challengeStatusURL("missing_scope")), nil
	}

	clientSecret, err := app.loadClientSecret(ctx)
	if err != nil {
		log.Printf("load Strava client secret failed: %v", err)
		return redirectResponse(app.challengeStatusURL("error")), nil
	}

	tokens, err := app.exchangeCode(ctx, code, clientSecret)
	if err != nil {
		log.Printf("exchange Strava authorization code failed: %v", err)
		return redirectResponse(app.challengeStatusURL("error")), nil
	}

	if err := app.storeLink(ctx, cognitoSub, grantedScope, tokens, now); err != nil {
		var canceled *types.TransactionCanceledException
		if errors.As(err, &canceled) {
			return redirectResponse(app.challengeStatusURL("already_linked")), nil
		}
		log.Printf("store Strava link failed: %v", err)
		return redirectResponse(app.challengeStatusURL("error")), nil
	}

	return redirectResponse(app.DashboardURL), nil
}

func (app *App) consumeState(ctx context.Context, rawState string, now time.Time) (string, bool, error) {
	output, err := app.DynamoDB.DeleteItem(ctx, &dynamodb.DeleteItemInput{
		TableName: aws.String(app.TableName),
		Key: map[string]types.AttributeValue{
			"PK": &types.AttributeValueMemberS{Value: "OAUTH#STRAVA#" + hashState(rawState)},
			"SK": &types.AttributeValueMemberS{Value: "PENDING"},
		},
		ReturnValues: types.ReturnValueAllOld,
	})
	if err != nil {
		return "", false, err
	}
	if output == nil || len(output.Attributes) == 0 {
		return "", false, nil
	}

	subAttr, ok := output.Attributes["cognitoSub"].(*types.AttributeValueMemberS)
	if !ok || strings.TrimSpace(subAttr.Value) == "" {
		return "", false, nil
	}

	expiresAttr, ok := output.Attributes["expiresAt"].(*types.AttributeValueMemberN)
	if !ok {
		return "", false, nil
	}
	expiresAt, err := strconv.ParseInt(expiresAttr.Value, 10, 64)
	if err != nil || expiresAt <= now.Unix() {
		return "", false, nil
	}

	return subAttr.Value, true, nil
}

func (app *App) loadClientSecret(ctx context.Context) (string, error) {
	output, err := app.SSM.GetParameter(ctx, &ssm.GetParameterInput{
		Name:           aws.String(app.ClientSecretParam),
		WithDecryption: aws.Bool(true),
	})

	if err != nil {
		return "", err
	}

	isClientSecretEmpty := output == nil
	isClientSecretEmpty = isClientSecretEmpty || output.Parameter.Value == nil
	isClientSecretEmpty = isClientSecretEmpty || strings.TrimSpace(*output.Parameter.Value) == ""

	if isClientSecretEmpty {
		return "", errors.New("Strava client secret parameter is empty")
	}

	return strings.TrimSpace(*output.Parameter.Value), nil
}

func (app *App) exchangeCode(ctx context.Context, code, clientSecret string) (*stravaTokenResponse, error) {
	endpoint := app.TokenEndpoint
	if endpoint == "" {
		endpoint = stravaTokenEndpoint
	}

	form := url.Values{}
	form.Set("client_id", app.StravaClientID)
	form.Set("client_secret", clientSecret)
	form.Set("code", code)
	form.Set("grant_type", "authorization_code")

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	httpClient := app.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{Timeout: stravaHTTPTimeout}
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("token endpoint returned HTTP %d", resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, err
	}

	var tokens stravaTokenResponse
	if err := json.Unmarshal(body, &tokens); err != nil {
		return nil, err
	}
	if tokens.AccessToken == "" || tokens.RefreshToken == "" || tokens.Athlete.ID <= 0 || tokens.ExpiresAt <= 0 {
		return nil, errors.New("token response missing required fields")
	}
	return &tokens, nil
}

func (app *App) storeLink(ctx context.Context, cognitoSub, grantedScope string, tokens *stravaTokenResponse, now time.Time) error {
	athleteID := strconv.FormatInt(tokens.Athlete.ID, 10)
	updatedAt := now.Format(time.RFC3339)

	_, err := app.DynamoDB.TransactWriteItems(ctx, &dynamodb.TransactWriteItemsInput{
		TransactItems: []types.TransactWriteItem{
			{
				Put: &types.Put{
					TableName:           aws.String(app.TableName),
					ConditionExpression: aws.String("attribute_not_exists(PK)"),
					Item: map[string]types.AttributeValue{
						"PK":              &types.AttributeValueMemberS{Value: "USER#" + cognitoSub},
						"SK":              &types.AttributeValueMemberS{Value: "PROVIDER#STRAVA"},
						"stravaAthleteId": &types.AttributeValueMemberS{Value: athleteID},
						"accessToken":     &types.AttributeValueMemberS{Value: tokens.AccessToken},
						"refreshToken":    &types.AttributeValueMemberS{Value: tokens.RefreshToken},
						"expiresAt":       &types.AttributeValueMemberN{Value: strconv.FormatInt(tokens.ExpiresAt, 10)},
						"grantedScopes":   &types.AttributeValueMemberS{Value: grantedScope},
						"updatedAt":       &types.AttributeValueMemberS{Value: updatedAt},
						"version":         &types.AttributeValueMemberN{Value: "1"},
					},
				},
			},
			{
				Put: &types.Put{
					TableName:           aws.String(app.TableName),
					ConditionExpression: aws.String("attribute_not_exists(PK)"),
					Item: map[string]types.AttributeValue{
						"PK":         &types.AttributeValueMemberS{Value: "STRAVA#" + athleteID},
						"SK":         &types.AttributeValueMemberS{Value: "LINK"},
						"cognitoSub": &types.AttributeValueMemberS{Value: cognitoSub},
						"updatedAt":  &types.AttributeValueMemberS{Value: updatedAt},
					},
				},
			},
		},
	})
	return err
}

func (app *App) challengeStatusURL(status string) string {
	return app.ChallengeURL + "?strava=" + url.QueryEscape(status)
}

func hasRequiredScope(grantedScope, requiredScope string) bool {
	for _, scope := range strings.Split(grantedScope, ",") {
		trimmed := strings.TrimSpace(scope)
		if trimmed == requiredScope {
			return true
		}
		if requiredScope == "activity:read" && trimmed == "activity:read_all" {
			return true
		}
	}
	return false
}

func hashState(rawState string) string {
	digest := sha256.Sum256([]byte(rawState))
	return hex.EncodeToString(digest[:])
}

func invalidStateResponse() (events.APIGatewayV2HTTPResponse, error) {
	return jsonResponse(400, APIError{
		Code:    "invalid_oauth_state",
		Message: "The authorization request is invalid or has expired.",
	})
}

func redirectResponse(location string) events.APIGatewayV2HTTPResponse {
	return events.APIGatewayV2HTTPResponse{
		StatusCode: http.StatusFound,
		Headers: map[string]string{
			"Location":      location,
			"Cache-Control": "no-store",
		},
	}
}

func jsonResponse(statusCode int, body any) (events.APIGatewayV2HTTPResponse, error) {
	encodedBody, err := json.Marshal(body)
	if err != nil {
		return events.APIGatewayV2HTTPResponse{}, fmt.Errorf("encode API response: %w", err)
	}

	return events.APIGatewayV2HTTPResponse{
		StatusCode: statusCode,
		Headers: map[string]string{
			"Content-Type":  "application/json",
			"Cache-Control": "no-store",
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

	requiredScope := strings.TrimSpace(os.Getenv("STRAVA_SCOPE"))
	if requiredScope == "" {
		requiredScope = stravaRequiredScope
	}

	app := &App{
		DynamoDB:          dynamodb.NewFromConfig(cfg),
		SSM:               ssm.NewFromConfig(cfg),
		HTTPClient:        &http.Client{Timeout: stravaHTTPTimeout},
		TableName:         mustEnv("TABLE_NAME"),
		StravaClientID:    mustEnv("STRAVA_CLIENT_ID"),
		ClientSecretParam: mustEnv("STRAVA_CLIENT_SECRET_PARAM"),
		RequiredScope:     requiredScope,
		DashboardURL:      mustEnv("DASHBOARD_URL"),
		ChallengeURL:      mustEnv("CHALLENGE_URL"),
	}
	lambda.Start(app.Handler)
}
