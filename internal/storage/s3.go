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
// The write path is Put alone — one PutObject below the multipart
// threshold, never a HeadObject: the blobs ledger decides a
// content-addressed write (openspec fix-storage-trust-registered-blobs).
// Every request runs through the wire plane (s3_wire.go): the write gate
// (s3_gate.go), the per-attempt budgets and the configured retryer
// (openspec add-storage-backpressure).
type S3 struct {
	client   *s3.Client
	uploader *transfermanager.Client
	bucket   string
	// prefix is prepended to every key ("testorama" in s3://bucket/testorama).
	prefix string
	// gate bounds the writes in flight; nil when the bound is off.
	gate *Gate
	// wire is the transport under the client (the reporter's seam).
	wire *gatedClient
	// width is the uploader's part concurrency: the most of ONE object's
	// writes in flight at once, and k of a batch's admission reservation.
	width int
	// opts is what the backend was opened with.
	opts OpenOptions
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

// openS3 is openS3With with the ambient storage settings.
func openS3(rest string) (*S3, error) {
	return openS3With(rest, OpenOptions{})
}

// uploaderConcurrency is the transfer manager's part concurrency with the
// bound off.
const uploaderConcurrency = 5

// openS3With parses "bucket/prefix?region=…&endpoint=…&pathstyle=1[&ambient=1]"
// and builds the client DIRECTLY: static credentials from
// AWS_ACCESS_KEY_ID/AWS_SECRET_ACCESS_KEY(/AWS_SESSION_TOKEN) — the
// product's "secrets stay in env" law — with the region resolved from
// ?region= → AWS_REGION → AWS_DEFAULT_REGION. The SDK's ambient
// discovery chain (shared files, IMDS, web identity, container creds) is
// opt-in via ?ambient=1: it moves ~3MB of linked credential machinery
// out of the serverless flavor while keeping every documented source
// reachable through one knob (openspec reduce-srv-binary). The wire plane
// rides the client: the gate (nil when max_inflight is 0), the budgets and
// the configured retryer; the uploader's part concurrency is
// min(uploaderConcurrency, max_inflight) under the gate, so the parts of
// ONE object never queue on each other at the gate.
func openS3With(rest string, opts OpenOptions) (*S3, error) {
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
	var gate *Gate
	report := &reporterSlot{}
	if opts.MaxInflight > 0 {
		gate = newGate(opts.MaxInflight, opts.InflightWait)
		gate.observed(report) // the gauge follows the reservation's take and release too
	}
	wire := newGatedClient(gate, report)
	client := s3.NewFromConfig(cfg, func(o *s3.Options) {
		if ep := q.Get("endpoint"); ep != "" {
			o.BaseEndpoint = aws.String(ep)
		}
		if q.Get("pathstyle") == "1" {
			o.UsePathStyle = true
		}
		o.HTTPClient = wire
		o.Retryer = newRetryer(retryerTune...)
		o.APIOptions = append(o.APIOptions, wire.attemptMiddleware)
	})
	concurrency := uploaderConcurrency
	if gate != nil && gate.limit < concurrency {
		concurrency = gate.limit
	}
	return &S3{
		client:   client,
		uploader: transfermanager.New(client, func(to *transfermanager.Options) { to.Concurrency = concurrency }),
		bucket:   bucket,
		prefix:   prefix,
		gate:     gate,
		wire:     wire,
		width:    concurrency,
		opts:     opts,
	}, nil
}

// BatchWidth is the uploader's part concurrency: the most of one object's
// writes in flight at once (min(uploaderConcurrency, max_inflight) under
// the gate), the k a batch's admission reserves (add-storage-backpressure,
// design section 1).
func (s *S3) BatchWidth() int { return s.width }

// Options is what the backend was opened with.
func (s *S3) Options() OpenOptions { return s.opts }

// Gate is the backend's write gate; nil when the bound is off.
func (s *S3) Gate() *Gate { return s.gate }

// verdict maps an operation's error for the caller (design section 2's
// NEVER RETRIED rule): a cancelled or expired caller context gets its own
// context error, unwrapped of every storage verdict; the gate's refusal
// is ErrBusy; the last attempt's failure after the retries is ErrSlow with
// its class; everything else keeps its operation context.
func (s *S3) verdict(ctx context.Context, op, key string, err error) error {
	if err == nil {
		return nil
	}
	if cerr := ctx.Err(); cerr != nil {
		return cerr
	}
	var busy *BusyError
	if errors.As(err, &busy) {
		return fmt.Errorf("storage: s3 %s %q: %w", op, key, busy)
	}
	if slowAfterRetries(err) {
		return fmt.Errorf("storage: s3 %s %q: %w", op, key, &SlowError{Op: op, Class: Classify(err), Err: err})
	}
	return fmt.Errorf("storage: s3 %s %q: %w", op, key, err)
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
	_, err = s.uploader.UploadObject(ctx, &transfermanager.UploadObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(objKey),
		Body:   f,
	})
	return s.verdict(ctx, "put", key, err)
}

// Put uploads content, hashing client-side via a spooled temp file. One
// PutObject below the transfer manager's multipart threshold; no presence
// probe before it.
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
		return nil, s.verdict(ctx, "get", key, err)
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
		return false, s.verdict(ctx, "head", key, err)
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
	return s.verdict(ctx, "delete", key, err)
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
			return nil, s.verdict(ctx, "list", prefix, err)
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
