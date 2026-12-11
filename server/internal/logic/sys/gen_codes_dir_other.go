//go:build !windows && !linux && !darwin

package sys

// Preserve directories on platforms without a supported persistent identity.
func outputDirIdentity(string) (string, error) { return "", nil }
