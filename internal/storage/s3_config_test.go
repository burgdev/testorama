package storage

// s3_config_test.go — the credential lanes of openS3 (openspec
// reduce-srv-binary): the default env-key construction (fail-closed,
// region fallback order) and the ?ambient=1 opt-in (loader injected,
// absent loader names the flavor difference). No network: these cover
// construction only; the wire contract runs on Garage (s3_garage_test.go).

import (
	"context"
	"net/url"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
)

func TestS3ConfigDefaultLaneEnvKeys(t *testing.T) {
	t.Setenv("AWS_ACCESS_KEY_ID", "AKIAEXAMPLE")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "secret")
	t.Setenv("AWS_SESSION_TOKEN", "tok")

	cfg, err := s3Config(parseQuery(t, "region=eu-west-1"))
	if err != nil {
		t.Fatalf("env-key lane: %v", err)
	}
	if cfg.Region != "eu-west-1" {
		t.Errorf("region = %q, want query override", cfg.Region)
	}
	if cfg.Credentials == nil {
		t.Fatal("credentials must be set (static env provider)")
	}
}

func TestS3ConfigRegionFallbackOrder(t *testing.T) {
	t.Setenv("AWS_ACCESS_KEY_ID", "AKIAEXAMPLE")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "secret")
	t.Setenv("AWS_REGION", "eu-central-1")
	t.Setenv("AWS_DEFAULT_REGION", "us-west-2")

	cfg, err := s3Config(parseQuery(t, ""))
	if err != nil || cfg.Region != "eu-central-1" {
		t.Fatalf("AWS_REGION must win over AWS_DEFAULT_REGION: %q %v", cfg.Region, err)
	}
	cfg, err = s3Config(parseQuery(t, "region=us-east-1"))
	if err != nil || cfg.Region != "us-east-1" {
		t.Fatalf("query region must win: %q %v", cfg.Region, err)
	}
	t.Setenv("AWS_REGION", "")
	cfg, err = s3Config(parseQuery(t, ""))
	if err != nil || cfg.Region != "us-west-2" {
		t.Fatalf("AWS_DEFAULT_REGION fallback: %q %v", cfg.Region, err)
	}
}

func TestS3ConfigMissingKeysFailsClosedNamingBothFixes(t *testing.T) {
	t.Setenv("AWS_ACCESS_KEY_ID", "")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "")

	_, err := s3Config(parseQuery(t, "region=us-east-1"))
	if err == nil {
		t.Fatal("missing env keys must fail closed (the server WRITES — anonymous S3 was never a real deployment)")
	}
	for _, want := range []string{"AWS_ACCESS_KEY_ID", "ambient=1"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error must name %q:\n%s", want, err)
		}
	}
}

func TestS3ConfigMissingRegionFailsClosed(t *testing.T) {
	t.Setenv("AWS_ACCESS_KEY_ID", "AKIAEXAMPLE")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "secret")
	t.Setenv("AWS_REGION", "")
	t.Setenv("AWS_DEFAULT_REGION", "")

	_, err := s3Config(parseQuery(t, ""))
	if err == nil || !strings.Contains(err.Error(), "region") {
		t.Fatalf("missing region must fail closed naming the knobs: %v", err)
	}
}

func TestS3ConfigAmbientOptIn(t *testing.T) {
	// No env keys: the ambient lane must not need them (the SDK chain
	// resolves shared files / IMDS in real deployments).
	t.Setenv("AWS_ACCESS_KEY_ID", "")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "")

	var gotRegion string
	SetAmbientConfigLoader(func(ctx context.Context, region string) (aws.Config, error) {
		gotRegion = region
		return aws.Config{Region: "from-loader"}, nil
	})
	t.Cleanup(func() { SetAmbientConfigLoader(nil) })

	cfg, err := s3Config(parseQuery(t, "region=eu-north-1&ambient=1"))
	if err != nil {
		t.Fatalf("ambient lane: %v", err)
	}
	if cfg.Region != "from-loader" || gotRegion != "eu-north-1" {
		t.Errorf("ambient loader not honored: region=%q passed=%q", cfg.Region, gotRegion)
	}

	// openS3 end-to-end with the ambient knob.
	s, err := openS3("testorama?region=eu-north-1&ambient=1")
	if err != nil {
		t.Fatalf("openS3 ambient: %v", err)
	}
	if s.bucket != "testorama" {
		t.Errorf("bucket = %q", s.bucket)
	}
}

func TestS3ConfigAmbientWithoutLoaderNamesTheFlavor(t *testing.T) {
	SetAmbientConfigLoader(nil)
	_, err := s3Config(parseQuery(t, "ambient=1"))
	if err == nil || !strings.Contains(err.Error(), "AWS_ACCESS_KEY_ID") {
		t.Fatalf("ambient=1 without the chain installed must point at env keys: %v", err)
	}
}

func parseQuery(t *testing.T, q string) url.Values {
	t.Helper()
	v, err := url.ParseQuery(q)
	if err != nil {
		t.Fatalf("parse query %q: %v", q, err)
	}
	return v
}
