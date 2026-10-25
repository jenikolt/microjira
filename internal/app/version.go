package app

import "fmt"

// CheckBuildVersion reports whether the embedded SPA was built from the same
// version as the binary (A-16). The SPA stamp is `web/dist/version.txt`, the
// binary version is `-X main.version`; `task build` and `task build:linux` pass
// one VERSION to both. A stale `web/dist` would make the new-version banner of
// 031 permanent, so serve refuses to start instead. An empty spaVersion means
// the embedded SPA has no stamp.
func CheckBuildVersion(binaryVersion, spaVersion string) error {
	switch {
	case spaVersion == "":
		return fmt.Errorf("the embedded SPA has no build stamp: run go tool task build")
	case spaVersion != binaryVersion:
		return fmt.Errorf("embedded SPA version %q does not match binary version %q: run go tool task build", spaVersion, binaryVersion)
	default:
		return nil
	}
}
