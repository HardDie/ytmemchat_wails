//go:build nomain

package configuration

// openFolder is a no-op in unit tests.
func openFolder(string) error { return nil }
