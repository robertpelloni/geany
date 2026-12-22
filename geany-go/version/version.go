// Package version is the single Go-side source of the release version.
// The canonical version lives in VERSION.md at the repository root;
// AppVersion must match it exactly, and version_test.go enforces that
// so the two can never drift apart silently again.
package version

// AppVersion is the current release version, mirroring VERSION.md.
const AppVersion = "1.0.0-alpha.32"
