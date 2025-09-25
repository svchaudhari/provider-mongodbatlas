package aws

import (
	"context"
	"encoding/json"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager/types"
	"github.com/pkg/errors"
)

// SecretData represents the expected MongoDB Atlas secret schema
type SecretData struct {
	PublicKey  string   `json:"publicKey"`
	PrivateKey string   `json:"privateKey"`
	OrgID      string   `json:"orgId"`
	Roles      []string `json:"roles"`
}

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
func (c *Client) GetSecret(ctx context.Context, secretName string) (*SecretData, error) {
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

	var data SecretData
	if err := json.Unmarshal([]byte(*result.SecretString), &data); err != nil {
		return nil, errors.Wrap(err, "cannot unmarshal secret JSON into SecretData")
	}

	return &data, nil
}

// ExtractCredentialFromSecret extracts a specific credential key from a JSON secret
// Valid keys: "publicKey", "privateKey", "orgId", "roles"
func (c *Client) ExtractCredentialFromSecret(ctx context.Context, secretName, secretKey string) ([]byte, error) {
	secretData, err := c.GetSecret(ctx, secretName)
	if err != nil {
		return nil, err
	}

	// If no key provided, return the full JSON
	if secretKey == "" || secretKey == "credentials" {
		return json.Marshal(secretData)
	}

	// Convert to map for flexible lookup
	secretMap := map[string]interface{}{
		"publicKey":  secretData.PublicKey,
		"privateKey": secretData.PrivateKey,
		"orgId":      secretData.OrgID,
		"roles":      secretData.Roles,
	}

	value, exists := secretMap[secretKey]
	if !exists {
		return nil, errors.Errorf("key %q not found in secret", secretKey)
	}

	return json.Marshal(value)
}

// IsNotFoundError checks if an error is a not found error from AWS services
func IsNotFoundError(err error) bool {
	if err == nil {
		return false
	}

	var notFoundErr *types.ResourceNotFoundException
	return errors.As(err, &notFoundErr)
}
