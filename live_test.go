package blockfrost_test

import (
	"os"
	"testing"
)

// requireProjectID skips a test that calls the live Blockfrost API when no
// project ID for it is configured.
func requireProjectID(t *testing.T, env string) {
	t.Helper()
	if os.Getenv(env) == "" {
		t.Skipf("%s is not set; this test calls the live Blockfrost API", env)
	}
}
