// Command upload is the batch lane: zip a results directory, POST it once
// (auto-resolve by X-Testrun-Ref, auto-finish server-side — spec 02), print
// the counters, exit. Exit codes for CI: 0 ok, 1 upload/finish failure
// after retries, 2 usage/server-unreachable.
//
// The zip streams (io.Pipe → chunked body): a large results tree never
// buffers whole in memory. --report-url rides as executor context: it is
// merged into the batch's executor.json (or one is synthesized), which the
// server stores as the testrun's report.url property (link mode — Testorama
// never generates reports itself, spec 06).
package commands

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/spf13/pflag"

	"github.com/burgdev/testorama/internal/apiclient"
	"github.com/burgdev/testorama/internal/cli"
	"github.com/burgdev/testorama/internal/config/cfgfile"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/units"
	"github.com/burgdev/testorama/internal/vcs"
)

func Upload(args []string) error {
	fs := pflag.NewFlagSet("upload", pflag.ContinueOnError)
	apiURL := fs.StringP("api-url", "a", os.Getenv("TESTORAMA_API_URL"), "server base URL (env TESTORAMA_API_URL, [cli] api_url)")
	project := fs.StringP("project", "p", os.Getenv("TESTORAMA_PROJECT"),
		"project id (env TESTORAMA_PROJECT, [cli] project) — required: upload refuses the git/cwd name guess")
	projectDash := fs.Bool("project-", false,
		"opt into project autodiscovery's git-repo/cwd name fallback (upload refuses the guess by default — an accidental project id is worse than a required flag)")
	testRunRef := fs.StringP("testrun-ref", "R", os.Getenv("TESTORAMA_TESTRUN_REF"),
		"test run external ref, e.g. ci-tests#42 (env TESTORAMA_TESTRUN_REF; {KEY} refs expand from [cli] env_file). Optional for URL sources — omitted, the server derives it from the report's executor or assigns UP-<8hex> from the URL and prints it back; required for --results-dir")
	resultsDir := fs.StringP("results-dir", "d", "allure-results", "directory with result files")
	title := fs.StringP("title", "t", "", "test run title (default: the ref; {KEY} refs expand from [cli] env_file)")
	reportURL := fs.String("report-url", "", "external report URL (link mode; stored as report.url)")
	apiKey := fs.StringP("api-key", "k", os.Getenv("TESTORAMA_API_KEY"),
		"API key (env TESTORAMA_API_KEY); unset for auth mode none")
	format := fs.String("format", "text", "output: text | json")
	retries := fs.Int("retries", 4, "upload attempts (exponential backoff, 30s cap); on URL sources also bounds per-fetch retries for transient origin failures (connection refused/reset, EOF, 429/502/503/504 — Retry-After honored)")
	timeout := fs.Duration("timeout", 5*time.Minute, "per-attempt HTTP timeout")
	tusThreshold := fs.String("tus-threshold", FirstNonEmpty(os.Getenv("TESTORAMA_TUS_THRESHOLD"), tusDefaultThreshold),
		"files above this size upload via resumable tus instead of the batch POST (e.g. 10MB; 0 = never, env TESTORAMA_TUS_THRESHOLD)")
	globalStdout := fs.String("global-stdout", "",
		"upload FILE as the run's global stdout capture (run-level artifact, read as a capped tail — the CI crash-capture lane)")
	globalStderr := fs.String("global-stderr", "",
		"upload FILE as the run's global stderr capture (run-level artifact, read as a capped tail)")
	globalError := fs.StringArray("global-error", nil,
		"register a global error message on the run (repeatable; run-level artifact — allure3 globals parity)")
	// Global verbosity grammar (add-cli-verbosity): -q/-v[vv]/--log-level.
	RegisterVerbosityFlags(fs)
	// URL-source flags (add-remote-import): the positional URL form.
	// NOTE --format is already the OUTPUT format, so the import format is
	// --import-format (spec naming kept distinct on purpose).
	importFormat := fs.String("import-format", os.Getenv("TESTORAMA_IMPORT_FORMAT"),
		"with a URL source: force the import format (allure-results | junit | allure2-report | allure3-report), bypassing sniffing (env TESTORAMA_IMPORT_FORMAT)")
	maxAttachment := fs.String("max-attachment", os.Getenv("TESTORAMA_IMPORT_MAX_ATTACHMENT"),
		"with a URL source: attachment size cap in human units (b/kb/mb/gb; a bare number = MB). Oversized attachments skip + record, never fatal (env TESTORAMA_IMPORT_MAX_ATTACHMENT)")
	maxFiles := fs.Int("max-files", 0,
		"with a URL source: cap on emitted files (0 = the lane's default — 200000 client-side with --testrun-ref, "+
			"the server's [imports] max_files on the ref-less server lane; a non-zero value overrides either, "+
			"the ref-less lane's override bounded by the server's hard ceiling)")
	maxTotal := fs.String("max-total", "",
		"with a URL source: total-byte cap in human units (b/kb/mb/gb; a bare number = MB; 0 = default 8GiB). SOFT for attachments: once the remaining budget cannot fit an attachment it and later attachments skip and are recorded (never fatal); result bytes over the cap still refuse")
	headers := fs.StringArray("header", nil,
		"with a URL source: request header `NAME: VALUE` (repeatable; env TESTORAMA_IMPORT_HEADER_<NAME> adds more)")
	includeReport := fs.Bool("include-report", false,
		"with a URL source: also snapshot the fetched location as the testRun's report artifact")
	// Private-destination opt-in for the CLIENT fetch lane only: the
	// machine running testo fetches, so a per-invocation flag is the
	// human's explicit say-so (safer than the server's config-file opt-in,
	// which every server job inherits). It can NEVER lift the server's
	// SSRF guard — the ref-less lane (the SERVER fetches) refuses it.
	allowPrivateHosts := fs.Bool("allow-private-hosts", false,
		"with a URL source and --testrun-ref: the local fetch may reach private destinations (LAN/intranet artifact servers) — the per-invocation equivalent of the server's [imports] allow_private_hosts, applied where testo runs; refused without --testrun-ref (the ref-less lane has the server fetch, and a CLI flag cannot lift its guard)")
	// Streaming-batch knobs (add-streaming-import): the URL lane uploads
	// bounded batches instead of one whole-archive POST (the >100 MB
	// single-request 413 class). Defaults mirror the engine's
	// importfmt.DefaultStreamBatchFiles/Bytes (the shared package keeps
	// plain copies — it must not link the importfmt registry).
	batchFilesFlag := fs.Int("batch-files", 256,
		"with a URL source: files per streaming batch (keep --batch-bytes under the server's max_body_mb, default 100MB)")
	batchBytesFlag := fs.String("batch-bytes", "64mb",
		"with a URL source: bytes per streaming batch in human units (b/kb/mb/gb; bare number = MB)")
	resumeFlag := fs.Bool("resume", true,
		"with a URL source: keep the per-source resume journal in the spool dir (default true; --resume=false re-imports everything — server idempotency makes re-uploads harmless)")
	// --no-git-props (add-analytics-foundations task 3.2): opt out of
	// the automatic git context capture (CI env vars + direct .git
	// reads — never the git binary).
	noGitProps := fs.Bool("no-git-props", false,
		"skip the automatic git context capture (git.branch/git.tag/git.commit from CI environment variables or direct .git file reads — no git binary needed)")
	// --milestone / --version (add-analytics-foundations task 3.3, the
	// CLI side): stamp the run's milestone/version as PROPERTIES riding
	// the upload — environment.properties milestone=/version=, the SAME
	// carrier the [cli] env-file entries use (the server's milestone
	// source rules consume the 'milestone' property key; the ingest side
	// owns the property source stamp). No server calls: the properties
	// ride the normal upload lanes.
	milestone := fs.String("milestone", os.Getenv("TESTORAMA_MILESTONE"),
		"stamp property milestone=VALUE on the run (env TESTORAMA_MILESTONE; {KEY} refs expand from [cli] env_file; wins over an env-file entry with the same key)")
	version := fs.String("version", os.Getenv("TESTORAMA_VERSION"),
		"stamp property version=VALUE on the run, e.g. a semver (env TESTORAMA_VERSION; {KEY} refs expand from [cli] env_file; wins over an env-file entry with the same key)")
	// --space (openspec add-push-space-default): the explicit space a
	// first-sight project mint lands in — slug, id, or the reserved
	// "general" for ungrouped. Rides every push carrier (the create
	// handshake, the batch header, the remote-import body); existing
	// projects are never moved.
	space := fs.String("space", os.Getenv("TESTORAMA_SPACE"),
		"space (slug, id, or \"general\") a NEW project mints into on first push (env TESTORAMA_SPACE; existing projects keep their space)")
	// Chunked uploads (add-chunked-uploads, Block 5 B5-01a): the
	// --results-dir lane splits large sets into bounded batches against
	// the SAME testrun — each chunk its own batch+commit (no single write
	// tx holds the server's writer for minutes), the finish riding the
	// final chunk, and a re-run resuming through the landed-hash probe.
	// Defaults sit 4x under the server's default batch cap (20k files).
	chunkFilesFlag := fs.Int("chunk-files", envIntOr(os.Getenv("TESTORAMA_CHUNK_FILES"), defaultChunkFiles),
		"files per upload chunk on the --results-dir lane (0 = the classic single batch; env TESTORAMA_CHUNK_FILES). Default 2000 — bounded writer holds per batch; the server's cap refusal re-plans under it automatically")
	chunkBytesFlag := fs.String("chunk-bytes", FirstNonEmpty(os.Getenv("TESTORAMA_CHUNK_BYTES"), "20mb"),
		"uncompressed bytes per upload chunk in human units (b/kb/mb/gb; bare number = MB; 0 = no byte bound; env TESTORAMA_CHUNK_BYTES). Default 20mb")
	// Ref-less server lane (add-remote-import-identity): overall bound on
	// waiting for one server-side job — a stuck "running" lease must not
	// hang the CLI forever; past the bound it exits with the job id and
	// how to re-check (the server job keeps running).
	jobTimeout := fs.Duration("job-timeout", serverImportJobTimeoutDefault,
		"with a URL source and no --testrun-ref: overall wait for the server-side import job (0 = no bound; env TESTORAMA_IMPORT_JOB_TIMEOUT)")
	// The TTY progress bar (openspec add-upload-progress): one
	// redrawing line on the --results-dir lane's terminal runs; pipes,
	// redirects and CI keep today's line output byte-identical (the
	// examples jsonl redirect pins it). URL lanes keep their own
	// progress line (progress.go).
	progressMode := fs.String("progress", FirstNonEmpty(os.Getenv("TESTORAMA_PROGRESS"), cli.ProgressAuto),
		"upload progress bar: auto (a terminal, not CI — pipes and CI keep line output), on (force), off (env TESTORAMA_PROGRESS)")
	if v := os.Getenv("TESTORAMA_IMPORT_JOB_TIMEOUT"); v != "" {
		if d, perr := time.ParseDuration(v); perr == nil {
			*jobTimeout = d
		} else {
			return UsageError{fmt.Errorf("upload: TESTORAMA_IMPORT_JOB_TIMEOUT: %w", perr)}
		}
	}
	fs.Usage = SubUsage(fs, "testo upload --api-url URL --project P [SOURCE-URL | --testrun-ref REF --results-dir DIR] [flags]",
		"testorama upload --api-url http://testorama:8080 --project acme --testrun-ref ci#42 --results-dir allure-results",
		"testo upload --api-url http://testorama:8080 --project acme --testrun-ref ci#42 https://ci.example.test/artifacts/42/allure-report --include-report",
		"testo upload --api-url http://testorama:8080 --project acme https://ci.example.test/artifacts/42/allure-report  # no ref: the server derives/assigns it")
	if WantsHelp(args) {
		fs.Usage()
		return nil
	}
	if err := fs.Parse(args); err != nil {
		return UsageError{err}
	}
	if *format != "text" && *format != "json" {
		return fmt.Errorf("upload: unknown --format %q (text|json)", *format)
	}
	pmode, perr := cli.ParseProgressMode(*progressMode)
	if perr != nil {
		return fmt.Errorf("upload: --progress: %w", perr)
	}
	if *retries < 1 {
		return errors.New("upload: --retries must be ≥ 1")
	}
	tusLimit, terr := tusThresholdFromFlag(*tusThreshold)
	if terr != nil {
		return fmt.Errorf("upload: %w", terr)
	}
	// URL source: exactly one positional, and it must be http(s).
	srcURL := ""
	if fs.NArg() > 0 {
		if fs.NArg() > 1 {
			return UsageError{fmt.Errorf("upload: one source at a time — a results dir via --results-dir or ONE source URL, got %d positional args", fs.NArg())}
		}
		if u, uerr := url.Parse(fs.Arg(0)); uerr != nil || u.Scheme != "http" && u.Scheme != "https" || u.Host == "" {
			return UsageError{fmt.Errorf("upload: positional source %q is not an http(s) URL (use --results-dir for a local directory)", fs.Arg(0))}
		}
		srcURL = fs.Arg(0)
	}
	// The ref contract (add-remote-import-identity): a URL source may
	// omit --testrun-ref — the server derives it from the report's
	// executor context or assigns UP-<8hex> from the URL (the completion
	// line prints it back). A local results dir has no report to derive
	// from: the ref stays REQUIRED there.
	if *testRunRef == "" && srcURL == "" {
		return errors.New("upload: --testrun-ref is required for --results-dir uploads (URL sources derive or get assigned a ref server-side)")
	}
	if *allowPrivateHosts && srcURL == "" {
		return UsageError{errors.New("upload: --allow-private-hosts applies only to URL sources (--results-dir uploads never fetch a remote location)")}
	}
	// Run-level globals flags (add-run-artifacts): the CI crash-capture
	// lane. They anchor to a ref-resolved run — standalone (no results
	// dir) or alongside a dir/URL upload.
	globals, gerr := globalArtifactInputs(*globalStdout, *globalStderr, *globalError)
	if gerr != nil {
		return UsageError{fmt.Errorf("upload: %w", gerr)}
	}
	if len(globals) > 0 && strings.TrimSpace(*testRunRef) == "" && srcURL != "" {
		return UsageError{errors.New("upload: --global-stdout/--global-stderr/--global-error need --testrun-ref on URL sources (the ref-less lane's run resolves server-side, after the CLI is gone)")}
	}
	var gate int64
	if *maxAttachment != "" {
		g, gerr := units.ParseBytes(*maxAttachment)
		if gerr != nil {
			return UsageError{fmt.Errorf("upload: --max-attachment: %w", gerr)}
		}
		gate = g
	}
	var maxTotalB int64
	if *maxTotal != "" {
		m, merr := units.ParseBytes(*maxTotal)
		if merr != nil {
			return UsageError{fmt.Errorf("upload: --max-total: %w", merr)}
		}
		maxTotalB = m
	}
	batchBytesN, berr := units.ParseBytes(*batchBytesFlag)
	if berr != nil {
		return UsageError{fmt.Errorf("upload: --batch-bytes: %w (want e.g. 64mb)", berr)}
	}
	if batchBytesN <= 0 {
		return UsageError{errors.New("upload: --batch-bytes: must be > 0 (want e.g. 64mb)")}
	}
	if *batchFilesFlag <= 0 {
		return UsageError{errors.New("upload: --batch-files must be ≥ 1")}
	}
	if *chunkFilesFlag < 0 {
		return UsageError{errors.New("upload: --chunk-files must be ≥ 0 (0 = the classic single-batch lane)")}
	}
	chunkBytesN, cherr := units.ParseBytes(*chunkBytesFlag)
	if cherr != nil {
		return UsageError{fmt.Errorf("upload: --chunk-bytes: %w (want e.g. 20mb, or 0 for no bound)", cherr)}
	}
	if chunkBytesN < 0 {
		return UsageError{errors.New("upload: --chunk-bytes: must be ≥ 0 (want e.g. 20mb, or 0 for no bound)")}
	}
	reqHeaders, herr := importRequestHeaders(*headers)
	if herr != nil {
		return UsageError{fmt.Errorf("upload: %w", herr)}
	}

	// Client settings + project/URL autodiscovery (add-run-autodiscovery).
	// upload REFUSES the git/cwd name fallback: it uploads an existing
	// dir — an accidental project id is worse than a required flag —
	// unless --project- explicitly opts in.
	cs, cerr := cfgfile.LoadClientSettings()
	if cerr != nil {
		return fmt.Errorf("upload: %w", cerr)
	}
	for _, w := range cs.Warnings {
		fmt.Fprintf(os.Stderr, "testorama: %s\n", w)
	}
	resolvedURL, cerr := resolveClientAPIURL(*apiURL, cs)
	if cerr != nil {
		return fmt.Errorf("upload: %w", cerr)
	}
	proj, projSource, cerr := resolveProjectID(*project, cs, *projectDash)
	if cerr != nil {
		return fmt.Errorf("upload: %w", cerr)
	}
	fmt.Fprintf(os.Stderr, progName+" upload: project %s (from %s)\n", proj, projSource)

	// [cli] env file: {KEY} refs in ref/title expand; the entries ride
	// the upload as (merged) environment.properties (volume-watcher parity).
	envProps, _ := loadClientEnvProps(cs, func(format string, a ...any) {
		fmt.Fprintf(os.Stderr, progName+" upload: "+format+"\n", a...)
	})
	// Git context capture (add-analytics-foundations §3.1+3.2, the
	// no-git-runtime user law): CI env vars first, direct .git file
	// reads the fallback, env-over-.git per field. Runs at upload time
	// on every lane; --no-git-props opts out. The git.branch/git.tag/
	// git.commit pairs overlay the env-file entries (the capture knows
	// the real VCS context; file-authored values fill the REST) and are
	// exposed for the ingest-side wiring (the property source stamp —
	// the ci tier — lands with the analytics schema lane).
	//
	// URL sources are ENV-ONLY (review 3.5c): the report comes from the
	// remote location, and the local checkout is some OTHER repository
	// (possibly the tooling repo itself) — attaching its branch/tag/
	// commit would lie about the import. The CI env vars still describe
	// the pipeline that triggered it, so they keep riding.
	if !*noGitProps {
		var gc vcs.Context
		if srcURL != "" {
			gc = vcs.CaptureFromEnv(os.Getenv)
		} else {
			dirs := []string{".", *resultsDir} // the results dir may sit inside the checkout while testo runs from outside it
			gc = vcs.Capture(os.Getenv, dirs...)
		}
		if len(gc.Properties()) > 0 {
			if envProps == nil {
				envProps = map[string]string{}
			}
			for _, p := range gc.Properties() {
				envProps[p.Key] = p.Value
			}
			cli.NewNarrated(os.Stdout, os.Stderr, ResolveVerbosity()).Note(cli.LevelVerbose,
				"git context: %s", gc)
		}
	}
	expand := func(s string) string {
		if s == "" || envProps == nil {
			return s
		}
		out, missing := expandEnvTemplate(s, envProps)
		for _, k := range missing {
			fmt.Fprintf(os.Stderr, progName+" upload: env file %s has no value for {%s} — keeping the literal placeholder in %q\n", cs.EnvFile, k, s)
		}
		return out
	}
	ref, uploadTitle := expand(*testRunRef), expand(*title)
	// Milestone/version stamps (task 3.3): the explicit flag (or its env
	// var — the flag default) wins per-key over env-file entries; the
	// values expand {KEY} refs from the env file like ref/title. They
	// ride the SAME environment.properties merge as everything else on
	// every property-carrying lane (batch, tus, URL stream — the
	// ref-less server lane warns instead).
	envProps = stampEnvProp(envProps, "milestone", expand(*milestone))
	envProps = stampEnvProp(envProps, "version", expand(*version))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// API key precedence (add-cli-login): flag > env > [cli] > the
	// stored login — and a stored token only rides to its own server.
	key, keyNote := StoredAPIKey(resolvedURL, *apiKey)
	if keyNote != "" {
		fmt.Fprintf(os.Stderr, progName+" upload: %s\n", keyNote)
	}
	cl := newClient(resolvedURL, key, *timeout)

	// URL imports render ONE in-place progress line (elapsed · ↓ fetched
	// · ↑ uploaded — progress.go); local-dir uploads keep plain output.
	// The ref-less server lane has no client-side fetch/upload to meter —
	// it prints the enqueue line and polls (publishServerImport).
	var pl *progressLine
	if srcURL != "" && ref != "" {
		pl = newProgressLine(os.Stderr)
		defer pl.end()
	}

	if srcURL != "" {
		if StreamURLSource == nil {
			// The thin build refuses the FEATURE, not the flags: every
			// flag parsed above identically; the fat binary owns the
			// remote-import registry (importfmt pulls the server ingest
			// closure into the binary — exactly what testo-client
			// sheds). Usage error: wrong tool, wrong invocation shape.
			return UsageErr("upload: URL sources need the full testorama binary (this is testo-client) — install testorama or pass --results-dir")
		}
		if ref == "" {
			// Client-held request headers cannot ride this lane: the
			// SERVER fetches, and secrets never cross the API (the same
			// rule as the remote-import body). Refuse the combination
			// instead of silently dropping auth material — both sources of
			// client-held headers (the flag and the env form) merge before
			// this check, so neither can slip through unnamed.
			if len(reqHeaders) > 0 {
				return UsageErr("upload: --header / TESTORAMA_IMPORT_HEADER_<NAME> values are client-held and cannot ride the ref-less server lane — pass --testrun-ref to keep the client-side streaming lane, or define a named credential in imports.yaml and reference it from the API job ({\"credential\": \"<name>\"})")
			}
			if *allowPrivateHosts {
				// A CLI flag must never lift the SERVER's SSRF guard: the
				// ref-less lane has the server fetch, and its private-
				// destination opt-in is config-owned ([imports]
				// allow_private_hosts — the operator's say-so, not the
				// caller's). Refuse with both remedies instead of silently
				// ignoring the flag (a user pointing at a LAN artifact
				// server would otherwise wait out a job that can only fail
				// ssrf-refused).
				return UsageErr("upload: --allow-private-hosts opts in the LOCAL fetch only and cannot ride the ref-less server lane (the server fetches, and its SSRF guard answers to server config, never a CLI flag) — pass --testrun-ref to fetch on this machine, or set allow_private_hosts in the server's config (testorama.toml [imports] or imports.yaml in its config dir)")
			}
			if uploadTitle != "" {
				fmt.Fprintf(os.Stderr, "%s upload: --title applies to --testrun-ref runs; ignored on the ref-less server lane (the derived run titles itself with its ref)\n", progName)
			}
			if *milestone != "" || *version != "" {
				// Properties ride the upload BATCHES, and this lane has none
				// client-side — say so instead of silently dropping the stamp.
				fmt.Fprintf(os.Stderr, "%s upload: --milestone/--version apply to --testrun-ref runs; ignored on the ref-less server lane (properties ride the upload batches, which the server-side job fetches itself)\n", progName)
			}
			return publishServerImport(ctx, cl, serverImportArgs{
				srcURL: srcURL, project: proj, formatID: *importFormat, gate: gate,
				maxFiles:      *maxFiles,
				includeReport: *includeReport, retries: *retries, format: *format,
				timeout: *jobTimeout, space: *space,
			})
		}
		return publishURLStream(ctx, cl, pl, urlStreamArgs{
			srcURL: srcURL, project: proj, ref: ref, title: uploadTitle, space: *space,
			formatID: *importFormat, gate: gate, maxFiles: *maxFiles, maxTotal: maxTotalB,
			headers: reqHeaders, keepOpen: *includeReport, retries: *retries,
			batchFiles: *batchFilesFlag, batchBytes: batchBytesN, resume: *resumeFlag,
			format: *format, envProps: envProps, allowPrivateHosts: *allowPrivateHosts,
		})
	}

	root, err := filepath.Abs(*resultsDir)
	if err != nil {
		return err
	}
	_, statErr := os.Stat(root)
	dirPresent := statErr == nil
	if !dirPresent && len(globals) == 0 {
		return fmt.Errorf("upload: results dir %s is not a directory", root)
	}

	// The globals lane (add-run-artifacts): resolve the ref's run
	// idempotently and register the artifacts BEFORE the batch/tus lanes —
	// the crash-capture case has no results dir at all (standalone mode:
	// the create is the run's whole life; the tail batch of a dir upload
	// reuses the same run by ref).
	if len(globals) > 0 {
		lv, _, rerr := resolveTestRun(ctx, cl, proj, ref, uploadTitle, executorFromEnv(), *space)
		if rerr != nil {
			return fmt.Errorf("upload: global artifacts: %w", rerr)
		}
		if err := postRunGlobals(ctx, cl, proj, lv.ID, globals); err != nil {
			return fmt.Errorf("upload: global artifacts: %w", err)
		}
		fmt.Fprintf(os.Stderr, progName+" upload: %d run-level globals registered on %s\n", len(globals), lv.ID)
		if !dirPresent {
			// Standalone crash-capture: no results to upload — the globals
			// ARE the run. Finish it so CI surfaces a complete run.
			if err := finishRunQuiet(ctx, cl, proj, lv.ID); err != nil {
				return fmt.Errorf("upload: global artifacts: finish: %w", err)
			}
			return nil
		}
	}

	// tus routing (openspec add-tus-uploads): files above the threshold
	// leave the batch lane. With none above, the batch lane runs exactly
	// as before — zero behavior change below the threshold.
	big, small, perr := partitionByThreshold(root, tusLimit)
	if perr != nil {
		return perr
	}

	if len(big) > 0 {
		return publishTUS(ctx, cl, root, proj, ref, uploadTitle,
			*reportURL, *format, *retries, big, small, envProps, *space,
			*chunkFilesFlag, chunkBytesN)
	}
	// The dir lane's bar (add-upload-progress): gated here, once, so
	// the batch lanes below receive a nil bar on every non-terminal run
	// and keep today's output path byte-identical. The tus lane above
	// keeps its own per-file lines (it has its own progress rendering).
	bar := newUploadBar(pmode, *format)
	defer bar.End() // the error-path broom; the happy path resolved at Finish
	_, err = publishBatchLane(ctx, cl, root, proj, ref, uploadTitle,
		*reportURL, *format, *retries, envProps, *space,
		*chunkFilesFlag, chunkBytesN, bar)
	return err
}

// publishBatchLane is the plain batch POST lane (zips root, one request,
// auto-resolve by ref, auto-finish server-side): the tail of the dir
// upload path, shared with the URL source (which spools first).
// Lease handshake (openspec add-upload-lease): resolve the ref's run,
// begin the lease, refresh rides the batch header, close with the
// explicit finish — a degraded (nil) lease keeps exactly today's
// one-shot flow (implicit finish server-side).
//
// add-chunked-uploads (B5-01a): a set that exceeds a chunk bound
// (--chunk-files/--chunk-bytes) uploads as bounded chunks — each its
// own batch+commit against the SAME testrun, ?live=1 on every chunk
// but the last (the finish rides the final chunk exactly like the URL
// stream lane), and a resume probe (B5-02) skips files whose content
// hash already landed, so a re-run never re-POSTs committed chunks.
// A set that fits one chunk runs the classic single-shot path below,
// byte-identical with the pre-chunking lane.
func publishBatchLane(ctx context.Context, cl *client, root, proj, ref, title, reportURL,
	format string, retries int, envProps map[string]string, space string,
	chunkFiles int, chunkBytes int64, bar *cli.ProgressBar) (batchResult, error) {
	q := url.Values{}
	if title != "" {
		q.Set("title", title)
	}
	path := "/api/v1/projects/" + url.PathEscape(proj) + "/uploads"
	if enc := q.Encode(); enc != "" {
		path += "?" + enc
	}

	ui := cli.NewNarrated(os.Stdout, os.Stderr, ResolveVerbosity())
	var spin *cli.Spinner
	if format != "json" && bar == nil {
		// The long-op spinner the design promised (task 2.1): zipping +
		// uploading the whole dir animates on a TTY; piped/CI output stays
		// clean (the plain Spinner is a silent no-op until Stop's final line).
		// With the bar lane active (add-upload-progress) the bar owns the
		// line instead — one renderer per terminal row, never two.
		spin = ui.Spinner("uploading " + root)
	}
	note := func(f string, a ...any) { ui.Note(cli.LevelVerbose, f, a...) }
	// meta routes info-class narration through the bar lane when it owns
	// the row (lift + print); the plain path keeps ui.Meta's bytes.
	metaf := func(f string, a ...any) {
		if bar != nil {
			bar.Note(f, a...)
			return
		}
		ui.Meta(f, a...)
	}
	// stopLine lands the spinner's final line, or its bar-lane twin when
	// the bar owns the row (always-print — failures never swallow).
	stopLine := func(msg string, fail bool) {
		if spin != nil {
			if fail {
				spin.StopFail(msg)
			} else {
				spin.Stop(msg)
			}
		} else if bar != nil {
			bar.Note("%s", msg)
		}
	}

	// Handshake open: the resolve is idempotent (201 fresh / 200 reuse —
	// the tus lane's step 1); a failed resolve proceeds leaseless: the
	// batch's own ref header auto-resolves/creates exactly as before.
	// TESTORAMA_UPLOAD_LEASE=0 skips the whole block — the classic lane,
	// zero extra calls.
	var lease *uploadLease
	var lv testRunView
	if !uploadLeaseDisabled() {
		if v, _, rerr := resolveTestRun(ctx, cl, proj, ref, FirstNonEmpty(title, ref), executorFromEnv(), space); rerr == nil {
			lv = v
			lease, _ = beginUploadLease(ctx, cl, proj, lv.ID, note)
			defer lease.Close()
		}
	}

	var res batchResult
	// Wrapper executor context rides EVERY batch (idempotent server-side):
	// the first batch that lands creates the run, and it must never be
	// blank — even a zip with no environment.properties carries the CI
	// context here (X-Testrun-Ref auto-resolution + X-Testrun-Executor).
	hdrs := map[string]string{"X-Testrun-Ref": ref, "X-Testrun-Executor": executorHeaderJSON()}
	if space != "" {
		// The explicit space rides every batch (add-push-space-default):
		// with the lease handshake skipped the FIRST batch is the mint.
		hdrs["X-Space"] = space
	}
	for k, v := range lease.batchHeaders() {
		hdrs[k] = v
	}

	// Chunk planning (add-chunked-uploads): a set within the bounds
	// plans exactly ONE chunk and keeps the classic single-shot path —
	// zero wire change for ordinary uploads. The bar's discovery phase
	// covers the walk; the plan's file table pins the denominators.
	var files []string
	var chunks [][]string
	if bar != nil {
		bar.Phase("discovering files")
	}
	if list, ferr := collectResultFiles(root); ferr == nil && len(list) > 0 {
		files = list
		if bar != nil {
			bar.Found(len(files))
			bar.Totals(len(files), sumFileSizes(root, files))
		}
		chunks = planChunks(root, files, chunkFiles, chunkBytes)
	} else if ferr != nil {
		note("chunk planning skipped (%v) — the single-shot lane will surface the walk's error", ferr)
	}
	if len(chunks) > 1 {
		return publishChunkedLane(ctx, cl, ui, spin, note, root, proj, ref, title,
			reportURL, format, retries, envProps, hdrs, lease, lv, chunks, bar)
	}

	// fix-b5-quick B5-03: size the response cap to THIS batch. The ack
	// carries one per-file outcome per uploaded file; a committed 56k-file
	// batch's ack (~10MiB) tripped the fixed 4MiB default, the CLI reported
	// rc=2 for LANDED data, and the retry loop re-POSTed everything (the
	// upload_files shadow-row multiplier). A failed walk keeps the default
	// cap — the POST itself will surface the walk's error anyway.
	if files, ferr := collectResultFiles(root); ferr == nil {
		cl.SetMaxResponseBytes(apiclient.BatchAckCap(len(files)))
	}
	err := Retry(ctx, retries, time.Second, func() error {
		bar.InflightStart() // a retry rebuilds the pipe body: meter from zero
		body, errBody := zipDirStream(ctx, root, reportURL, envProps, barFeed(bar))
		if errBody != nil {
			return errBody
		}
		return cl.Call(ctx, "POST", path, "application/zip", body, &res, hdrs)
	})
	if err != nil {
		// Adaptive re-chunk (B5-01b's CLI half): the classic single-shot
		// lane can meet a cap refusal too — an operator's cap below this
		// set's size. Re-plan under the advertised cap and run the chunked
		// lane (once — the chunked lane's own refusal then fails honestly).
		var ae *apiError
		if errors.As(err, &ae) && ae.Code == "batch-too-large" && ae.BatchCap > 0 &&
			len(files) > ae.BatchCap {
			metaf("server caps batches at %d files — re-chunking the upload under it", ae.BatchCap)
			return publishChunkedLane(ctx, cl, ui, spin, note, root, proj, ref, title,
				reportURL, format, retries, envProps, hdrs, lease, lv,
				planChunks(root, files, ae.BatchCap, chunkBytes), bar)
		}
		if format != "json" {
			stopLine("upload failed: "+err.Error(), true)
		}
		if errors.As(err, &ae) {
			return res, fmt.Errorf("upload: request failed: %w", err)
		}
		if bar != nil {
			bar.Note("upload: server unreachable: %s", err.Error())
		} else {
			fmt.Fprintln(os.Stderr, "upload: server unreachable: "+err.Error())
		}
		os.Exit(2)
	}
	if format != "json" {
		if bar != nil {
			bar.Landed(len(files), sumFileSizes(root, files))
		} else {
			spin.Stop("uploaded batch " + res.BatchID)
		}
	}

	out := res
	if lease != nil {
		// The warm lease suppressed the server's implicit finish — close
		// the session explicitly and print the finished view (parity with
		// what the implicit path printed: lifecycle, verdict, counters).
		fin, ferr := finishRunView(ctx, cl, proj, lv.ID, executorFromEnv(), lv)
		if ferr != nil {
			return out, fmt.Errorf("upload: %w", ferr)
		}
		out.Lifecycle, out.Verdict, out.Counts = fin.Lifecycle, fin.Verdict, fin.Counts
		out.TestRunTitle = fin.Title
		lease.Close() // stops the keeper before the outcome line
	}
	if format == "json" {
		enc := json.NewEncoder(os.Stdout)
		_ = enc.Encode(out)
	} else {
		// The bar resolves into its summary (+ the report link) BEFORE
		// the outcome contract line (add-upload-progress); a nil bar is
		// today's path, untouched.
		bar.Finish(reportLink(cl.Base(), out.TestRunID))
		printUploadOutcome(out)
	}
	return out, nil
}

// publishChunkedLane is the multi-chunk dir lane (add-chunked-uploads
// B5-01a/B5-02): every chunk its own batch+commit, ?live=1 on all but
// the final POSTING chunk, the landed-hash resume probe skipping
// already-committed files, and the adaptive re-chunk under a server
// batch cap. The finish semantics mirror the URL stream lane: leased —
// explicit close; leaseless — the last chunk's implicit finish.
func publishChunkedLane(ctx context.Context, cl *client, ui *cli.UI, spin *cli.Spinner,
	note func(f string, a ...any), root, proj, ref, title, reportURL, format string,
	retries int, envProps map[string]string, hdrs map[string]string,
	lease *uploadLease, lv testRunView, chunks [][]string, bar *cli.ProgressBar) (batchResult, error) {

	// meta routes info-class narration through the bar lane when it owns
	// the terminal row (lift + print); the plain path keeps ui.Meta's bytes.
	metaf := func(f string, a ...any) {
		if bar != nil {
			bar.Note(f, a...)
			return
		}
		ui.Meta(f, a...)
	}
	// stopLine lands the spinner's final line, or its bar-lane twin.
	stopLine := func(msg string, fail bool) {
		if spin != nil {
			if fail {
				spin.StopFail(msg)
			} else {
				spin.Stop(msg)
			}
		} else if bar != nil {
			bar.Note("%s", msg)
		}
	}

	// Resume probe (B5-02): ask which content hashes already landed in
	// the resolved run; landed files are never re-POSTed (no new shadow
	// rows — B5-03's should half). Probe only with a resolved run (the
	// lease handshake's resolve); leaseless keeps the minimal wire shape
	// and rides the server's idempotent dedupe instead.
	if lv.ID != "" {
		if bar != nil {
			bar.Phase("checking landed files")
		}
		var rels []string
		var hashList []string
		relHash := map[string]string{}
		for _, c := range chunks {
			rels = append(rels, c...)
		}
		for _, rel := range rels {
			if h, herr := fileHash(filepath.Join(root, filepath.FromSlash(rel))); herr == nil {
				relHash[rel] = h
				hashList = append(hashList, h)
			}
		}
		if landed := probeLandedHashes(ctx, cl, proj, lv.ID, hashList); len(landed) > 0 {
			skipped := 0
			for i, c := range chunks {
				keep := c[:0]
				for _, rel := range c {
					if h := relHash[rel]; h != "" && landed[h] {
						skipped++
						continue // already committed in this run
					}
					keep = append(keep, rel)
				}
				chunks[i] = keep
			}
			metaf("resuming %s: %d of %d files already landed in %s — only the remaining chunks upload",
				ref, skipped, len(rels), lv.ID)
		}
	}
	// The bar's denominators are the REMAINING work (post-resume chunks)
	// — landed files are the run's past, not this invocation's upload.
	if bar != nil {
		var rels []string
		for _, c := range chunks {
			rels = append(rels, c...)
		}
		if len(rels) > 0 {
			bar.Totals(len(rels), sumFileSizes(root, rels))
		}
	}

	nonEmptyAfter := func(from int) bool {
		for j := from; j < len(chunks); j++ {
			if len(chunks[j]) > 0 {
				return true
			}
		}
		return false
	}

	var res batchResult
	posted := 0
	total := 0
	for _, c := range chunks {
		if len(c) > 0 {
			total++
		}
	}
	i := 0
	rechunked := false
	for i < len(chunks) {
		chunk := chunks[i]
		if len(chunk) == 0 {
			i++
			continue
		}
		live := nonEmptyAfter(i + 1) // intermediate chunks never finish
		// The bar's landed currency for this ack — sized lazily: the
		// non-bar path pays no extra stat walk.
		chunkBytes := int64(0)
		if bar != nil {
			chunkBytes = sumFileSizes(root, chunk)
		}
		var attempt batchResult
		err := Retry(ctx, retries, time.Second, func() error {
			bar.InflightStart() // a retry rebuilds the pipe body: meter from zero
			r, perr := chunkedUploadPost(ctx, cl, root, proj, ref, title, live,
				reportURL, envProps, hdrs, chunk, barFeed(bar))
			if perr == nil {
				attempt = r
			}
			return perr
		})
		if err != nil {
			// Adaptive re-chunk (B5-01b's CLI half): a lower operator cap is
			// advertised on the refusal — re-plan everything not yet posted
			// under it, once. A unit still over the cap fails honestly.
			var ae *apiError
			if errors.As(err, &ae) && ae.Code == "batch-too-large" && ae.BatchCap > 0 &&
				!rechunked && ae.BatchCap < len(chunk) {
				rechunked = true
				var left []string
				for j := i; j < len(chunks); j++ {
					left = append(left, chunks[j]...)
				}
				chunks = planChunks(root, left, ae.BatchCap, 0)
				metaf("server caps batches at %d files — re-chunked the remaining upload under it", ae.BatchCap)
				total = 0
				for _, c := range chunks {
					if len(c) > 0 {
						total++
					}
				}
				i = 0
				continue
			}
			if format != "json" {
				stopLine("upload failed: "+err.Error(), true)
			}
			if errors.As(err, &ae) {
				return res, fmt.Errorf("upload: request failed: %w", err)
			}
			if bar != nil {
				bar.Note("upload: server unreachable: %s", err.Error())
			} else {
				fmt.Fprintln(os.Stderr, "upload: server unreachable: "+err.Error())
			}
			os.Exit(2)
		}
		res = attempt
		posted++
		if bar != nil {
			bar.Landed(len(chunk), chunkBytes)
		}
		note("chunk %d/%d landed: batch %s", posted, total, attempt.BatchID)
		i++
	}

	// The zero-batch full resume (finding 5's contract, the URL lane's
	// twin): everything already landed — nothing POSTed, the ref's run
	// resolves + finishes explicitly. A successful upload always leaves
	// the run existing and finished.
	if posted == 0 {
		if format != "json" {
			stopLine("nothing to upload — every file already landed in "+lv.ID, false)
		}
		if lv.ID == "" {
			if v, _, rerr := resolveTestRun(ctx, cl, proj, ref, FirstNonEmpty(title, ref), executorFromEnv(), ""); rerr == nil {
				lv = v
			} else {
				return res, fmt.Errorf("upload: resolve testrun: %w", rerr)
			}
		}
		fin, ferr := finishRunView(ctx, cl, proj, lv.ID, executorFromEnv(), lv)
		if ferr != nil {
			return res, fmt.Errorf("upload: %w", ferr)
		}
		out := batchResult{
			ProjectID: proj, TestRunID: fin.ID, TestRunTitle: fin.Title,
			ExternalRef: fin.ExternalRef, Lifecycle: fin.Lifecycle,
			Verdict: fin.Verdict, Counts: fin.Counts,
		}
		if format == "json" {
			_ = json.NewEncoder(os.Stdout).Encode(out)
		} else {
			printUploadOutcome(out)
		}
		return out, nil
	}

	out := res
	if lease != nil {
		// The warm lease suppressed the final chunk's implicit finish —
		// close the session explicitly (parity with the single-shot lane).
		fin, ferr := finishRunView(ctx, cl, proj, lv.ID, executorFromEnv(), lv)
		if ferr != nil {
			return out, fmt.Errorf("upload: %w", ferr)
		}
		out.Lifecycle, out.Verdict, out.Counts = fin.Lifecycle, fin.Verdict, fin.Counts
		out.TestRunTitle = fin.Title
		lease.Close() // stops the keeper before the outcome line
	}
	if format == "json" {
		_ = json.NewEncoder(os.Stdout).Encode(out)
	} else {
		// The bar resolves into its summary (+ report link) before the
		// outcome contract line; the spinner path keeps today's line.
		if bar != nil {
			bar.Finish(reportLink(cl.Base(), out.TestRunID))
		} else {
			spin.Stop(fmt.Sprintf("uploaded %d chunk%s (batch %s)", posted, plural(posted), res.BatchID))
		}
		printUploadOutcome(out)
	}
	return out, nil
}

// envIntOr parses an env var as an int, falling back to def when unset
// or unparsable (a malformed value keeps the default — the flag help
// names the env spelling; unlike the server, the CLI never refuses to
// boot over a fat-fingered chunk knob).
func envIntOr(v string, def int) int {
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(strings.TrimSpace(v))
	if err != nil || n < 0 {
		return def
	}
	return n
}

// printUploadOutcome renders the final counters line(s) (TTY-colored
// via cli, plain when piped — CI greps stay stable). Shared by the
// batch lane and the streaming URL lane. Stream discipline
// (add-cli-verbosity): the testrun outcome line is the invocation's
// CONTRACT — stderr, printed at every level — while the per-batch line
// is verbose-class narration; json stays on stdout, untouched.
// A batch that DEDUPED files (fix-upload-dedup: identical content
// already in this testRun) gets one honest summary line at the normal
// level — the same "imported N, deduped M" vocabulary the remote-import
// lane reports, so a re-upload never looks like a silent no-op.
func printUploadOutcome(res batchResult) {
	ui := cli.NewNarrated(os.Stdout, os.Stderr, ResolveVerbosity())
	if ui.Styled() {
		ui.Contract("testrun %s (%s) %s/%s — %s", ui.Dim(res.TestRunID), res.ExternalRef,
			ui.Status(res.Lifecycle), ui.Status(res.Verdict), ui.CountsLine(CliCounts(res.Counts)))
		ui.Note(cli.LevelVerbose, "batch %s: %s", ui.Dim(res.BatchID), ui.CountsLine(CliCounts(res.Counts)))
	} else {
		ui.Contract("testrun %s (%s) %s/%s — %s", res.TestRunID, res.ExternalRef,
			res.Lifecycle, res.Verdict, res.Counts)
		ui.Note(cli.LevelVerbose, "batch %s: %s", res.BatchID, res.Counts)
	}
	if stored, deduped, quarantined := apiclient.FileOutcomeCounts(res.Files); deduped > 0 || quarantined > 0 {
		ui.Meta("batch %s: imported %d, deduped %d, quarantined %d",
			res.BatchID, stored, deduped, quarantined)
	}
}

// --- streaming URL lane (add-streaming-import, review finding 2) ---------------

// urlStreamArgs bundles the parsed flags publishURLStream needs.
type urlStreamArgs struct {
	srcURL            string
	project           string
	ref               string
	title             string
	space             string // explicit space segment (add-push-space-default); "" = none
	formatID          string
	gate              int64
	maxFiles          int
	maxTotal          int64
	headers           map[string]string
	keepOpen          bool
	retries           int
	batchFiles        int
	batchBytes        int64
	resume            bool
	format            string
	envProps          map[string]string
	allowPrivateHosts bool // --allow-private-hosts: the client fetch's private-destination opt-in
}

// importSpoolParent is the streaming lane's spool parent directory
// (env TESTORAMA_IMPORT_SPOOL overrides; default os.TempDir()+
// /testorama-import — stable across runs so resume works).
func importSpoolParent() string {
	if p := os.Getenv("TESTORAMA_IMPORT_SPOOL"); p != "" {
		return p
	}
	return filepath.Join(os.TempDir(), "testorama-import")
}

// urlSpoolKey derives the stable per-source spool dir name (16 hex of
// the URL's SHA-256): stable across runs (resume), unique per source
// (concurrent imports never share a staging root — the Spooler's
// batch-%06d dirs and the journal are per-source by construction).
func urlSpoolKey(rawURL string) string {
	sum := sha256.Sum256([]byte(rawURL))
	return hex.EncodeToString(sum[:8])
}

// stampEnvProp overlays one flag-provided property onto the riding
// set (nil-safe): an empty value (flag unset, env var unset) stamps
// nothing; a non-empty one wins per-key over whatever the env file
// carried for that key (flag > env var > config file, the CLI chain).
func stampEnvProp(props map[string]string, key, value string) map[string]string {
	if value == "" {
		return props
	}
	if props == nil {
		props = map[string]string{}
	}
	props[key] = value
	return props
}

// mergeStagedEnvProps writes the riding properties into a staged URL
// batch dir as its environment.properties: an existing staged file is
// MERGED (riding keys win per-key — the envPropsContent contract shared
// with zipDirStream), a missing one is created. Returns the file list
// to zip, extended when the file was created. The staged dir is this
// callback's scratch space (the seam removes it when the callback
// returns); a write failure keeps the original list — property staging
// must never fail a batch.
func mergeStagedEnvProps(dir string, names []string, props map[string]string) []string {
	const envPropsName = "environment.properties"
	has := false
	for _, n := range names {
		if n == envPropsName {
			has = true
			break
		}
	}
	var existing []byte
	if has {
		existing, _ = os.ReadFile(filepath.Join(dir, envPropsName)) //nolint:gosec // G304: the URL lane's staged batch dir (the spooler's own scratch, b.Dir) under a constant file name (fix-lint-gosec, R-LG-4)
	}
	body := envPropsContent(existing, props)
	if len(body) == 0 {
		return names
	}
	if err := os.WriteFile(filepath.Join(dir, envPropsName), body, 0o600); err != nil {
		return names
	}
	if !has {
		names = append(names, envPropsName)
	}
	return names
}

// uploadLaneFail maps a failed HTTP stage to the lane's exit-code
// contract (parity with publishBatchLane): an APIError is an upload
// failure (exit 1), anything else is server-unreachable (exit 2).
func uploadLaneFail(stage string, err error) error {
	var ae *apiError
	if errors.As(err, &ae) {
		return fmt.Errorf("upload: %s: %w", stage, err)
	}
	fmt.Fprintln(os.Stderr, "upload: server unreachable: "+err.Error())
	os.Exit(2)
	return nil
}

// publishURLStream is the URL lane: preflight sizing (fail fast,
// transport-honest), then bounded batches — each staged to a per-source
// spool dir, zipped and POSTed through the batch upload lane with
// ?live=1 on every batch but the LAST (the last one carries the
// implicit finish). Disk stays bounded at one batch; nothing over the
// server's max_body_mb is ever POSTed whole (the >100 MB one-shot 413
// class is dead). The zero-batch full-resume path resolves the ref and
// finishes explicitly (finding 5): a successful URL upload always
// leaves the ref's run existing and finished.
func publishURLStream(ctx context.Context, cl *client, pl *progressLine, a urlStreamArgs) error {
	spoolRoot := filepath.Join(importSpoolParent(), urlSpoolKey(a.srcURL))

	// Upload lease (openspec add-upload-lease): resolve + begin BEFORE
	// the fetch — the fetch phase can outlast every server timeout with
	// no batch in sight, exactly the silence the handshake exists for.
	// The keeper refreshes through fetch, pauses between batches and the
	// snapshot; the batch header rides every POST; the explicit finish
	// at the tail closes the session. Degraded (nil): today's flow. The
	// resolve is kept regardless of the begin's outcome — the zero-batch
	// tail reuses it (one resolve per invocation, leased or not).
	var lease *uploadLease
	var leasedView testRunView
	var leasedCreated bool
	if !uploadLeaseDisabled() {
		if lv, st, rerr := resolveTestRun(ctx, cl, a.project, a.ref, FirstNonEmpty(a.title, a.ref), executorFromEnv(), a.space); rerr == nil {
			leasedView = lv
			leasedCreated = st == http.StatusCreated
			lease, _ = beginUploadLease(ctx, cl, a.project, lv.ID,
				func(f string, args ...any) { fmt.Fprintf(os.Stderr, progName+" upload: "+f+"\n", args...) })
		}
	}
	defer lease.Close()

	var (
		batches int
		upBytes int64
		lastRes batchResult
	)
	res, serr := StreamURLSource(ctx, a.srcURL, URLStreamOptions{
		FormatID: a.formatID, Ref: a.ref, Gate: a.gate,
		MaxFiles: a.maxFiles, MaxTotal: a.maxTotal, Headers: a.headers,
		FetchRetries: a.retries, // --retries also bounds per-fetch transient retries on this lane
		BatchFiles:   a.batchFiles, BatchBytes: a.batchBytes,
		NoResume: !a.resume, KeepOpen: a.keepOpen,
		AllowPrivateHosts: a.allowPrivateHosts,
	}, spoolRoot,
		func(est URLEstimate) {
			// Preflight, before any report body is fetched: print the
			// projection (the refusal for over-cap sources happened inside
			// the seam) and seed the upload segment's total when the
			// transport measured it exactly.
			if pl != nil {
				pl.newline()
			}
			count := "unknown"
			if est.Files >= 0 {
				count = tildeMark(est.FilesExact) + humanCount(int(est.Files)) + " files"
			}
			bytes := "unknown"
			if est.Bytes >= 0 {
				bytes = tildeMark(est.BytesExact) + units.Format(est.Bytes)
			}
			fmt.Fprintf(os.Stderr, progName+" upload: source %s (%s): %s, %s\n", a.srcURL, est.Transport, count, bytes)
			if pl != nil {
				// The RESULT dimension seeds from the projection (~R) and goes
				// exact as batches land (pl.results) — the meaning behind the
				// file count (addendum: files+bytes are transport truth).
				pl.resultsProjected(est.Results, est.ResultsExact)
				if est.Bytes > 0 && est.BytesExact {
					pl.uploadPhase(est.Bytes)
				} else {
					pl.uploadPhase(0)
				}
			}
		},
		func(b URLStreamBatch) error {
			// One batch: zip the staged dir (streaming pipe — a retry
			// rebuilds the body, pipes are single-consumption) and POST
			// it through the batch lane. live=1 on every batch but the
			// last; the last POST carries the implicit finish.
			//
			// The riding properties (env-file entries, the env-only git
			// capture, the milestone/version stamps) merge into the staged
			// dir's environment.properties BEFORE zipping — without this
			// the URL lane's batches carried none of them (the envProps
			// arg existed but was never consumed). Same merge semantics as
			// zipDirStream: riding keys win per-key over staged values.
			files := b.Files
			if len(a.envProps) > 0 {
				files = mergeStagedEnvProps(b.Dir, b.Files, a.envProps)
			}
			nb := dirBytes(b.Dir)
			var res batchResult
			batchHdrs := lease.batchHeaders()
			if a.space != "" {
				// The explicit space rides every batch (add-push-space-default):
				// with the lease handshake skipped the FIRST batch is the mint.
				batchHdrs["X-Space"] = a.space
			}
			perr := Retry(ctx, a.retries, time.Second, func() error {
				body := apiclient.ZipFiles(ctx, b.Dir, files)
				r, perr := cl.PostUploadBatchWithHeaders(ctx, a.project, a.ref, a.title, !b.Last, executorHeaderJSON(), body, batchHdrs)
				body.Finish(perr)
				if perr == nil {
					res = r
				}
				return perr
			})
			if perr != nil {
				return uploadLaneFail("batch upload", perr)
			}
			batches++
			lastRes = res
			upBytes += nb
			if pl != nil {
				pl.uploaded(upBytes)
				if b.Results > 0 {
					pl.results(b.Results) // cumulative result records through this batch
				}
			}
			return nil
		},
		func(files int, bytes int64, _ string) {
			if pl != nil {
				pl.fetched(files, bytes)
			}
		})
	if serr != nil {
		if pl != nil {
			pl.newline()
		}
		return fmt.Errorf("upload: %w", serr)
	}
	if res.Snapshot != nil {
		defer res.Snapshot.Close()
	}
	for _, w := range res.Warnings {
		fmt.Fprintf(os.Stderr, progName+" upload: warning: %s\n", w)
	}

	// The zero-batch path (finding 5): every file was journal-skipped —
	// nothing was POSTed, so the ref's run gets its finish HERE. By the
	// journal's own invariant the previous run's final batch already
	// finished it (live=1 never rides the final batch), but an explicit
	// resolve+finish also covers a fresh ref pointed at a spool dir whose
	// marks landed under another one — the contract: a successful URL
	// upload always leaves the ref's run existing and finished.
	if batches == 0 {
		fmt.Fprintf(os.Stderr, progName+" upload: nothing to upload — %d files of this source already landed in a previous run (%s)\n",
			res.Resumed, spoolRoot)
		var out batchResult
		if leasedView.ID != "" {
			// The upfront resolve already answered the create — finish from
			// it (one resolve per invocation).
			fin, ferr := finishRunView(ctx, cl, a.project, leasedView.ID, executorFromEnv(), leasedView)
			if ferr != nil {
				return uploadLaneFail("finish", ferr)
			}
			out = batchResult{
				ProjectID: a.project, TestRunID: fin.ID, TestRunTitle: fin.Title,
				ExternalRef: fin.ExternalRef, Lifecycle: fin.Lifecycle, Verdict: fin.Verdict,
				Counts: fin.Counts, Created: leasedCreated,
			}
		} else {
			// The upfront resolve itself failed (transport): the old
			// resolve+finish path — the contract stands: a successful URL
			// upload always leaves the ref's run existing and finished.
			o, zerr := finishStreamedRun(ctx, cl, a)
			if zerr != nil {
				return zerr
			}
			out = o
		}
		if a.format == "json" {
			_ = json.NewEncoder(os.Stdout).Encode(out)
		} else {
			printUploadOutcome(out)
		}
		if res.Snapshot != nil {
			if uerr := res.Snapshot.Upload(ctx, cl, a.project, a.ref, a.format); uerr != nil {
				return fmt.Errorf("upload: report snapshot: %w", uerr)
			}
		}
		return nil
	}

	skippedNote := fmt.Sprintf("%d skipped", res.Skipped)
	if res.SkippedBytes > 0 {
		skippedNote = fmt.Sprintf("%d skipped (%s — the total-byte cap's remaining budget)", res.Skipped, units.Format(res.SkippedBytes))
	}
	fmt.Fprintf(os.Stderr, progName+" upload: imported %d results, %d attachments (%s, %d ignored) in %d batches\n",
		res.Results, res.Attachments, skippedNote, res.Ignored, batches)
	if lease == nil {
		// Leaseless (older server / refused begin): the last batch's
		// implicit finish already landed — print and snapshot exactly as
		// before.
		if a.format == "json" {
			_ = json.NewEncoder(os.Stdout).Encode(lastRes)
		} else {
			printUploadOutcome(lastRes)
		}
		if res.Snapshot != nil {
			if uerr := res.Snapshot.Upload(ctx, cl, a.project, a.ref, a.format); uerr != nil {
				return fmt.Errorf("upload: report snapshot: %w", uerr)
			}
		}
		return nil
	}
	// Leased session close: the warm lease suppressed the last batch's
	// implicit finish — snapshot first (still inside the open session),
	// then the explicit finish, then ONE outcome line from the finished
	// view (parity with the implicit path it replaces).
	if res.Snapshot != nil {
		if uerr := res.Snapshot.Upload(ctx, cl, a.project, a.ref, a.format); uerr != nil {
			return fmt.Errorf("upload: report snapshot: %w", uerr)
		}
	}
	fin, ferr := finishRunView(ctx, cl, a.project, leasedView.ID, executorFromEnv(), leasedView)
	if ferr != nil {
		return uploadLaneFail("finish", ferr)
	}
	out := lastRes
	out.Lifecycle, out.Verdict, out.Counts = fin.Lifecycle, fin.Verdict, fin.Counts
	out.TestRunTitle = fin.Title
	lease.Close() // session closed: stop the keeper before the outcome line
	if a.format == "json" {
		_ = json.NewEncoder(os.Stdout).Encode(out)
	} else {
		printUploadOutcome(out)
	}
	return nil
}

// finishStreamedRun resolves the ref's testrun idempotently (201 fresh
// / 200 existing) and finishes it explicitly (idempotent on an already
// finished run; closed runs keep their stored finish snapshot). Returns
// the batchResult-shaped view the lane prints.
func finishStreamedRun(ctx context.Context, cl *client, a urlStreamArgs) (batchResult, error) {
	lv, status, rerr := resolveTestRun(ctx, cl, a.project, a.ref, a.title, executorFromEnv(), a.space)
	if rerr != nil {
		return batchResult{}, uploadLaneFail("resolve testrun", rerr)
	}
	fbody, _ := json.Marshal(map[string]any{"executor": executorFromEnv()})
	var fin testRunView
	if ferr := Retry(ctx, 5, time.Second, func() error {
		return cl.CallBytes(ctx, "POST",
			"/api/v1/projects/"+url.PathEscape(a.project)+
				"/testruns/"+url.PathEscape(lv.ID)+"/finish",
			"application/json", fbody, &fin, nil)
	}); ferr != nil {
		var ae *apiError
		if errors.As(ferr, &ae) && (ae.Status == http.StatusConflict) {
			// Closed or already-finished: the lifecycle is complete.
			fin = testRunView(lv)
		} else {
			return batchResult{}, uploadLaneFail("finish", ferr)
		}
	}
	return batchResult{
		ProjectID: a.project, TestRunID: fin.ID, TestRunTitle: fin.Title,
		ExternalRef: fin.ExternalRef, Lifecycle: fin.Lifecycle, Verdict: fin.Verdict,
		Counts: fin.Counts, Created: status == http.StatusCreated,
	}, nil
}

// tildeMark marks approximate preflight numbers (~).
func tildeMark(exact bool) string {
	if exact {
		return ""
	}
	return "~"
}

// --- server-assigned URL lane (add-remote-import-identity) ------------------
//
// `testo upload <URL>` with NO --testrun-ref: the CLI enqueues the
// project-scoped server job (the SERVER fetches — this lane is plain
// HTTP+JSON and therefore thin-client-safe by construction; the refusal
// above stays because the ref-carrying streaming lane owns the importfmt
// registry) and polls the job to its terminal state. The ref resolves
// server-side by tier — explicit (n/a here) > executor-derived >
// server-assigned UP-<8hex> — and the completion line prints it back
// (the returned-ref contract).

// serverImportArgs bundles what the ref-less server lane needs.
type serverImportArgs struct {
	srcURL        string
	project       string
	formatID      string
	space         string // explicit space segment (add-push-space-default); "" = none
	gate          int64
	maxFiles      int // 0 = the deployment default (--max-files 0, or unset)
	includeReport bool
	retries       int
	format        string
	timeout       time.Duration // overall job wait (0 = no bound)
}

// serverImportOutcome is the lane's --format json stdout object: the
// job id, the resolved-or-assigned ref, and the run's terminal view.
type serverImportOutcome struct {
	JobID     string         `json:"jobId"`
	Ref       string         `json:"externalRef"`
	TestRunID string         `json:"testrunId"`
	Lifecycle string         `json:"lifecycle"`
	Verdict   string         `json:"verdict"`
	Counts    map[string]int `json:"counts"` // imported / deduped / quarantined
}

// serverImportPollInterval is the job-status poll cadence (the FIRST
// interval; each further poll backs off gently to the cap below — a
// long import should not ping at a fixed 500ms forever). The job does
// the fetching; the CLI just watches (SSE would carry the frames, but a
// poll needs no long-lived connection and survives CI proxy hostility).
const (
	serverImportPollInterval    = 500 * time.Millisecond
	serverImportPollMaxInterval = 2 * time.Second
)

// serverImportJobTimeoutDefault bounds the ref-less lane's overall wait
// on one server job (env/flag overridable): a stuck "running" lease must
// not hang the CLI forever — past the bound the CLI exits with the job
// id and how to re-check, while the server job keeps running.
const serverImportJobTimeoutDefault = 30 * time.Minute

// publishServerImport enqueues the project-scoped remote-import job and
// polls it to done/error, then prints the outcome and the completion
// line with the resolved-or-assigned ref.
func publishServerImport(ctx context.Context, cl *client, a serverImportArgs) error {
	body := map[string]any{"url": a.srcURL}
	if a.space != "" {
		body["space"] = a.space
	}
	if a.formatID != "" {
		body["format"] = a.formatID
	}
	if a.includeReport {
		body["include_report"] = true
	}
	if a.gate > 0 {
		body["max_attachment_bytes"] = a.gate
	}
	if a.maxFiles > 0 {
		// 0 means "no override" (--max-files default) — the server applies
		// its own deployment default; a positive value asks for a per-job
		// override, which the server may raise past its config default (up
		// to its hard ceiling) or lower, same as this flag already does on
		// the client-fetch (--testrun-ref) lane.
		body["max_files"] = a.maxFiles
	}
	raw, _ := json.Marshal(body)
	var acc struct {
		Data struct {
			JobID string `json:"jobId"`
			Ref   string `json:"ref"`
		} `json:"data"`
	}
	if err := Retry(ctx, a.retries, time.Second, func() error {
		return cl.CallBytes(ctx, "POST",
			"/api/v1/projects/"+url.PathEscape(a.project)+"/remote-import",
			"application/json", raw, &acc, nil)
	}); err != nil {
		return uploadLaneFail("remote import", err)
	}
	jobID := acc.Data.JobID
	if jobID == "" {
		return fmt.Errorf("upload: remote import accepted without a job id")
	}
	if acc.Data.Ref != "" {
		fmt.Fprintf(os.Stderr, progName+" upload: remote import enqueued as job %s (ref %s) — the server fetches %s\n",
			jobID, acc.Data.Ref, a.srcURL)
	} else {
		fmt.Fprintf(os.Stderr, progName+" upload: remote import enqueued as job %s — the server fetches %s (ref resolves during the import)\n",
			jobID, a.srcURL)
	}

	statusPath := "/api/v1/projects/" + url.PathEscape(a.project) + "/remote-import/" + url.PathEscape(jobID)
	var deadline time.Time // no bound when timeout is zero
	if a.timeout > 0 {
		deadline = time.Now().Add(a.timeout)
	}
	// The poll loop previously sat silent between the enqueue line and
	// the terminal outcome, however long the server took to fetch — the
	// status response already carries the live phase/counts (the server
	// now also feeds it fetch progress; see routes_remoteimport.go), this
	// just renders what was already there to see.
	jp := newJobProgressLine(os.Stderr)
	defer jp.end() // every exit path (timeout, interrupt, poll failure) clears the in-place line too
	interval := serverImportPollInterval
	for {
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("upload: remote import interrupted (the server job %s continues; re-running the same command converges on the same run): %w", jobID, err)
		}
		if !deadline.IsZero() && time.Now().After(deadline) {
			// The job may still complete server-side — say how to re-check,
			// never imply the import died.
			return fmt.Errorf("upload: remote import job %s still running after %s — the server job continues; re-check GET /api/v1/projects/%s/remote-import/%s or re-run the same command (it converges on the same run)",
				jobID, a.timeout, url.PathEscape(a.project), url.PathEscape(jobID))
		}
		var st struct {
			Data struct {
				Status       string         `json:"status"`
				Phase        string         `json:"phase"`
				Ref          string         `json:"ref"`
				TestRunID    string         `json:"testrunId"`
				Finished     bool           `json:"finished"`
				Counts       map[string]int `json:"counts"`
				FilesFetched int64          `json:"filesFetched"`
				BytesFetched int64          `json:"bytesFetched"`
				ResultsSoFar int64          `json:"resultsSoFar"`
				Estimate     *struct {
					Files        int64 `json:"files"`
					FilesExact   bool  `json:"filesExact"`
					Results      int64 `json:"results"`
					ResultsExact bool  `json:"resultsExact"`
				} `json:"estimate"`
				Error *struct {
					Code    string `json:"code"`
					Message string `json:"message"`
				} `json:"error"`
			} `json:"data"`
		}
		// A single failed poll never aborts a healthy import (a proxy
		// hiccup mid-job): retry the READ a few times before giving up.
		perr := Retry(ctx, 3, time.Second, func() error {
			return cl.CallBytes(ctx, "GET", statusPath, "", nil, &st, nil)
		})
		if perr != nil {
			return uploadLaneFail("job status", perr)
		}
		switch st.Data.Status {
		case "done":
			jp.end()
			return printServerImportOutcome(ctx, cl, a, jobID, st.Data.Ref, st.Data.TestRunID,
				st.Data.Finished, st.Data.Counts)
		case "error":
			jp.end()
			if e := st.Data.Error; e != nil {
				return fmt.Errorf("upload: remote import failed: %s (code %s)", e.Message, e.Code)
			}
			return fmt.Errorf("upload: remote import failed")
		case "interrupted":
			jp.end()
			return fmt.Errorf("upload: remote import was interrupted server-side — re-run the command; the idempotent pipeline dedupes already-landed files")
		}
		estimateFiles, estimateExact := int64(-1), false
		estimateResults, estimateResultsExact := int64(-1), false
		if st.Data.Estimate != nil {
			estimateFiles, estimateExact = st.Data.Estimate.Files, st.Data.Estimate.FilesExact
			estimateResults, estimateResultsExact = st.Data.Estimate.Results, st.Data.Estimate.ResultsExact
		}
		jp.update(jobProgress{
			Phase: st.Data.Phase, FilesFetched: st.Data.FilesFetched, BytesFetched: st.Data.BytesFetched,
			EstimateFiles: estimateFiles, EstimateFilesExact: estimateExact,
			ResultsSoFar: st.Data.ResultsSoFar, EstimateResults: estimateResults, EstimateResultsExact: estimateResultsExact,
			Counts: st.Data.Counts,
		})
		select {
		case <-ctx.Done():
			return fmt.Errorf("upload: remote import interrupted (the server job %s continues; re-running the same command converges on the same run): %w", jobID, ctx.Err())
		case <-time.After(interval):
			interval = min(interval*2, serverImportPollMaxInterval) // gentle backoff, capped
		}
	}
}

// printServerImportOutcome renders the terminal state: the run's view
// (one detail GET fills lifecycle/verdict), the counters line, and the
// returned-ref completion line.
func printServerImportOutcome(ctx context.Context, cl *client, a serverImportArgs, jobID, ref, runID string,
	finished bool, counts map[string]int) error {
	out := serverImportOutcome{JobID: jobID, Ref: ref, TestRunID: runID, Counts: counts,
		Lifecycle: map[bool]string{true: "finished", false: "live"}[finished]}
	if runID != "" {
		var view struct {
			Data testRunView `json:"data"`
		}
		if verr := cl.CallBytes(ctx, "GET",
			"/api/v1/projects/"+url.PathEscape(a.project)+"/testruns/"+url.PathEscape(runID),
			"", nil, &view, nil); verr == nil {
			out.Lifecycle, out.Verdict = view.Data.Lifecycle, view.Data.Verdict
			if ref == "" {
				out.Ref = view.Data.ExternalRef // belt and braces: the view carries the landed ref
			}
		}
	}
	if a.format == "json" {
		_ = json.NewEncoder(os.Stdout).Encode(out)
		return nil
	}
	ui := cli.NewNarrated(os.Stdout, os.Stderr, ResolveVerbosity())
	lifecycle, verdict := out.Lifecycle, FirstNonEmpty(out.Verdict, "unknown")
	countLine := fmt.Sprintf("imported %d, deduped %d, quarantined %d",
		out.Counts["imported"], out.Counts["deduped"], out.Counts["quarantined"])
	if ui.Styled() {
		ui.Contract("testrun %s (%s) %s/%s — %s", ui.Dim(out.TestRunID), out.Ref,
			ui.Status(lifecycle), ui.Status(verdict), countLine)
	} else {
		ui.Contract("testrun %s (%s) %s/%s — %s", out.TestRunID, out.Ref, lifecycle, verdict, countLine)
	}
	if out.Ref != "" {
		// The returned-ref contract: tell the caller the identity the
		// import converged on and how to reuse it. A contract line: any
		// level, stderr (add-cli-verbosity).
		ui.Contract("Imported as ref %s — reuse --testrun-ref %s to add further imports to the same testrun.",
			out.Ref, out.Ref)
	} else {
		ui.Contract("Imported as testrun %s — pass --testrun-ref with its external ref to add further imports to the same testrun.", out.TestRunID)
	}
	return nil
}

// --- URL source (add-remote-import + add-streaming-import) -------------
//
// The remote-import STREAMING lane is FAT-BINARY WIRING (openspec
// add-thin-client): importfmt's registry — whose package pulls the
// server's ingest/plugin closure — cannot live in this light package.
// The full binary's main injects StreamURLSource before dispatch; the
// thin client leaves it nil and a URL positional fails with a pointer
// at the fat binary (flags parse identically everywhere — the feature,
// not the surface, is what the thin build refuses).

// URLSnapshot is a still-open fetched location: Close releases it,
// Upload streams it into the remote-import snapshot lane
// (--include-report).
type URLSnapshot interface {
	Close() error
	Upload(ctx context.Context, cl *Client, project, ref, format string) error
}

// URLEstimate is the preflight sizing of a URL source in plain types
// (this package must not link importfmt; -1 = unknown, the Exact flags
// mark measurements).
type URLEstimate struct {
	Transport  string
	Files      int64
	FilesExact bool
	Bytes      int64
	BytesExact bool
	// Results projects the RESULT dimension (addendum — the progress
	// line's meaning): ~N test results the import will carry, as opposed
	// to the file count (-1 = not projected).
	Results      int64
	ResultsExact bool
	Notes        []string
}

// URLStreamOptions carries the streaming lane's knobs across the seam.
type URLStreamOptions struct {
	FormatID string
	Ref      string // journal ref binding (marks reset under a new ref)
	Gate     int64  // attachment gate
	MaxFiles int
	MaxTotal int64
	// FetchRetries bounds per-fetch retry attempts for TRANSIENT
	// transport failures inside importfmt's fetch layer (the mid-walk
	// throttle fix; 0 = importfmt's default 3, -1 disables).
	FetchRetries int
	Headers      map[string]string
	BatchFiles   int
	BatchBytes   int64
	NoResume     bool // --resume=false: import everything, no journal
	KeepOpen     bool // --include-report: return a live URLSnapshot
	// AllowPrivateHosts is --allow-private-hosts: the CLIENT fetch's
	// private-destination opt-in (the machine running testo fetches),
	// consumed by the fat seam to wire the fetch through the SSRF
	// netguard with private destinations permitted. It NEVER crosses
	// the API — the server lane's guard answers to server config only
	// (the ref-less lane refuses the flag outright in Upload).
	AllowPrivateHosts bool
	// PluginDir is where the CLI finds format plugins (openspec
	// add-plugin-platform: the CLI spawns the SAME protocol plugins the
	// server runs — no frozen converter copy). "" = auto-discover
	// <exe-dir>/plugins; TESTORAMA_PLUGIN_DIR overrides. A missing dir
	// degrades to core formats (plugin formats then answer the
	// distinct unavailable error, never a silent skip).
	PluginDir string
}

// URLStreamBatch is one landed batch: the staging directory (removed
// after the callback returns — land must not hold references into it),
// the staged file names (slash-separated, relative to Dir), and the
// cumulative RESULT count through this batch (the progress line's
// meaning dimension, going exact as batches land).
type URLStreamBatch struct {
	Index   int
	Last    bool
	Dir     string
	Files   []string
	Results int
}

// URLStreamResult is the streaming import's outcome (plain report
// counts; the files flowed through the batches).
type URLStreamResult struct {
	Format      string
	Files       int
	Results     int
	Attachments int
	Skipped     int
	// SkippedBytes sums the skip records' sizes (the soft total-cap
	// lane's honest figure — attachments past the remaining budget).
	SkippedBytes int64
	Ignored      int
	Resumed      int
	Warnings     []string
	Snapshot     URLSnapshot // non-nil when KeepOpen was set
}

// StreamURLSource runs the streaming URL import: transport-honest
// preflight (onEstimate, before any report body is fetched — an
// over-cap source refuses there), then classify + emit in bounded
// batches, each staged to disk under spoolRoot and handed to onBatch
// (removed when it returns). onProgress fires per emitted file with
// cumulative counts. Wired by the full main; nil in the thin build.
var StreamURLSource func(ctx context.Context, rawURL string, o URLStreamOptions, spoolRoot string,
	onEstimate func(est URLEstimate),
	onBatch func(b URLStreamBatch) error,
	onProgress func(files int, bytes int64, current string)) (*URLStreamResult, error)

// importRequestHeaders merges --header `NAME: VALUE` flags with
// TESTORAMA_IMPORT_HEADER_<NAME> env entries (the env suffix IS the header
// name verbatim — e.g. TESTORAMA_IMPORT_HEADER_Authorization='Bearer x').
// Flags win per name over env.
func importRequestHeaders(flagHeaders []string) (map[string]string, error) {
	out := map[string]string{}
	const envPrefix = "TESTORAMA_IMPORT_HEADER_"
	for _, kv := range os.Environ() {
		k, v, found := strings.Cut(kv, "=")
		if found && strings.HasPrefix(k, envPrefix) {
			name := strings.TrimPrefix(k, envPrefix)
			if name != "" && v != "" {
				out[name] = v
			}
		}
	}
	for _, h := range flagHeaders {
		name, value, found := strings.Cut(h, ":")
		if !found {
			return nil, fmt.Errorf("--header %q must be NAME: VALUE", h)
		}
		name, value = strings.TrimSpace(name), strings.TrimSpace(value)
		if name == "" || value == "" {
			return nil, fmt.Errorf("--header %q must be NAME: VALUE", h)
		}
		out[name] = value
	}
	return out, nil
}

// zipDirStream zips root (recursively, entries sorted for determinism) into
// a pipe reader consumed by the HTTP request. When reportURL is set, an
// executor.json entry is synthesized or merged so the server stores it as
// the testrun's report.url property. When envProps carries [cli] env-file
// entries, environment.properties is merged (env-file keys win per-key,
// matching the runner's mergeEnvProperties) or synthesized — the entries
// ride the testrun as properties.
// collectResultFiles lists one results dir's regular files as
// slash-separated rel paths, sorted (zipDirStream's walk, factored so
// the batch lane can size its response cap to the batch before
// zipping — fix-b5-quick B5-03).
func collectResultFiles(root string) ([]string, error) {
	var files []string
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return nil
		}
		files = append(files, filepath.ToSlash(rel))
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Strings(files)
	return files, nil
}

func zipDirStream(ctx context.Context, root, reportURL string, envProps map[string]string, onRead func(int64)) (io.Reader, error) {
	files, err := collectResultFiles(root)
	if err != nil {
		return nil, err
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("results dir %s is empty", root)
	}

	sawExecutor := false
	sawEnvProps := false
	pr, pw := io.Pipe()
	go func() {
		zw := zip.NewWriter(pw)
		writeErr := func(err error) {
			_ = zw.Close()
			_ = pw.CloseWithError(err)
		}
		for _, rel := range files {
			if ctx.Err() != nil {
				writeErr(ctx.Err())
				return
			}
			if filepath.Base(rel) == "executor.json" && reportURL != "" {
				sawExecutor = true
				exec := map[string]any{}
				if data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel))); err == nil { //nolint:gosec // G304: the user's own results dir (root) joined with rel, a walked path under it (fix-lint-gosec, R-LG-4)
					_ = json.Unmarshal(data, &exec)
				}
				exec["reportUrl"] = reportURL
				if _, ok := exec["type"]; !ok {
					exec["type"] = "testorama-publish"
				}
				if data, err := json.Marshal(exec); err == nil {
					if w, err := zw.Create(rel); err == nil {
						_, _ = w.Write(data)
					}
				}
				continue
			}
			if filepath.Base(rel) == "environment.properties" && len(envProps) > 0 {
				sawEnvProps = true
				body, _ := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel))) //nolint:gosec // G304: the user's own results dir (root) joined with rel, a walked path under it (fix-lint-gosec, R-LG-4)
				if w, cerr := zw.Create(rel); cerr == nil {
					_, _ = w.Write(envPropsContent(body, envProps))
				}
				continue
			}
			f, err := os.Open(filepath.Join(root, filepath.FromSlash(rel))) //nolint:gosec // G304: the user's own results dir (root) joined with rel, a walked path under it (fix-lint-gosec, R-LG-4)
			if err != nil {
				continue
			}
			info, err := f.Stat()
			if err != nil {
				_ = f.Close()
				continue
			}
			hdr, err := zip.FileInfoHeader(info)
			if err != nil {
				_ = f.Close()
				continue
			}
			hdr.Name = rel
			hdr.Method = zip.Deflate
			w, err := zw.CreateHeader(hdr)
			if err != nil {
				_ = f.Close()
				continue
			}
			_, copyErr := io.Copy(w, meterReader(f, onRead))
			_ = f.Close()
			if copyErr != nil {
				writeErr(copyErr)
				return
			}
		}
		// Synthesize executor.json when --report-url is set but the results
		// dir carries none: the server stores reportUrl as the testrun's
		// report.url property (link mode, spec 06).
		if reportURL != "" && !sawExecutor {
			exec, _ := json.Marshal(map[string]any{
				"type":      "testorama-publish",
				"reportUrl": reportURL,
			})
			if w, err := zw.Create("executor.json"); err == nil {
				_, _ = w.Write(exec)
			}
		}
		// Synthesize environment.properties when [cli] env_file is set but
		// the results dir carries none (the merge case was handled above).
		if len(envProps) > 0 && !sawEnvProps {
			if w, cerr := zw.Create("environment.properties"); cerr == nil {
				_, _ = w.Write(envPropsContent(nil, envProps))
			}
		}
		if err := zw.Close(); err != nil {
			_ = pw.CloseWithError(err)
			return
		}
		_ = pw.Close()
	}()
	return pr, nil
}

// envPropsContent merges an existing environment.properties body with the
// [cli] env-file entries and renders the file body: existing KEY=VALUE
// lines survive unless the env file carries the key (env-file wins
// per-key — the same contract the runner's mergeEnvProperties applies
// on disk), env-file keys append sorted, comments/blank lines drop only
// when they collide with nothing (kept verbatim otherwise).
func envPropsContent(existing []byte, props map[string]string) []byte {
	keep := map[string]bool{}
	var lines []string
	for _, l := range strings.Split(string(existing), "\n") {
		l = strings.TrimSpace(l)
		if l == "" {
			continue
		}
		key := l
		if i := strings.Index(l, "="); i > 0 {
			key = l[:i]
		}
		if _, ours := props[key]; ours {
			continue // env-file key wins
		}
		if keep[key] {
			continue // duplicate: first occurrence wins
		}
		keep[key] = true
		lines = append(lines, l)
	}
	lines = append(lines, clientEnvPropsLine(props)...)
	if len(lines) == 0 {
		return nil
	}
	return []byte(strings.Join(lines, "\n") + "\n")
}

// partitionByThreshold splits a results dir's regular files by the tus
// routing threshold (openspec add-tus-uploads): files strictly above it
// upload resumably; the rest stay on the batch lane. Sorted for
// determinism.
func partitionByThreshold(root string, threshold int64) (big, small []string, err error) {
	err = filepath.WalkDir(root, func(p string, d os.DirEntry, werr error) error {
		if werr != nil || !d.Type().IsRegular() {
			return nil
		}
		rel, rerr := filepath.Rel(root, p)
		if rerr != nil {
			return nil
		}
		rel = filepath.ToSlash(rel)
		if threshold > 0 {
			if info, ierr := d.Info(); ierr == nil && info.Size() > threshold {
				big = append(big, rel)
				return nil
			}
		}
		small = append(small, rel)
		return nil
	})
	sort.Strings(big)
	sort.Strings(small)
	return big, small, err
}

// publishTUS is the tus-routed upload lane: resolve the testrun
// idempotently (the batch lane's X-Testrun-Ref auto-resolution replaced by
// an explicit create), batch the small files against the testrun-SCOPED
// upload path (never auto-finishes — the tus uploads and the explicit
// finish own the lifecycle), upload each big file resumably, then finish.
//
// Ordering matters: results land before big attachments (the tus
// completion consumer links an upload only to already-ingested results).
// Output parity with the batch lane: the last JSON line is a
// batchResult-shaped object carrying the POST-FINISH lifecycle/verdict;
// tus progress events precede it. Exit codes match the batch lane (1
// upload/finish failure, 2 server-unreachable).
func publishTUS(ctx context.Context, cl *client, root, project, ref, title, reportURL,
	format string, retries int, big, small []string, envProps map[string]string, space string,
	chunkFiles int, chunkBytes int64) error {
	ui := cli.NewNarrated(os.Stdout, os.Stderr, ResolveVerbosity())
	pg := &progress{format: format, w: os.Stdout, tw: os.Stderr, level: ResolveVerbosity(), prefix: "testorama upload"}
	var spin *cli.Spinner
	if format != "json" {
		spin = ui.Spinner("uploading " + root + " (tus lane)")
	}
	fail := func(stage string, err error) error {
		if format != "json" {
			spin.StopFail("upload failed: " + err.Error())
		}
		var ae *apiError
		if errors.As(err, &ae) {
			return fmt.Errorf("upload: %s: %w", stage, err)
		}
		fmt.Fprintln(os.Stderr, "upload: server unreachable: "+err.Error())
		os.Exit(2)
		return nil
	}

	// 1. Idempotent testrun create (201 fresh / 200 reuse — the wire call
	// the watch lane's prepare uses) with the wrapper executor context
	// pinned at creation.
	lv, status, rerr := resolveTestRun(ctx, cl, project, ref, title, executorFromEnv(), space)
	if rerr != nil {
		return fail("resolve testrun", rerr)
	}
	pg.event("testrun", "testrunId", lv.ID, "externalRef", ref, "lifecycle", lv.Lifecycle)

	// 1a. Upload lease (openspec add-upload-lease): the session begins
	// here, the side heartbeater below keeps it warm through long tus
	// transfers (the heartbeat endpoint refreshes open leases), the small
	// batch carries the header, and step 4's explicit finish closes it.
	// Degraded (nil): exactly today's flow.
	lease, _ := beginUploadLease(ctx, cl, project, lv.ID,
		func(f string, a ...any) { pg.event("lease", "message", fmt.Sprintf(f, a...)) })
	defer lease.Close()

	// The offline journal doubles as the tus location store: a killed
	// re-run of the SAME command resumes from the server offset.
	jr, jerr := openJournal(ref)
	if jerr != nil {
		return jerr
	}
	lane := &tusLane{
		base: cl.Base(), apiKey: cl.APIKey(), project: project, testRunID: lv.ID,
		pg: pg, journal: jr, tty: format != "json" && pg.verbose() && cliTTY(os.Stdout),
		retries: retries, // --retries governs the tus attempt budget too (review fix)
	}

	// 2. Small files batch first (results land before big attachments),
	// with the executor/report-url merge the batch lane applies. The zip
	// STREAMS (io.Pipe → chunked body, like the batch lane's zipDirStream —
	// review fix: the in-memory zip buffered the whole batch, which can
	// still be hundreds of MB near the threshold); each retry attempt
	// re-zips from disk (a pipe is single-consumption).
	// add-chunked-uploads: the small set chunks under the same bounds as
	// the batch lane — the testrun-scoped path never auto-finishes, so
	// every chunk posts plain and the lane's explicit finish (step 4)
	// owns the lifecycle.
	var res batchResult
	haveBatch := false
	if present := existingFiles(root, small); len(present) > 0 {
		upPath := "/api/v1/projects/" + url.PathEscape(project) +
			"/testruns/" + url.PathEscape(lv.ID) + "/uploads"
		batchHdrs := lease.batchHeaders()
		if space != "" {
			// Belt and suspenders (add-push-space-default): the resolve
			// above already carried the space — a failed-resolve retry path
			// that somehow mints via the batch still lands in the choice.
			batchHdrs["X-Space"] = space
		}
		for ci, chunk := range planChunks(root, present, chunkFiles, chunkBytes) {
			if len(chunk) == 0 {
				continue
			}
			// fix-b5-quick B5-03 (same law as the batch lane): the ack scales
			// with the posted file count.
			cl.SetMaxResponseBytes(apiclient.BatchAckCap(len(chunk)))
			var zipped []string
			var cres batchResult
			perr := Retry(ctx, retries, time.Second, func() error {
				// nil meter hook: the tus lane keeps its own per-file progress
				// lines (upload_progress.go is the batch/dir lane's bar).
				zs := zipSelectedStream(ctx, root, chunk, reportURL, envProps, nil)
				err := cl.Call(ctx, "POST", upPath, "application/zip", zs, &cres, batchHdrs)
				zipped = zs.finish(err)
				return err
			})
			if len(zipped) > 0 {
				haveBatch = true
				res = cres // the last landed chunk carries the lane's ack
			}
			if perr != nil {
				jr.add(zipped) // offline queue: a re-run replays it
				return fail(fmt.Sprintf("batch upload (chunk %d)", ci+1), perr)
			}
		}
	}
	if format != "json" {
		if haveBatch {
			spin.Stop("uploaded batch " + res.BatchID + "; large files via tus")
		} else {
			spin.Stop("large files via tus")
		}
	}

	// 3. Big files, one resumable upload each. Result JSONs first (see the
	// ORDERING note in tus.go — the residual big↔big promotion race is
	// accepted and documented there). One ref index for the whole round
	// (per-file scans re-walked the tree — review fix).
	sort.SliceStable(big, func(i, j int) bool {
		return strings.HasSuffix(big[i], ".json") && !strings.HasSuffix(big[j], ".json")
	})
	refIdx := scanAllResultRefs(root)

	// Liveness while the transfers run (review fix — the flagship case):
	// the small batch stamped activity once, but a single big transfer can
	// outlast the server's heartbeat timeout (default 15m); the staleness
	// finisher would finish the testrun underneath the upload and the
	// remaining attachments would land on a finished run (or 409 once
	// closed). The side heartbeater beats until the last transfer returns;
	// interval from tusHeartbeatInterval (env TESTORAMA_TUS_HEARTBEAT,
	// default 60s — watch/run reuse their --heartbeat flag instead).
	beat := func(bctx context.Context) {
		if err := cl.CallBytes(bctx, "POST",
			"/api/v1/projects/"+url.PathEscape(project)+
				"/testruns/"+url.PathEscape(lv.ID)+"/heartbeat",
			"", nil, nil, nil); err != nil {
			pg.event("warn", "message", "heartbeat failed: "+err.Error())
			return
		}
		pg.event("heartbeat", "at", time.Now().UnixMilli())
	}
	var upErr error
	whileHeartbeat(ctx, tusHeartbeatInterval(), beat, func() {
		for _, rel := range big {
			resultFile := ""
			if refs := refIdx[path.Base(rel)]; len(refs) == 1 {
				resultFile = refs[0] // explicit linkage; multiple refs: the server's scan links all
			}
			if uerr := lane.uploadFile(ctx, root, rel, resultFile); uerr != nil {
				// The journal keeps the upload location — re-running the same
				// command resumes from the server offset, not from zero.
				upErr = fmt.Errorf("file %s failed after retries (re-run to resume): %w", rel, uerr)
				return
			}
		}
	})
	if upErr != nil {
		// Exit-code parity with the batch lane (review fix): tusFail wraps
		// a known HTTP status in *apiError → exit 1; a plain transport
		// failure after the retry budget → exit 2 (server unreachable).
		return fail("tus", upErr)
	}

	// 4. Explicit finish (executor context rides like the agent lanes) —
	// also the lease session's close (openspec add-upload-lease).
	fbody, _ := json.Marshal(map[string]any{"executor": executorFromEnv()})
	var fin testRunView
	if ferr := Retry(ctx, 5, time.Second, func() error {
		return cl.CallBytes(ctx, "POST",
			"/api/v1/projects/"+url.PathEscape(project)+
				"/testruns/"+url.PathEscape(lv.ID)+"/finish",
			"application/json", fbody, &fin, nil)
	}); ferr != nil {
		return fail("finish", ferr)
	}
	lease.Close() // session closed: stop the keeper before the outcome line
	pg.event("finish", "testrunId", fin.ID, "lifecycle", fin.Lifecycle, "verdict", fin.Verdict)

	// 5. Output parity: batchResult shape carrying the post-finish view.
	out := batchResult{
		ProjectID: project, TestRunID: fin.ID, TestRunTitle: fin.Title,
		ExternalRef: fin.ExternalRef, Lifecycle: fin.Lifecycle, Verdict: fin.Verdict,
		Counts: fin.Counts, Created: status == http.StatusCreated,
	}
	if haveBatch {
		out.BatchID = res.BatchID
	}
	if format == "json" {
		_ = json.NewEncoder(os.Stdout).Encode(out)
		return nil
	}
	if ui.Styled() {
		ui.Contract("testrun %s (%s) %s/%s — %s", ui.Dim(out.TestRunID), out.ExternalRef,
			ui.Status(out.Lifecycle), ui.Status(out.Verdict), ui.CountsLine(CliCounts(out.Counts)))
	} else {
		ui.Contract("testrun %s (%s) %s/%s — %s", out.TestRunID, out.ExternalRef,
			out.Lifecycle, out.Verdict, out.Counts)
	}
	if haveBatch {
		if ui.Styled() {
			ui.Note(cli.LevelVerbose, "batch %s: %s", ui.Dim(out.BatchID), ui.CountsLine(CliCounts(out.Counts)))
		} else {
			ui.Note(cli.LevelVerbose, "batch %s: %s", out.BatchID, out.Counts)
		}
	}
	return nil
}

// existingFiles filters rels to files still present on disk (skipping
// vanished entries up front keeps the empty-batch skip semantics of the
// old buffered zip; the last-instant vanishing race is handled inside
// the stream writer, which skips per entry).
func existingFiles(root string, rels []string) []string {
	out := make([]string, 0, len(rels))
	for _, rel := range rels {
		if st, err := os.Stat(filepath.Join(root, filepath.FromSlash(rel))); err == nil && st.Mode().IsRegular() {
			out = append(out, rel)
		}
	}
	return out
}

// zipStream is a streaming zip of a selected file list (io.Pipe →
// chunked request body): memory use is O(1) in batch size, matching the
// batch lane's zipDirStream (review fix: the previous zipSelected
// buffered the whole batch in a bytes.Buffer). The writer goroutine
// applies the executor/report-url merge the batch lane applies: a
// pre-existing executor.json merged with --report-url, or a synthesized
// one when --report-url is set and none exists (the server stores
// reportUrl as the testrun's report.url property, link mode — spec 06).
// finish MUST be called after the request returns, success or failure.
type zipStream struct {
	pr     *io.PipeReader
	pw     *io.PipeWriter
	done   chan struct{}
	zipped []string // written only by the goroutine; safe after done closes
}

// zipSelectedStream starts the stream; the caller passes the *zipStream
// itself as the request body (it implements io.Reader).
func zipSelectedStream(ctx context.Context, root string, rels []string, reportURL string, envProps map[string]string, onRead func(int64)) *zipStream {
	sorted := append([]string(nil), rels...)
	sort.Strings(sorted)
	zs := &zipStream{done: make(chan struct{})}
	zs.pr, zs.pw = io.Pipe()
	go func() {
		defer close(zs.done)
		zw := zip.NewWriter(zs.pw)
		writeErr := func(err error) {
			_ = zw.Close()
			_ = zs.pw.CloseWithError(err)
		}
		sawExecutor := false
		sawEnvProps := false
		for _, rel := range sorted {
			if ctx.Err() != nil {
				writeErr(ctx.Err())
				return
			}
			if filepath.Base(rel) == "executor.json" && reportURL != "" {
				sawExecutor = true
				exec := map[string]any{}
				if raw, rerr := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel))); rerr == nil { //nolint:gosec // G304: the user's own results dir (root) joined with rel, a walked path under it (fix-lint-gosec, R-LG-4)
					_ = json.Unmarshal(raw, &exec)
				}
				exec["reportUrl"] = reportURL
				if _, ok := exec["type"]; !ok {
					exec["type"] = "testorama-publish"
				}
				if raw, merr := json.Marshal(exec); merr == nil {
					if w, cerr := zw.Create(rel); cerr == nil {
						_, _ = w.Write(raw)
						zs.zipped = append(zs.zipped, rel)
					}
				}
				continue
			}
			if filepath.Base(rel) == "environment.properties" && len(envProps) > 0 {
				sawEnvProps = true
				body, _ := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel))) //nolint:gosec // G304: the user's own results dir (root) joined with rel, a walked path under it (fix-lint-gosec, R-LG-4)
				if w, cerr := zw.Create(rel); cerr == nil {
					_, _ = w.Write(envPropsContent(body, envProps))
					zs.zipped = append(zs.zipped, rel)
				}
				continue
			}
			f, oerr := os.Open(filepath.Join(root, filepath.FromSlash(rel))) //nolint:gosec // G304: the user's own results dir (root) joined with rel, a walked path under it (fix-lint-gosec, R-LG-4)
			if oerr != nil {
				continue
			}
			info, serr := f.Stat()
			if serr != nil || !info.Mode().IsRegular() {
				_ = f.Close()
				continue
			}
			hdr, herr := zip.FileInfoHeader(info)
			if herr != nil {
				_ = f.Close()
				continue
			}
			hdr.Name = rel
			hdr.Method = zip.Deflate
			w, cerr := zw.CreateHeader(hdr)
			if cerr != nil {
				_ = f.Close()
				continue
			}
			_, copyErr := io.Copy(w, meterReader(f, onRead))
			_ = f.Close()
			if copyErr != nil {
				// Unlike the buffered form, a mid-entry copy failure cannot
				// be skipped: the entry is already half-written into the body.
				writeErr(copyErr)
				return
			}
			zs.zipped = append(zs.zipped, rel)
		}
		// Synthesize executor.json when --report-url is set but the results
		// dir carries none (same merge as the batch lane's zipDirStream).
		if reportURL != "" && !sawExecutor {
			exec, _ := json.Marshal(map[string]any{"type": "testorama-publish", "reportUrl": reportURL})
			if w, cerr := zw.Create("executor.json"); cerr == nil {
				_, _ = w.Write(exec)
			}
		}
		// Synthesize environment.properties for [cli] env-file entries
		// (same merge as the batch lane).
		if len(envProps) > 0 && !sawEnvProps {
			if w, cerr := zw.Create("environment.properties"); cerr == nil {
				_, _ = w.Write(envPropsContent(nil, envProps))
			}
		}
		if err := zw.Close(); err != nil {
			_ = zs.pw.CloseWithError(err)
			return
		}
		_ = zs.pw.Close()
	}()
	return zs
}

func (z *zipStream) Read(p []byte) (int, error) { return z.pr.Read(p) }

// finish reports the entry list that actually went in (vanished files
// skipped; the journal replays exactly those) and is safe to call after
// the request returns, success or failure: a non-nil reqErr unblocks the
// writer when the body was never consumed (e.g. connect refused before
// the first byte — the pipe would otherwise block the goroutine forever).
// Idempotent on an already-closed pipe.
func (z *zipStream) finish(reqErr error) []string {
	if reqErr != nil {
		_ = z.pw.CloseWithError(reqErr)
	}
	<-z.done
	return z.zipped
}

// --- run-level globals lane (add-run-artifacts) -------------------------
//
// `testo upload --global-stdout FILE --global-stderr FILE --global-error
// 'message'` and the `testo run` failure capture both land here: the
// artifacts POST to the run-artifacts route with the CLI provenance
// header (source=cli rows never collide with api/ingested lanes
// server-side), inline text read as a capped TAIL (the diagnostic end of
// a log is the useful end).

// runGlobalBodyCap is the client-side tail read (matches the server's
// inline body cap — RunArtifactBodyCap; importing ingest for one
// constant would drag the server package into the thin client).
const runGlobalBodyCap = 1 << 20

// globalArtifactInputs assembles the --global-* flags into artifact
// inputs (stdout/stderr read as capped tails; errors carry the message).
func globalArtifactInputs(stdout, stderr string, errs []string) ([]model.RunArtifactInput, error) {
	var out []model.RunArtifactInput
	if stdout != "" {
		b, err := readTailBytes(stdout, runGlobalBodyCap)
		if err != nil {
			return nil, fmt.Errorf("--global-stdout: %w", err)
		}
		out = append(out, model.RunArtifactInput{Kind: model.RunArtifactStdout, Content: string(b)})
	}
	if stderr != "" {
		b, err := readTailBytes(stderr, runGlobalBodyCap)
		if err != nil {
			return nil, fmt.Errorf("--global-stderr: %w", err)
		}
		out = append(out, model.RunArtifactInput{Kind: model.RunArtifactStderr, Content: string(b)})
	}
	for _, msg := range errs {
		if strings.TrimSpace(msg) == "" {
			return nil, errors.New("--global-error needs a non-empty message")
		}
		out = append(out, model.RunArtifactInput{Kind: model.RunArtifactError, Message: msg})
	}
	return out, nil
}

// readTailBytes reads the LAST cap bytes of path (the whole file when
// smaller) — a CI stdout can be huge; the diagnostic tail is the part
// the run's globals fold wants.
func readTailBytes(path string, cap int64) ([]byte, error) {
	f, err := os.Open(path) //nolint:gosec // G304: the user's own path: --global-stdout or --global-stderr of testo run (fix-lint-gosec, R-LG-4)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if info.Size() > cap {
		if _, err := f.Seek(info.Size()-cap, io.SeekStart); err != nil {
			return nil, err
		}
	}
	return io.ReadAll(io.LimitReader(f, cap))
}

// postRunGlobals registers one artifact per input on the run (idempotent
// per kind+name server-side; the CLI provenance header keeps the cli
// lane's rows distinct).
func postRunGlobals(ctx context.Context, cl *client, project, runID string, inputs []model.RunArtifactInput) error {
	for _, in := range inputs {
		if err := Retry(ctx, 3, time.Second, func() error {
			return postOneRunGlobal(ctx, cl, project, runID, in)
		}); err != nil {
			return err
		}
	}
	return nil
}

// postOneRunGlobal POSTs one run artifact (the JSON lane; stdout/stderr/
// error are all inline text kinds).
func postOneRunGlobal(ctx context.Context, cl *client, project, runID string, in model.RunArtifactInput) error {
	body, err := json.Marshal(map[string]any{
		"kind": string(in.Kind), "name": in.Name, "content": in.Content, "message": in.Message,
	})
	if err != nil {
		return err
	}
	var out json.RawMessage
	return cl.CallBytes(ctx, "POST",
		"/api/v1/projects/"+url.PathEscape(project)+"/testruns/"+url.PathEscape(runID)+"/artifacts",
		"application/json", body, &out,
		map[string]string{"X-Testrun-Artifact-Source": "cli"})
}

// finishRunQuiet finishes a run idempotently (409 on closed/finished is
// completion, not failure — the standalone globals lane's closer).
func finishRunQuiet(ctx context.Context, cl *client, project, runID string) error {
	return Retry(ctx, 3, time.Second, func() error {
		err := cl.CallBytes(ctx, "POST",
			"/api/v1/projects/"+url.PathEscape(project)+"/testruns/"+url.PathEscape(runID)+"/finish",
			"application/json", []byte(`{}`), &struct{}{}, nil)
		var ae *apiError
		if errors.As(err, &ae) && ae.Status == http.StatusConflict {
			return nil
		}
		return err
	})
}
