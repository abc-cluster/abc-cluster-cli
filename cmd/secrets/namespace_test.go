package secrets

import (
	"testing"

	"github.com/abc-cluster/abc-cluster-cli/internal/config"
	"github.com/spf13/cobra"
)

// Secrets must be stored where jobs look for them: jobs take their namespace
// from Context.NomadNamespace.
func TestNomadSecretsNamespace(t *testing.T) {
	group := config.Context{}
	group.Admin.Services.Nomad = &config.NomadService{Namespace: "su-test-group"}
	legacy := config.Context{Admin: config.Admin{ABCNodes: &config.AdminABCNodes{NomadNamespace: "su-legacy"}}}

	for name, tc := range map[string]struct {
		ctx        config.Context
		flag, want string
	}{
		"group":    {group, "", "su-test-group"},
		"flag":     {group, "other", "other"},
		"legacy":   {legacy, "", "su-legacy"},
		"no group": {config.Context{}, "", "default"},
	} {
		cmd := &cobra.Command{}
		cmd.Flags().String("namespace", tc.flag, "")
		cfg := &config.Config{ActiveContext: "c", Contexts: map[string]config.Context{"c": tc.ctx}}
		if got := nomadSecretsNamespace(cmd, cfg); got != tc.want {
			t.Errorf("%s: %q, want %q", name, got, tc.want)
		}
	}
}
