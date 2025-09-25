package clients

import (
    "context"
    "encoding/json"
    "log"

    "github.com/crossplane-contrib/provider-mongodbatlas/apis/v1alpha1"
    awsclient "github.com/crossplane-contrib/provider-mongodbatlas/internal/clients/aws"
    "github.com/crossplane/crossplane-runtime/pkg/resource"
    "github.com/pkg/errors"
    "github.com/upbound/upjet/pkg/terraform"
    "k8s.io/apimachinery/pkg/types"
    "sigs.k8s.io/controller-runtime/pkg/client"
)

// ----------------------
// Constants / Types
// ----------------------

const (
    keyPublicKey  = "public_key"
    keyPrivateKey = "private_key"
    keyOrgID      = "org_id"
    keyRoles      = "roles"
)

var (
    errNoProviderConfig     = "no providerConfigRef provided"
    errGetProviderConfig    = "cannot get ProviderConfig"
    errTrackUsage           = "cannot track ProviderConfig usage"
    errExtractCredentials   = "cannot extract credentials"
    errUnmarshalCredentials = "cannot unmarshal credentials"
)

type AtlasCredentials struct {
    PublicKey  string   `json:"publicKey"`
    PrivateKey string   `json:"privateKey"`
    OrgID      string   `json:"orgId"`
    Roles      []string `json:"roles"`
}

const CredentialsSourceAWS = "AWS"


// ----------------------
// Terraform Setup Builder
// ----------------------

func TerraformSetupBuilder(version, providerSource, providerVersion string) terraform.SetupFn {
    return func(ctx context.Context, kube client.Client, mg resource.Managed) (terraform.Setup, error) {
        log.Printf("DEBUG: Starting TerraformSetupBuilder, version=%s, providerSource=%s, providerVersion=%s",
            version, providerSource, providerVersion)

        ps := terraform.Setup{
            Version: version,
            Requirement: terraform.ProviderRequirement{
                Source:  providerSource,
                Version: providerVersion,
            },
        }

        configRef := mg.GetProviderConfigReference()
        log.Printf("DEBUG: ProviderConfigReference = %+v", configRef)
        if configRef == nil {
            return ps, errors.New(errNoProviderConfig)
        }

        pc := &v1alpha1.ProviderConfig{}
        if err := kube.Get(ctx, types.NamespacedName{Name: configRef.Name}, pc); err != nil {
            log.Printf("ERROR: cannot get ProviderConfig: %v", err)
            return ps, errors.Wrap(err, errGetProviderConfig)
        }
        log.Printf("DEBUG: Fetched ProviderConfig: %+v", pc.Spec)

        t := resource.NewProviderConfigUsageTracker(kube, &v1alpha1.ProviderConfigUsage{})
        if err := t.Track(ctx, mg); err != nil {
            log.Printf("ERROR: cannot track ProviderConfig usage: %v", err)
            return ps, errors.Wrap(err, errTrackUsage)
        }

        log.Printf("DEBUG: Credentials.Source = %s", pc.Spec.Credentials.Source)
        if pc.Spec.Credentials.Source != CredentialsSourceAWS {
            return ps, errors.New("unsupported credentials source, only AWS is supported")
        }

        data, err := extractAWSCredentials(ctx, pc)
        if err != nil {
            log.Printf("ERROR: extractAWSCredentials failed: %v", err)
            return ps, errors.Wrap(err, errExtractCredentials)
        }
        log.Printf("DEBUG: Raw credential data = %s", string(data))

        var creds AtlasCredentials
        if err := json.Unmarshal(data, &creds); err != nil {
            log.Printf("ERROR: unmarshal credentials failed: %v", err)
            return ps, errors.Wrap(err, errUnmarshalCredentials)
        }
        log.Printf("DEBUG: Parsed AtlasCredentials = %+v", creds)

        ps.Configuration = map[string]any{
            keyPublicKey:  creds.PublicKey,
            keyPrivateKey: creds.PrivateKey,
        }
        if creds.OrgID != "" {
            ps.Configuration[keyOrgID] = creds.OrgID
        }
        if len(creds.Roles) > 0 {
            ps.Configuration[keyRoles] = creds.Roles
        }

        log.Printf("DEBUG: Final Terraform configuration = %+v", ps.Configuration)
        return ps, nil
    }
}

// ----------------------
// Extract AWS Credentials
// ----------------------

func extractAWSCredentials(ctx context.Context, pc *v1alpha1.ProviderConfig) ([]byte, error) {
    log.Printf("DEBUG: Enter extractAWSCredentials, ProviderConfig.Spec: %+v", pc.Spec)

    awsConfig := pc.Spec.Credentials.AWS
    log.Printf("DEBUG: AWS config pointer = %v", awsConfig)
    if awsConfig == nil {
        return nil, errors.New("AWS SecretsManager configuration is missing (awsConfig is nil)")
    }
    sm := awsConfig.SecretsManager
    log.Printf("DEBUG: SecretsManager config = %+v", sm)
    if sm == nil || sm.SecretName == nil {
        return nil, errors.New("AWS SecretsManager configuration is missing (secretsManager or secretName is nil)")
    }

    secretKey := ""
    if sm.SecretKey != nil {
        secretKey = *sm.SecretKey
    }
    log.Printf("DEBUG: Using secretKey = %q", secretKey)

    log.Printf("DEBUG: Creating AWS client for region = %s", sm.Region)
    awsClient, err := awsclient.NewClient(ctx, sm.Region)
    if err != nil {
        log.Printf("ERROR: cannot create AWS client: %v", err)
        return nil, errors.Wrap(err, "cannot create AWS client")
    }

    log.Printf("DEBUG: Fetching secret %s from region %s", *sm.SecretName, sm.Region)
    data, err := awsClient.ExtractCredentialFromSecret(ctx, *sm.SecretName, secretKey)
    if err != nil {
        log.Printf("ERROR: ExtractCredentialFromSecret failed: %v", err)
        return nil, errors.Wrap(err, "cannot get AWS credentials from SecretsManager")
    }

    log.Printf("DEBUG: Extracted credential data = %s", string(data))
    return data, nil
}
