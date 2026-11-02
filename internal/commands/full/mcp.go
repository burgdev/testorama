// mcp — the `testo mcp` subcommand (openspec add-mcp-server): runs the
// stdio MCP server that exposes Testorama's query/triage/report/metrics
// surfaces to LLM agents as typed tools. The connection surface mirrors the
// CLI family (--api-url/--api-key/--project with TESTORAMA_* fallbacks);
// auth is the server's own scope model — the key travels as a Bearer token
// and the API enforces per call (a viewer key queries but cannot mute).
//
// PROTOCOL DISCIPLINE: stdout is JSON-RPC only (the client owns it); every
// log line goes to stderr through the slog setup main() installed. Run by
// an MCP client (Claude Desktop, …) as a subprocess — see
// docs/how-to/mcp.md for client configuration.
package full

import (
	"log/slog"
	"os"
	"time"

	mcpserver "github.com/burgdev/testorama/internal/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/spf13/pflag"

	"github.com/burgdev/testorama/internal/commands"
)

func MCP(args []string) error {
	fs := pflag.NewFlagSet("testo mcp", pflag.ContinueOnError)
	apiURL := fs.StringP("api-url", "a", firstNonEmptyStr(os.Getenv("TESTORAMA_API_URL"), mcpserver.DefaultAPIURL),
		"server base URL (env TESTORAMA_API_URL; default "+mcpserver.DefaultAPIURL+")")
	apiKey := fs.StringP("api-key", "k", os.Getenv("TESTORAMA_API_KEY"),
		"API key (env TESTORAMA_API_KEY); unset for auth mode none")
	project := fs.StringP("project", "p", os.Getenv("TESTORAMA_PROJECT"),
		"default project id (env TESTORAMA_PROJECT); tools accept a per-call project argument")
	timeout := fs.Duration("timeout", 30*time.Second, "per-request HTTP timeout")
	fs.Usage = commands.SubUsage(fs, "testo mcp [flags]",
		"testo mcp --api-url http://127.0.0.1:8080 --project demo",
		"TESTORAMA_API_KEY=tor_… testo mcp")
	if err := fs.Parse(args); err != nil {
		return commands.UsageError{Err: err}
	}
	if fs.NArg() > 0 {
		return commands.UsageErr("testo mcp: takes no positional arguments (it reads JSON-RPC on stdin)")
	}

	// A human running `testo mcp` in a terminal would sit in front of a
	// silent process: one stderr line explaining how to talk to it.
	if fi, err := os.Stdin.Stat(); err == nil && fi.Mode()&os.ModeCharDevice != 0 {
		slog.Info("stdio MCP server — speak JSON-RPC on stdin (an MCP client spawns this); config: docs/how-to/mcp.md")
	}

	s := mcpserver.New(mcpserver.Config{
		APIURL:  *apiURL,
		APIKey:  *apiKey,
		Project: *project,
		Timeout: *timeout,
	})
	// Clean stdin EOF (the client closed the pipe) returns nil.
	return server.ServeStdio(s)
}

// firstNonEmptyStr returns the first non-empty argument ("" when all are).
func firstNonEmptyStr(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}
