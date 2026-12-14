package full

// migrate.go — `admin migrate`: apply embedded migrations to the
// configured database (moved from cmd/testorama/main.go with
// add-thin-client; the thin client has no database surface).
import (
	"context"
	"os"
	"time"

	"github.com/burgdev/testorama/internal/cli"
	"github.com/burgdev/testorama/internal/commands"
	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/db"
)

func MigrateCmd(args []string) error {
	if commands.WantsHelp(args) { // `admin migrate -h`: help is success, not "takes no arguments"
		return GroupHelpCmd(adminGroupSpec)
	}
	if len(args) > 0 {
		return commands.UsageErr("migrate takes no arguments")
	}
	cfg, err := config.FromEnv()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	d, err := db.Open(ctx, cfg.DBURL)
	if err != nil {
		return err
	}
	defer d.Close()
	if err := d.Migrate(ctx); err != nil {
		return err
	}
	// One greppable status line (task 1.x polish); silent no more, still
	// script-safe: nothing parses migrate output today.
	cli.New(os.Stdout).Meta("migrate: migrations applied (db=%s)", dbScheme(cfg.DBURL))
	return nil
}

func dbScheme(raw string) string {
	for i := 0; i < len(raw); i++ {
		if raw[i] == ':' && i+2 < len(raw) && raw[i+1] == '/' && raw[i+2] == '/' {
			return raw[:i]
		}
	}
	return raw
}
