package storage

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"sort"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/feature/s3/transfermanager"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	s3types "github.com/aws/aws-sdk-go-v2/service/s3/types"
)

// S3 is the S3-compatible backend (AWS, R2, MinIO, B2, …): multipart
// upload for large objects (transfermanager defaults), sha256 computed
// client-side (ETag ≠ hash), List used only by rebuild/GC scans (spec 03).
type S3 struct {
	client   *s3.Client
	uploader *transfermanager.Client
	bucket   string
	// prefix is prepended to every key ("testorama" in s3://bucket/testorama).
	prefix string
}

// ambientConfigLoader, when installed, resolves an aws.Config through
// the SDK's full ambient chain (config.LoadDefaultConfig: env, shared
// config/credentials files, IMDS instance profiles, web identity, ECS
// container credentials). It is registered by the fat binary's command
// package (internal/commands/full) — NOT by the serverless flavor, whose
// closure must stay free of the config/imds/sts/sso module family
// (openspec reduce-srv-binary). storage itself never imports the chain.
var ambientConfigLoader func(ctx context.Context, region string) (aws.Config, error)

// SetAmbientConfigLoader installs the ?ambient=1 credential resolver.
// Call once from package init; nil uninstalls (tests).
func SetAmbientConfigLoader(f func(ctx context.Context, region string) (aws.Config, error)) {
	ambientConfigLoader = f
}

// openS3 parses "bucket/prefix?region=…&endpoint=…&pathstyle=1[&ambient=1]"
// and builds the client DIRECTLY: static credentials from
// AWS_ACCESS_KEY_ID/AWS_SECRET_ACCESS_KEY(/AWS_SESSION_TOKEN) — the
// product's "secrets stay in env" law — with the region resolved from
// ?region= → AWS_REGION → AWS_DEFAULT_REGION. The SDK's ambient
// discovery chain (shared files, IMDS, web identity, container creds) is
// opt-in via ?ambient=1: it moves ~3MB of linked credential machinery
// out of the serverless flavor while keeping every documented source
// reachable through one knob (openspec reduce-srv-binary).
func openS3(rest string) (*S3, error) {
	raw := rest
	if i := strings.IndexByte(rest, '?'); i >= 0 {
		raw = rest[:i]
	}
	raw = strings.TrimSuffix(raw, "/")
	if raw == "" {
		return nil, fmt.Errorf("storage: s3 URL needs bucket[/prefix]")
	}
	bucket, prefix, _ := strings.Cut(raw, "/")

	var q url.Values
	if i := strings.IndexByte(rest, '?'); i >= 0 {
		var err error
		q, err = url.ParseQuery(rest[i+1:])
		if err != nil {
			return nil, fmt.Errorf("storage: parse s3 query: %w", err)
		}
	}
	cfg, err := s3Config(q)
	if err != nil {
		return nil, err
	}
	client := s3.NewFromConfig(cfg, func(o *s3.Options) {
		if ep := q.Get("endpoint"); ep != "" {
			o.BaseEndpoint = aws.String(ep)
		}
		if q.Get("pathstyle") == "1" {
			o.UsePathStyle = true
		}
	})
	return &S3{
		client:   client,
		uploader: transfermanager.New(client),
		bucket:   bucket,
		prefix:   prefix,
	}, nil
}

// s3Config resolves the client configuration for the default (env-key)
// lane or the opt-in ambient lane.
func s3Config(q url.Values) (aws.Config, error) {
	if q.Get("ambient") == "1" {
		if ambientConfigLoader == nil {
			return aws.Config{}, fmt.Errorf("storage: s3 ambient=1 needs the full credential chain, which this build does not carry — set AWS_ACCESS_KEY_ID/AWS_SECRET_ACCESS_KEY instead (the serverless flavor ships env-key credentials only; the full testorama binary supports the ambient chain)")
		}
		cfg, err := ambientConfigLoader(context.Background(), q.Get("region"))
		if err != nil {
			return aws.Config{}, fmt.Errorf("storage: aws config: %w", err)
		}
		return cfg, nil
	}

	id, secret := os.Getenv("AWS_ACCESS_KEY_ID"), os.Getenv("AWS_SECRET_ACCESS_KEY")
	if id == "" || secret == "" {
		return aws.Config{}, fmt.Errorf("storage: s3 needs credentials — set AWS_ACCESS_KEY_ID and AWS_SECRET_ACCESS_KEY (env keys, the default), or add ?ambient=1 to use the SDK's full chain (shared files, IMDS, container creds; full binary only)")
	}
	region := q.Get("region")
	if region == "" {
		region = os.Getenv("AWS_REGION")
	}
	if region == "" {
		region = os.Getenv("AWS_DEFAULT_REGION")
	}
	if region == "" {
		return aws.Config{}, fmt.Errorf("storage: s3 needs a region — add ?region=us-east-1 to the storage URL or set AWS_REGION")
	}
	return aws.Config{
		Region:      region,
		Credentials: aws.NewCredentialsCache(credentials.NewStaticCredentialsProvider(id, secret, os.Getenv("AWS_SESSION_TOKEN"))),
	}, nil
}

// key maps a layout key to the object key in the bucket.
func (s *S3) key(key string) (string, error) {
	if err := ValidateKey(key); err != nil {
		return "", err
	}
	if s.prefix == "" {
		return key, nil
	}
	return s.prefix + "/" + key, nil
}

// upload streams the spooled file into the bucket.
func (s *S3) upload(ctx context.Context, key string, f *os.File) error {
	objKey, err := s.key(key)
	if err != nil {
		return err
	}
	if _, err := s.uploader.UploadObject(ctx, &transfermanager.UploadObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(objKey),
		Body:   f,
	}); err != nil {
		return fmt.Errorf("storage: s3 put %q: %w", key, err)
	}
	return nil
}

// Put uploads content, hashing client-side via a spooled temp file.
func (s *S3) Put(ctx context.Context, key string, r io.Reader) (Object, error) {
	f, hash, size, err := spoolHash(r)
	if err != nil {
		return Object{}, err
	}
	defer os.Remove(f.Name())
	defer f.Close()
	if err := s.upload(ctx, key, f); err != nil {
		return Object{}, err
	}
	return Object{Key: key, Size: size, Hash: hash}, nil
}

// PutIfAbsent uploads the content unconditionally and reports whether an
// object was already present. Presence is never trusted to skip the upload:
// a corrupt or truncated object under a content-addressed key is repaired
// by the unconditional Put (spec 03 — sweep race closed by construction).
func (s *S3) PutIfAbsent(ctx context.Context, key string, r io.Reader) (Object, bool, error) {
	existed, err := s.Exists(ctx, key)
	if err != nil {
		return Object{}, false, err
	}
	obj, err := s.Put(ctx, key, r)
	if err != nil {
		return Object{}, false, err
	}
	return obj, existed, nil
}

// Get downloads the object.
func (s *S3) Get(ctx context.Context, key string) (io.ReadCloser, error) {
	objKey, err := s.key(key)
	if err != nil {
		return nil, err
	}
	out, err := s.client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(objKey),
	})
	var noKey *s3types.NoSuchKey
	if errors.As(err, &noKey) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("storage: s3 get %q: %w", key, err)
	}
	return out.Body, nil
}

// Exists checks presence via HeadObject.
func (s *S3) Exists(ctx context.Context, key string) (bool, error) {
	objKey, err := s.key(key)
	if err != nil {
		return false, err
	}
	_, err = s.client.HeadObject(ctx, &s3.HeadObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(objKey),
	})
	var notFound *s3types.NotFound
	if errors.As(err, &notFound) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("storage: s3 head %q: %w", key, err)
	}
	return true, nil
}

// Delete removes the object; missing keys are not an error.
func (s *S3) Delete(ctx context.Context, key string) error {
	objKey, err := s.key(key)
	if err != nil {
		return err
	}
	_, err = s.client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(objKey),
	})
	var noKey *s3types.NoSuchKey
	if errors.As(err, &noKey) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("storage: s3 delete %q: %w", key, err)
	}
	return nil
}

// List returns object keys under prefix in lexical order.
func (s *S3) List(ctx context.Context, prefix string) ([]Object, error) {
	prefix = strings.TrimSuffix(prefix, "/")
	if prefix != "" {
		if err := ValidateKey(prefix); err != nil {
			return nil, err
		}
	}
	fullPrefix := prefix
	if s.prefix != "" {
		fullPrefix = s.prefix + "/" + prefix
	}
	p := s3.NewListObjectsV2Paginator(s.client, &s3.ListObjectsV2Input{
		Bucket: aws.String(s.bucket),
		Prefix: aws.String(fullPrefix),
	})
	var objs []Object
	for p.HasMorePages() {
		page, err := p.NextPage(ctx)
		if err != nil {
			return nil, fmt.Errorf("storage: s3 list %q: %w", prefix, err)
		}
		for _, o := range page.Contents {
			key := aws.ToString(o.Key)
			if s.prefix != "" {
				key = strings.TrimPrefix(key, s.prefix+"/")
			}
			obj := Object{Key: key, Size: aws.ToInt64(o.Size)}
			if o.LastModified != nil {
				obj.ModTime = *o.LastModified
			}
			objs = append(objs, obj)
		}
	}
	sort.Slice(objs, func(i, j int) bool { return objs[i].Key < objs[j].Key })
	return objs, nil
}

// spoolHash streams r into a synced temp file, hashing as it goes, and
// returns the file rewound to its start.
func spoolHash(r io.Reader) (f *os.File, hash string, size int64, err error) {
	tmp, err := os.CreateTemp("", "testorama-s3-spool-*")
	if err != nil {
		return nil, "", 0, fmt.Errorf("storage: spool: %w", err)
	}
	defer func() {
		if err != nil {
			_ = tmp.Close()           // an abort path: the copy's, sync's or seek's own error is returned; the close only releases the descriptor (fix-lint-gosec, R-LG-2)
			_ = os.Remove(tmp.Name()) // an abort path: the same error is returned; the removal only reclaims the spool (fix-lint-gosec, R-LG-2)
		}
	}()
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(tmp, h), r)
	if err != nil {
		return nil, "", 0, fmt.Errorf("storage: spool copy: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		return nil, "", 0, fmt.Errorf("storage: spool sync: %w", err)
	}
	if _, err := tmp.Seek(0, io.SeekStart); err != nil {
		return nil, "", 0, fmt.Errorf("storage: spool seek: %w", err)
	}
	return tmp, hex.EncodeToString(h.Sum(nil)), n, nil
}
