package full

import (
	"os"

	"github.com/spf13/pflag"

	"github.com/burgdev/testorama/internal/server"

	"github.com/burgdev/testorama/internal/commands"
)

// openapiCmd prints the OpenAPI 3 document for the current v1 surface,
// generated from the server's route table (spec 10). `just openapi`
// redirects it into api/openapi-v1.json.
func openapiCmd(args []string) error {
	fs := pflag.NewFlagSet("admin openapi", pflag.ContinueOnError)
	commands.RegisterVerbosityFlags(fs)
	fs.Usage = commands.SubUsage(fs, "testorama admin openapi [flags]",
		"testorama admin openapi > openapi-v1.json")
	if commands.WantsHelp(args) {
		fs.Usage()
		return nil
	}
	if err := fs.Parse(args); err != nil {
		return commands.UsageError{Err: err}
	}
	if fs.NArg() > 0 {
		return commands.UsageErr("openapi takes no arguments (redirect stdout to write a file)")
	}
	doc, err := server.OpenAPIv1()
	if err != nil {
		return err
	}
	_, err = os.Stdout.Write(append(doc, '\n'))
	return err
}
