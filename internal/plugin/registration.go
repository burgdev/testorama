package plugin

// registration.go — manifest-directory validation for API registrations
// (openspec: add-plugin-system, slice 2b). The HTTP registration surface
// accepts an optional manifest dir; this is the gate that keeps the API
// inside the operator-owned plugin directory (the D-S1.6 supply-chain
// posture): manifest loads, the api range contains the host API (the
// load-time gate's exact check), and the entrypoint passes the
// symlink-refusal + digest-pin gate. The host's own Load/Start remain the
// only paths that ever spawn a process.

// ValidateRegistrationDir validates one plugin directory for registration
// via the admin API. digestPin is the plugins.yaml pin when the config
// carries one ("" = unpinned). It never starts anything.
func ValidateRegistrationDir(dir string, digestPin string) (Manifest, error) {
	m, err := LoadManifest(dir)
	if err != nil {
		return Manifest{}, err
	}
	rng, err := parseSemRange(m.API)
	if err != nil {
		return Manifest{}, err
	}
	hostAPI, _ := parseSemver(PluginAPI)
	if !rng.matches(hostAPI) {
		return m, &IncompatibleError{
			PluginID: m.ID, PluginName: m.Name, PluginVersion: m.Version,
			PluginRange: rng.String(), HostAPI: PluginAPI, HostRange: PluginAPIRange,
		}
	}
	if err := checkEntrypoint(m, digestPin); err != nil {
		return m, err
	}
	return m, nil
}
