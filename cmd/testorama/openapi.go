package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/burgdev/testorama/internal/server"
)

// openapiCmd prints the OpenAPI 3 document for the current v1 surface,
// generated from the server's route table (spec 10). `just openapi`
// redirects it into api/openapi-v1.json.
func openapiCmd(args []string) error {
	fs := flag.NewFlagSet("openapi", flag.ContinueOnError)
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("openapi takes no arguments (redirect stdout to write a file)")
	}
	doc, err := server.OpenAPIv1()
	if err != nil {
		return err
	}
	_, err = os.Stdout.Write(append(doc, '\n'))
	return err
}
