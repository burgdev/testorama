// server.go — assembling the `testo mcp` server: one mark3labs/mcp-go
// server over stdio (JSON-RPC on stdin/stdout — NOTHING else may write to
// stdout; all logging goes to stderr via slog, which cmd/testorama's
// setupLogging installs before dispatch). Tools + the failure-analysis
// prompt register against one apiclient built from the same connection
// surface the CLI family uses (flags > TESTORAMA_* env).
package mcp

import (
	"log/slog"
	"os"
	"time"

	"github.com/burgdev/testorama/internal/apiclient"
	"github.com/burgdev/testorama/internal/version"
	"github.com/mark3labs/mcp-go/server"
)

// DefaultAPIURL is where the server listens by default (loopback). A
// serve run without --addr picks a free port and prints the real URL in
// its boot banner — point TESTORAMA_API_URL at that (see
// docs/developers/mcp/).
const DefaultAPIURL = "http://127.0.0.1:8080"

// Config is the MCP server's whole connection surface.
type Config struct {
	APIURL  string        // server origin
	APIKey  string        // Bearer token (empty in auth mode none)
	Project string        // default project (tools may override per call)
	Timeout time.Duration // per-request HTTP timeout
}

// FromEnv resolves Config from the TESTORAMA_* environment — the variables
// the CLI family already honors, so an agent process configured once works
// for both. TESTORAMA_API_KEY may stay empty for a none-mode (loopback)
// server; every tool call then travels unauthenticated.
func FromEnv() Config {
	url := os.Getenv("TESTORAMA_API_URL")
	if url == "" {
		url = DefaultAPIURL
	}
	return Config{
		APIURL:  url,
		APIKey:  os.Getenv("TESTORAMA_API_KEY"),
		Project: os.Getenv("TESTORAMA_PROJECT"),
		Timeout: 30 * time.Second,
	}
}

// New builds the assembled MCP server: capabilities (tools + prompts),
// every tool from the inventory, the failure-analysis prompt. The returned
// server is ready for server.ServeStdio.
func New(cfg Config) *server.MCPServer {
	e := &env{
		cl:          apiclient.New(cfg.APIURL, cfg.APIKey, cfg.Timeout),
		project:     cfg.Project,
		scanTimeout: cfg.Timeout,
	}
	s := assemble(e)
	slog.Info("mcp server ready",
		"api_url", cfg.APIURL,
		"project", cfg.Project,
		"auth", authMode(cfg.APIKey),
		"tools", len(ToolInventory),
		"prompts", 1, // failure-analysis
	)
	return s
}

// assemble registers capabilities, tools and the prompt against one env —
// the transport-agnostic core BOTH transports share (add-mcp-remote):
// stdio pins the env's client at process start; the hosted endpoint
// resolves the caller per request. Protocol framing (stdio lines vs
// Streamable HTTP) stays entirely with the transport wrappers.
func assemble(e *env) *server.MCPServer {
	s := server.NewMCPServer(
		"testorama",
		version.String(),
		server.WithToolCapabilities(false), // listChanged: the inventory is static per build
		server.WithPromptCapabilities(false),
		server.WithRecovery(),
	)
	registerTools(s, e)
	registerFailureAnalysisPrompt(s, e)
	return s
}

func authMode(key string) string {
	if key != "" {
		return "api-key"
	}
	return "none/anonymous"
}

// ToolInventory is the ordered tool surface (docs + tests pin against this
// list; keep in sync with registerTools).
var ToolInventory = []string{
	"list_testruns",
	"get_testrun",
	"get_test_results",
	"get_case_history",
	"search_failures",
	"get_defects",
	"mute_case",
	"unmute_case",
	"confirm_suggestion",
	"dismiss_suggestion",
	"get_report_data",
	"get_metric_series",
	// add-custom-patterns task 10: the defect tools gain pattern
	// list/create (the openspec/specs/mcp surface).
	"list_custom_patterns",
	"create_custom_pattern",
}

// PromptInventory is the prompt surface.
var PromptInventory = []string{"failure-analysis"}
