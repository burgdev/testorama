// export_test.go — the bridge between this package's two test packages
// (fix-server-battery-bound R-B3, design 5a): the env boot wrapper and its
// counts live in package server (env_boot_test.go), where the twelve
// in-package roots reach them unexported; the bridge hands them to package
// server_test, whose newEnv and twenty roots call them. A test file of
// package server: no production file is touched.
package server

var (
	// OpenEnvDB opens a test environment's SQLite database: a copy of the
	// template on a path that does not exist, the file as it is on one
	// that does (env_boot_test.go).
	OpenEnvDB = openEnvDB
	// EnvBootCounts answers the boots through the wrapper and those that
	// found no schema.
	EnvBootCounts = envBootCounts
	// EnvBootReport is the counts' log line.
	EnvBootReport = envBootReport
	// EnvBootCheck is TestMain's post-run check: an error when a boot
	// through the wrapper found no schema outside the opt-out.
	EnvBootCheck = envBootCheck
	// ShellSkipCheck is TestMain's post-run check for the shell-reading
	// tests (openspec fix-server-red-set-2, R2;
	// it_security_usercontent_test.go, skipWithoutBundle): an error when
	// the bundle is embedded and one skipped for want of it.
	ShellSkipCheck = shellSkipCheck
	// ShellSkipReport is the clause the counts' line carries for those
	// skips when the bundle is absent (empty when it is embedded).
	ShellSkipReport = shellSkipReport
)
