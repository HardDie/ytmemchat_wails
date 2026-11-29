//go:build nomain

package home

// openFolder is a no-op in unit tests.
func openFolder(string) error { return nil }
