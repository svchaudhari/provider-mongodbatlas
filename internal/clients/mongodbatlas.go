/*
Copyright 2021 The Crossplane Authors.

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

package clients

import (
	"context"
	"encoding/json"

	"github.com/crossplane/crossplane-runtime/pkg/resource"
	"github.com/pkg/errors"
	"github.com/upbound/upjet/pkg/terraform"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/crossplane-contrib/provider-mongodbatlas/apis/v1beta1"
	awsclient "github.com/crossplane-contrib/provider-mongodbatlas/internal/clients/aws"
	xpv1 "github.com/crossplane/crossplane-runtime/apis/common/v1"
)

const (
	keyPublicKey  = "public_key"
	keyPrivateKey = "private_key"

	// AWS credential source constant
	CredentialsSourceAWS xpv1.CredentialsSource = "AWS"
)

const (
	// error messages
	errNoProviderConfig        = "no providerConfigRef provided"
	errGetProviderConfig       = "cannot get referenced ProviderConfig"
	errTrackUsage              = "cannot track ProviderConfig usage"
	errExtractCredentials      = "cannot extract credentials"
	errUnmarshalCredentials    = "cannot unmarshal mongodbatlas credentials as JSON"
	errInvalidCredentialsSource = "invalid credentials source for AWS"
	errCreateAWSClient         = "cannot create AWS client"
	errGetAWSCredentials       = "cannot get credentials from AWS Secrets Manager"
)

// TerraformSetupBuilder builds Terraform a terraform.SetupFn function which
// returns Terraform provider setup configuration with enhanced AWS support
func TerraformSetupBuilder(version, providerSource, providerVersion string) terraform.SetupFn {
	return func(ctx context.Context, client client.Client, mg resource.Managed) (terraform.Setup, error) {
		ps := terraform.Setup{
			Version: version,
			Requirement: terraform.ProviderRequirement{
				Source:  providerSource,
				Version: providerVersion,
			},
		}

		configRef := mg.GetProviderConfigReference()
		if configRef == nil {
			return ps, errors.New(errNoProviderConfig)
		}

		pc := &v1beta1.ProviderConfig{}
		if err := client.Get(ctx, types.NamespacedName{Name: configRef.Name}, pc); err != nil {
			return ps, errors.Wrap(err, errGetProviderConfig)
		}

		t := resource.NewProviderConfigUsageTracker(client, &v1beta1.ProviderConfigUsage{})
		if err := t.Track(ctx, mg); err != nil {
			return ps, errors.Wrap(err, errTrackUsage)
		}

		// Extract credentials based on source type
		var data []byte
		var err error

		switch pc.Spec.Credentials.Source {
		case CredentialsSourceAWS:
			data, err = extractAWSCredentials(ctx, pc)
		default:
			// Use standard Kubernetes secret extraction for backward compatibility
			data, err = resource.CommonCredentialExtractor(
				ctx, 
				pc.Spec.Credentials.Source, 
				client, 
				pc.Spec.Credentials.CommonCredentialSelectors,
			)
		}

		if err != nil {
			return ps, errors.Wrap(err, errExtractCredentials)
		}

		mongodbatlasCreds := map[string]string{}
		if err := json.Unmarshal(data, &mongodbatlasCreds); err != nil {
			return ps, errors.Wrap(err, errUnmarshalCredentials)
		}

		ps.Configuration = map[string]any{}
		if v, ok := mongodbatlasCreds[keyPublicKey]; ok {
			ps.Configuration[keyPublicKey] = v
		}
		if v, ok := mongodbatlasCreds[keyPrivateKey]; ok {
			ps.Configuration[keyPrivateKey] = v
		}

		return ps, nil
	}
}

// extractAWSCredentials extracts credentials from AWS Secrets Manager
func extractAWSCredentials(ctx context.Context, pc *v1beta1.ProviderConfig) ([]byte, error) {
	if pc.Spec.Credentials.AWS == nil || pc.Spec.Credentials.AWS.SecretsManager == nil {
		return nil, errors.New(errInvalidCredentialsSource)
	}

	awsConfig := pc.Spec.Credentials.AWS.SecretsManager

	// Create AWS client
	awsClient, err := awsclient.NewClient(ctx, awsConfig.Region)
	if err != nil {
		return nil, errors.Wrap(err, errCreateAWSClient)
	}

	// Determine secret key to extract
	secretKey := "credentials" // default
	if awsConfig.SecretKey != nil {
		secretKey = *awsConfig.SecretKey
	}

	// Extract credentials from AWS Secrets Manager
	data, err := awsClient.ExtractCredentialFromSecret(ctx, awsConfig.SecretName, secretKey)
	if err != nil {
		return nil, errors.Wrap(err, errGetAWSCredentials)
	}

	return data, nil
}
