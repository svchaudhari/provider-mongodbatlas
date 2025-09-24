/*
Copyright 2024 The Crossplane Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package aws

import (
	"context"
	"encoding/json"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
	"github.com/pkg/errors"
)

// Client wraps AWS services for Secrets Manager operations
type Client struct {
	SecretsManagerClient *secretsmanager.Client
	Region               string
}

// NewClient creates a new AWS client with Secrets Manager service
func NewClient(ctx context.Context, region string) (*Client, error) {
	cfg, err := config.LoadDefaultConfig(ctx, config.WithRegion(region))
	if err != nil {
		return nil, errors.Wrap(err, "cannot load AWS config")
	}

	return &Client{
		SecretsManagerClient: secretsmanager.NewFromConfig(cfg),
		Region:               region,
	}, nil
}

// GetSecret retrieves and decrypts a secret from AWS Secrets Manager
func (c *Client) GetSecret(ctx context.Context, secretName string) ([]byte, error) {
	input := &secretsmanager.GetSecretValueInput{
		SecretId: aws.String(secretName),
	}

	result, err := c.SecretsManagerClient.GetSecretValue(ctx, input)
	if err != nil {
		return nil, errors.Wrap(err, "cannot get secret from AWS Secrets Manager")
	}

	if result.SecretString == nil {
		return nil, errors.New("secret string is nil")
	}

	return []byte(*result.SecretString), nil
}

// ExtractCredentialFromSecret extracts a specific credential key from a JSON secret
func (c *Client) ExtractCredentialFromSecret(ctx context.Context, secretName, secretKey string) ([]byte, error) {
	secretData, err := c.GetSecret(ctx, secretName)
	if err != nil {
		return nil, err
	}

	// If no specific key is requested, return the entire secret
	if secretKey == "" || secretKey == "credentials" {
		return secretData, nil
	}

	// Parse JSON and extract specific key
	var secretMap map[string]interface{}
	if err := json.Unmarshal(secretData, &secretMap); err != nil {
		return nil, errors.Wrap(err, "cannot unmarshal secret JSON")
	}

	value, exists := secretMap[secretKey]
	if !exists {
		return nil, errors.Errorf("key %q not found in secret", secretKey)
	}

	// Re-marshal the extracted value
	result, err := json.Marshal(value)
	if err != nil {
		return nil, errors.Wrap(err, "cannot marshal extracted credential")
	}

	return result, nil
}

// IsNotFoundError checks if an error is a not found error from AWS services
func IsNotFoundError(err error) bool {
	if err == nil {
		return false
	}

	// Check for AWS Secrets Manager ResourceNotFoundException
	var notFoundErr *secretsmanager.ResourceNotFoundType
	return errors.As(err, &notFoundErr)
}
