package storage

import (
	"context"
	"net/url"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/testcontainers/testcontainers-go/modules/minio"
)

// TestS3ConformanceMinIO runs the full Storage contract suite against the S3
// backend on a disposable MinIO container (live S3 not required for CI; skips
// with a clear note when docker is unusable).
func TestS3ConformanceMinIO(t *testing.T) {
	ctx := context.Background()
	mc, err := minio.Run(ctx, "minio/minio:latest",
		minio.WithUsername("minioadmin"), minio.WithPassword("minioadmin"),
	)
	if err != nil {
		t.Skipf("docker/MinIO unavailable — S3 conformance skipped (interface conformance test covers the backend): %v", err)
	}
	t.Cleanup(func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = mc.Terminate(shutdownCtx)
	})
	endpoint, err := mc.ConnectionString(ctx)
	if err != nil {
		t.Fatalf("minio connection string: %v", err)
	}

	// The backend opens through the DEFAULT lane (env-key credentials —
	// openspec reduce-srv-binary): the conformance suite exercises the
	// exact construction production uses.
	t.Setenv("AWS_ACCESS_KEY_ID", "minioadmin")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "minioadmin")

	// Create the bucket with a path-style client, then exercise OUR backend.
	cfg := aws.Config{
		Region:      "us-east-1",
		Credentials: aws.NewCredentialsCache(credentials.NewStaticCredentialsProvider("minioadmin", "minioadmin", "")),
	}
	admin := s3.NewFromConfig(cfg, func(o *s3.Options) {
		o.BaseEndpoint = aws.String(endpoint)
		o.UsePathStyle = true
	})
	if _, err := admin.CreateBucket(ctx, &s3.CreateBucketInput{
		Bucket: aws.String("testorama"),
	}); err != nil {
		t.Fatalf("create bucket: %v", err)
	}

	st, err := openS3("testorama?endpoint=" + url.QueryEscape(endpoint) + "&region=us-east-1&pathstyle=1")
	if err != nil {
		t.Fatalf("open s3 backend: %v", err)
	}
	runConformance(t, st)

	// Prefix scoping: keys land under the bucket only, List("") sees them.
	objs, err := st.List(ctx, "")
	if err != nil {
		t.Fatalf("list all: %v", err)
	}
	for _, o := range objs {
		if o.Key == "" {
			t.Errorf("empty key in listing")
		}
	}
}

// Compile-time interface conformance for both backends (spec: same interface).
var (
	_ Storage = (*FS)(nil)
	_ Storage = (*S3)(nil)
)
