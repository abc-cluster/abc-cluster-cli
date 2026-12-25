package module_test

import (
	"os"
	"testing"
)

// TestMain gives the tests their own home directory. Submitting a job records it
// in ~/.abc/db/local.db, which must not be the developer's.
func TestMain(m *testing.M) {
	home, err := os.MkdirTemp("", "abc-test-home-")
	if err != nil {
		panic(err)
	}
	os.Setenv("HOME", home)
	code := m.Run()
	os.RemoveAll(home)
	os.Exit(code)
}
