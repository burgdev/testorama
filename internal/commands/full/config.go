// config export / import (spec 09): export writes the EFFECTIVE config in
// the git-friendly schema (secrets never in output; DB overrides excluded
// unless --effective); import validates, refuses secrets, reports a diff
// and merges into the config dir. Both audit-logged when the DB is up.
package full

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/spf13/pflag"

	"github.com/burgdev/testorama/internal/auth"
	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/db"
	dbqueries "github.com/burgdev/testorama/internal/db/queries"

	"github.com/burgdev/testorama/internal/commands"
)

func Config(args []string) error {
	if commands.WantsHelp(args) { // `config -h` joins the help law: usage, exit 0
		fmt.Println("usage: testorama config export [--effective] [--format yaml] | testorama config import <file>")
		fmt.Println("  export   write the effective configuration (yaml | toml | json | env)")
		fmt.Println("  import   validate + merge a config file into the config dir")
		return nil
	}
	if len(args) == 0 {
		return commands.UsageErr("usage: testorama config export [--effective] | config import <file>")
	}
	switch args[0] {
	case "export":
		return configExportCmd(args[1:])
	case "import":
		return configImportCmd(args[1:])
	default:
		return commands.UsageErr("unknown config subcommand %q (export | import)", args[0])
	}
}

func configExportCmd(args []string) error {
	fs := pflag.NewFlagSet("config export", pflag.ContinueOnError)
	commands.RegisterVerbosityFlags(fs)
	effective := fs.BoolP("effective", "e", false, "include DB runtime overrides (marked '# overridden:db')")
	format := fs.String("format", "yaml", "output format: yaml (config dir) | toml (config file) | json | env (shell exports)")
	fs.Usage = commands.SubUsage(fs, "testorama config export [--effective] [--format yaml] [flags]",
		"testorama config export --effective --format toml")
	if commands.WantsHelp(args) {
		fs.Usage()
		return nil
	}
	if err := fs.Parse(args); err != nil {
		return commands.UsageError{Err: err}
	}
	cfg, err := config.FromEnv()
	if err != nil {
		return err
	}
	mgr, err := config.NewManager(cfg, cfg.ConfigDir, nil)
	if err != nil {
		return err
	}
	if *effective {
		// DB overrides complete the chain for the effective view.
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if d, derr := db.Open(ctx, mgr.Effective().DBURL); derr == nil {
			defer d.Close()
			_ = mgr.SetOverrides(config.NewSettings(d, nil))
		}
	}
	// toml/json/env render the file schema (add-config-file); yaml stays
	// the config-dir schema (spec 09 export/import round-trip).
	var out []byte
	switch *format {
	case "yaml":
		out = config.ExportYAML(mgr.Current(), *effective)
	case "toml":
		out = config.ExportTOML(mgr.Effective())
	case "json":
		out = config.ExportJSON(mgr.Effective())
	case "env":
		out = config.ExportEnv(mgr.Effective())
	default:
		return commands.UsageErr("unknown --format %q (yaml | toml | json | env)", *format)
	}
	// A lost stdout (a full disk or a device that refuses the write:
	// ENOSPC, EIO; a closed pipe on fd 1 ends the process by SIGPIPE
	// before the write returns) is the export's failure, not a silent
	// exit 0 having printed nothing (fix-lint-gosec, R-LG-2).
	if _, err := os.Stdout.Write(out); err != nil {
		return fmt.Errorf("config export: write to stdout: %w", err)
	}
	return nil
}

func configImportCmd(args []string) error {
	if commands.WantsHelp(args) {
		fmt.Println("usage: testorama config import <file>")
		return nil
	}
	if len(args) != 1 {
		return commands.UsageErr("usage: testorama config import <file>")
	}
	raw, err := os.ReadFile(args[0])
	if err != nil {
		return err
	}
	cfg, err := config.FromEnv()
	if err != nil {
		return err
	}
	mgr, err := config.NewManager(cfg, cfg.ConfigDir, nil)
	if err != nil {
		return err
	}
	diff, err := config.ImportFile(cfg.ConfigDir, raw, mgr.Current())
	if err != nil {
		return fmt.Errorf("config import: %w", err)
	}
	if len(diff) == 0 {
		fmt.Println("config import: no effective changes")
	} else {
		fmt.Println("config import: changes for the next reload/restart:")
		for _, line := range diff {
			fmt.Println("  " + line)
		}
	}
	// Best-effort audit row (the DB may be down; import is still valid).
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if d, derr := db.Open(ctx, mgr.Effective().DBURL); derr == nil {
		defer d.Close()
		w := auth.NewAuditWriter(dbqueries.NewRebind(d.Write, d.Rebind))
		w.Record(ctx, auth.AuditEntry{Actor: "admin", Action: auth.AuditConfigImport,
			Target: args[0], After: map[string]any{"diff": diff}})
	}
	return nil
}
