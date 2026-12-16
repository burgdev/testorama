package full

import (
	"context"
	"os"

	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/healthcheck"
)

// Healthcheck is the container HEALTHCHECK's client half (openspec
// fix-image-hardening-2026-12-16): the shell-less server image has no
// curl, so the binary dials its own /healthz listener. The address is
// the one serve binds, resolved through the same layers
// (testorama.toml, TESTORAMA_ADDR, the config default), so the check and
// the server cannot disagree about the port; `serve --addr` is the one
// spelling invisible here — its value is repeated as `healthcheck
// --addr`. The listener's TLS posture follows the config the same way.
// Exit 0 on 200, 1 otherwise, 2 on a usage error (the shared command).
func Healthcheck(args []string) error {
	cfg, err := config.FromEnv()
	if err != nil {
		return err
	}
	return healthcheck.Command(context.Background(), "testorama", args, healthcheck.Target{
		Addr: cfg.Addr,
		TLS:  cfg.TLSCertFile != "" && cfg.TLSKeyFile != "",
	}, os.Stdout, os.Stderr)
}
