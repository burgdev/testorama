package full

// storage_ambient.go — registers the AWS SDK's ambient credential chain
// for `?ambient=1` storage URLs (openspec reduce-srv-binary): the full
// LoadDefaultConfig resolution (env, shared config/credentials files,
// IMDS instance profiles, web identity, ECS container credentials).
// Registered HERE — the fat binary's command package, linked by every
// subcommand — so the serverless flavor (cmd/testorama-srv, whose
// closure bans internal/commands/full) carries none of the
// config/imds/sts/sso module family.

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/burgdev/testorama/internal/storage"
)

func init() {
	storage.SetAmbientConfigLoader(func(ctx context.Context, region string) (aws.Config, error) {
		return awsconfig.LoadDefaultConfig(ctx, awsconfig.WithRegion(region))
	})
}
