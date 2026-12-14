// report.go — `dev report <runref>`: resolve an uploaded testrun's
// clickable links from its external ref. Two sources, cheapest first:
//
//  1. the devtool's own state (.demo/dev-examples.jsonl — every run the
//     native examples loop completed; offline, exact)
//  2. the live server's list API across the gallery projects
//     (filter=external_ref=="REF"; the demo server needs no key —
//     TESTORAMA_API_KEY rides as Bearer when set)
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
)

// reportProjects is the search order for the API lookup.
var reportProjects = []string{"examples-huge", "examples-large", "demo"}

// foundReport is one resolved testrun.
type foundReport struct {
	Project string
	ID      string
	Title   string
}

// runReport is the `dev report` command.
func runReport(ctx context.Context, args []string) error {
	var opts commonOpts
	fs := newFlagSet("dev report")
	rest, err := parseCommon(fs, "report", args, &opts)
	if err != nil {
		return err
	}
	if len(rest) != 1 {
		return usageErrf("report: exactly one <runref> required (e.g. dev report large-42-20261122090000-r1)")
	}
	ref := rest[0]
	if err := requireRepoRoot(); err != nil {
		return err
	}

	links := func(f foundReport) []string {
		base := demoBase()
		return []string{reportURL(base, f.ID), testrunURL(base, f.ID)}
	}

	// Source 1: the state file.
	if f, ok := reportFromState(ref); ok {
		return emitReport(opts, ref, f, links(f))
	}

	// Source 2: the live API.
	f, err := reportFromAPI(ctx, ref)
	if err != nil {
		return err
	}
	if f.ID == "" {
		return fmt.Errorf("report: no testrun with ref %q (checked %s + the live server's %s)",
			ref, stateFile, strings.Join(reportProjects, ", "))
	}
	return emitReport(opts, ref, f, links(f))
}

// reportFromState scans the persisted run records.
func reportFromState(ref string) (foundReport, bool) {
	data, err := os.ReadFile(stateFile)
	if err != nil {
		return foundReport{}, false
	}
	for _, ln := range strings.Split(string(data), "\n") {
		ln = strings.TrimSpace(ln)
		if ln == "" {
			continue
		}
		var st runState
		if err := json.Unmarshal([]byte(ln), &st); err != nil {
			continue
		}
		if st.Ref == ref && st.TestRunID != "" {
			proj := st.Project
			if proj == "" {
				proj = st.Shape // older state lines predate the project field
			}
			return foundReport{Project: proj, ID: st.TestRunID, Title: ""}, true
		}
	}
	return foundReport{}, false
}

// reportFromAPI queries the list endpoint per gallery project.
func reportFromAPI(ctx context.Context, ref string) (foundReport, error) {
	base := demoBase()
	filter := fmt.Sprintf("external_ref==%q", ref)
	for _, p := range reportProjects {
		u := fmt.Sprintf("%s/api/v1/projects/%s/testruns?filter=%s&limit=5",
			base, url.PathEscape(p), url.QueryEscape(filter))
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
		if err != nil {
			return foundReport{}, err
		}
		if key := os.Getenv("TESTORAMA_API_KEY"); key != "" {
			req.Header.Set("Authorization", "Bearer "+key)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			continue // server down: try the next project, miss honestly
		}
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		_ = resp.Body.Close() // a read-side close: the body was read up to the 1 MiB limit and its rest has no reader; the close only releases the connection (fix-lint-gosec, R-LG-2)
		if resp.StatusCode != http.StatusOK {
			continue
		}
		var list struct {
			Data []struct {
				ID    string `json:"id"`
				Title string `json:"title"`
			} `json:"data"`
		}
		if err := json.Unmarshal(body, &list); err != nil {
			continue
		}
		if len(list.Data) > 0 {
			return foundReport{Project: p, ID: list.Data[0].ID, Title: list.Data[0].Title}, nil
		}
	}
	return foundReport{}, nil
}

// emitReport prints (or JSONs) the resolved links.
func emitReport(opts commonOpts, ref string, f foundReport, links []string) error {
	if opts.JSON {
		return emitJSON(Result{OK: true, Command: "dev report " + ref, Ref: ref,
			TestRunID: f.ID, Title: f.Title, Links: links})
	}
	fmt.Printf("report: %s\n", ref)
	if f.Project != "" {
		fmt.Printf("  project  %s\n", f.Project)
	}
	fmt.Printf("  testrun  %s\n", displayID(f.ID))
	if f.Title != "" {
		fmt.Printf("  title    %s\n", f.Title)
	}
	fmt.Printf("  viewer   %s\n", links[0])
	fmt.Printf("  page     %s\n", links[1])
	return nil
}
