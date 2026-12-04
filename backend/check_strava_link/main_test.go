package main

import (
	"context"
	"errors"
	"testing"

	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

// MockDynamoDB implements the DynamoDBAPI interface for testing.
type MockDynamoDB struct {
	GetItemFunc func(ctx context.Context, params *dynamodb.GetItemInput) (*dynamodb.GetItemOutput, error)
}

func (m *MockDynamoDB) GetItem(ctx context.Context, params *dynamodb.GetItemInput, optFns ...func(*dynamodb.Options)) (*dynamodb.GetItemOutput, error) {
	return m.GetItemFunc(ctx, params)
}

func TestHandler(t *testing.T) {
	tests := []struct {
		name           string
		cognitoSub     string
		mockResponse   *dynamodb.GetItemOutput
		mockError      error
		expectedLinked bool
		expectedErr    bool
	}{
		{
			name:           "User is linked",
			cognitoSub:     "user123",
			mockResponse:   &dynamodb.GetItemOutput{Item: map[string]types.AttributeValue{"PK": &types.AttributeValueMemberS{Value: "USER#user123"}}},
			mockError:      nil,
			expectedLinked: true,
			expectedErr:    false,
		},
		{
			name:           "User is not linked",
			cognitoSub:     "user456",
			mockResponse:   &dynamodb.GetItemOutput{Item: nil},
			mockError:      nil,
			expectedLinked: false,
			expectedErr:    false,
		},
		{
			name:           "DynamoDB error",
			cognitoSub:     "user789",
			mockResponse:   nil,
			mockError:      errors.New("dynamodb error"),
			expectedLinked: false,
			expectedErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := &MockDynamoDB{
				GetItemFunc: func(ctx context.Context, params *dynamodb.GetItemInput) (*dynamodb.GetItemOutput, error) {
					return tt.mockResponse, tt.mockError
				},
			}

			app := &App{
				Client:    mock,
				TableName: "TestTable",
			}

			resp, err := app.Handler(context.Background(), Request{CognitoSub: tt.cognitoSub})

			if (err != nil) != tt.expectedErr {
				t.Errorf("Handler() error = %v, expectedErr %v", err, tt.expectedErr)
			}

			if resp.IsLinked != tt.expectedLinked {
				t.Errorf("Handler() IsLinked = %v, expected %v", resp.IsLinked, tt.expectedLinked)
			}
		})
	}
}
