package main

import (
	"os"

	"github.com/spf13/pflag"

	"github.com/burgdev/testorama/internal/server"
)

// openapiCmd prints the OpenAPI 3 document for the current v1 surface,
// generated from the server's route table (spec 10). `just openapi`
// redirects it into api/openapi-v1.json.
func openapiCmd(args []string) error {
	fs := pflag.NewFlagSet("admin openapi", pflag.ContinueOnError)
	fs.Usage = subUsage(fs, "testorama admin openapi [flags]",
		"testorama admin openapi > openapi-v1.json")
	if wantsHelp(args) {
		fs.Usage()
		return nil
	}
	if err := fs.Parse(args); err != nil {
		return usageError{err}
	}
	if fs.NArg() > 0 {
		return usageErr("openapi takes no arguments (redirect stdout to write a file)")
	}
	doc, err := server.OpenAPIv1()
	if err != nil {
		return err
	}
	_, err = os.Stdout.Write(append(doc, '\n'))
	return err
}
