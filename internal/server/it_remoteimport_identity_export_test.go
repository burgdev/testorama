package server

// it_remoteimport_identity_export_test.go — test-only exports for the
// identity lane's tests (package server_test links the server package;
// the UP-ref mint and URL normalization are unexported by design, and the
// tests must pin the EXACT functions, not a reimplementation).

// AssignedImportRefForTest exposes assignedImportRef to server_test.
func AssignedImportRefForTest(rawURL string) string { return assignedImportRef(rawURL) }

// NormalizeImportURLForTest exposes normalizeImportURL to server_test.
func NormalizeImportURLForTest(rawURL string) string { return normalizeImportURL(rawURL) }
