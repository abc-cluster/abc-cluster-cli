package accounting

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNetworkRates(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	t.Setenv("ABC_CLI_CONFIG_FILE", path)
	load := func() CostRates {
		t.Helper()
		l, err := LoadLayer1("c")
		if err != nil {
			t.Fatal(err)
		}
		card, err := Resolve(ZADefaults(), l, FlagOverrides{})
		if err != nil {
			t.Fatal(err)
		}
		return card.Cost
	}
	write := func(cost string) {
		t.Helper()
		if err := os.WriteFile(path, []byte("version: \"1\"\nactive_context: c\ncontexts:\n  c:\n    endpoint: x\n"+cost), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	write("")
	if c := load(); c.NetworkSiteGb.IsSet() || c.NetworkLinkGb.IsSet() || c.NetworkCloudOutGb.IsSet() {
		t.Error("a network rate is set out of the box")
	}
	if _, ok := load().DownloadPerGb(); ok {
		t.Error("a download has a price without a link rate")
	}

	if err := SetContextBlock("accounting", "c", map[string]string{KeyCostNetworkLinkGb: "0", KeyCostNetworkSiteGb: "0.05"}, nil); err != nil {
		t.Fatal(err)
	}
	c := load()
	if rate, ok := c.DownloadPerGb(); !ok || rate != 0 {
		t.Errorf("a link set to 0 gives %v, %v; want 0, true", rate, ok)
	}
	if c.NetworkSiteGb.Value != 0.05 || c.NetworkCloudOutGb.IsSet() {
		t.Errorf("site = %+v, cloud out = %+v", c.NetworkSiteGb, c.NetworkCloudOutGb)
	}

	// The old name still prices the link, gives way to the new one, and goes
	// when the rate is unset.
	write("    accounting:\n      cost:\n        storage_egress_gb: 2\n")
	if c := load(); c.NetworkLinkGb.Value != 2 {
		t.Errorf("old name: link = %+v", c.NetworkLinkGb)
	}
	if err := SetContextBlock("accounting", "c", map[string]string{KeyCostNetworkLinkGb: "3"}, nil); err != nil {
		t.Fatal(err)
	}
	if c := load(); c.NetworkLinkGb.Value != 3 {
		t.Errorf("both names: link = %+v", c.NetworkLinkGb)
	}
	if err := SetContextBlock("accounting", "c", nil, []string{KeyCostNetworkLinkGb}); err != nil {
		t.Fatal(err)
	}
	if load().NetworkLinkGb.IsSet() {
		b, _ := os.ReadFile(path)
		t.Errorf("link still set after unset:\n%s", b)
	}
	if b, _ := os.ReadFile(path); !strings.Contains(string(b), "endpoint: x") {
		t.Errorf("the rest of the context was lost:\n%s", b)
	}
}
