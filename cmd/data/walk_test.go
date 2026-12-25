package data

import (
	"testing"

	"github.com/abc-cluster/abc-cluster-cli/internal/config"
)

// The group is found the way `abc pipeline run` finds it, so that the area
// reported on is the one the runs write to.
func TestUserPrefix(t *testing.T) {
	member := config.Context{Namespace: "su-lab", Auth: &config.ContextAuth{Whoami: "su-lab:solar_civet"}}
	if got, err := UserPrefix(member); err != nil || got != "s3://su-lab/user/solar-civet/" {
		t.Errorf("member: %q, %v", got, err)
	}
	for _, ns := range []string{"", "default"} {
		if got, err := UserPrefix(config.Context{Namespace: ns}); err == nil {
			t.Errorf("namespace %q: got %q, want an error", ns, got)
		}
	}
}
