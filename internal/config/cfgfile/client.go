package cfgfile

// client.go — the [cli] settings reader (changes add-config-ux +
// add-run-autodiscovery): the client-side half of testorama.toml.
// Lives in the light file-layer package (openspec add-thin-client) so
// the thin testo-client binary loads [cli] settings without linking
// the server config closure. The
// run/watch/upload family resolves its connection flags through this
// layer — flag > env > [cli] — so a repository can commit its baseline
// (project, api_url, discovery_root, env_file) next to the tests and CI
// runs shrink to `testo run -a URL -- <cmd>`.
//
// Discovery is the SAME search the server uses (both file names, both
// spellings, --config pinning) and the file is loaded with the same
// strict validation — a typo'd [cli] key fails the client command at
// startup with file:line, exactly like it would fail serve.

// ClientSettings is the resolved [cli] section. Zero values mean
// "unset" — the caller falls through to the next precedence layer.
type ClientSettings struct {
	// Project is the default project id (flag/env still win).
	Project string
	// APIURL is the default server base URL (flag/env still win).
	APIURL string
	// DiscoveryRoot is the results-dir discovery root for `testo run`
	// without -d; "" means the working directory. Relative paths are
	// resolved by the caller (it owns the working directory).
	DiscoveryRoot string
	// EnvFile is a KEY=VALUE properties file whose entries ride the
	// testrun as properties and expand {KEY} refs in ref/title templates.
	EnvFile string
	// Source names the config file the values came from ("" = no file
	// discovered — every field is empty).
	Source string
	// Warnings carries discovery warnings (duplicate dotfile etc.); the
	// caller surfaces them (they are loud, not fatal).
	Warnings []string
}

// HasAny reports whether any [cli] knob is set (drives the "settings
// apply" notice).
func (cs *ClientSettings) HasAny() bool {
	return cs != nil && (cs.Project != "" || cs.APIURL != "" ||
		cs.DiscoveryRoot != "" || cs.EnvFile != "")
}

// LoadClientSettings resolves the [cli] section from the discovered
// config file (both spellings; --config pinning via SetExplicitConfigFile
// applies, main.go sets it before dispatch). No file anywhere → an empty
// settings value (zero-config is valid). A file that fails strict
// validation is an error — same contract as serve.
func LoadClientSettings() (*ClientSettings, error) {
	path, _, warnings, err := Discover()
	if err != nil {
		return nil, err
	}
	cs := &ClientSettings{Warnings: warnings}
	if path == "" {
		return cs, nil
	}
	root, err := Load(path)
	if err != nil {
		return nil, err
	}
	cs.Source = path
	if cli := root.CLI; cli != nil {
		cs.Project = deref(cli.Project)
		cs.APIURL = deref(cli.APIURL)
		cs.DiscoveryRoot = deref(cli.DiscoveryRoot)
		cs.EnvFile = deref(cli.EnvFile)
	}
	return cs, nil
}
