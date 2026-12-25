package data

import (
	"strings"
	"testing"

	"github.com/abc-cluster/abc-cluster-cli/internal/config"
)

// A member's group sits in admin.services.nomad.namespace. Downloads used to
// look for it only in the older place, and went to a bucket called "default".
func TestStorageDest_DefaultIsInTheGroupsBucket(t *testing.T) {
	memberBroker(t, "solar-civet")
	ctx := memberContext("abco_member-default-dest", "solar-civet")
	for path, want := range map[string]string{
		"":              "s3://su-test-group/downloads/solar-civet/",
		"run1":          "s3://su-test-group/downloads/solar-civet/run1/",
		"/run1/":        "s3://su-test-group/downloads/solar-civet/run1/",
		"s3://other/x/": "s3://other/x/",
	} {
		withGroup := ctx
		withGroup.Admin.Services.Nomad = nomadGroup("su-test-group")
		info, err := resolveStorageDestInfoFor(withGroup, path)
		if err != nil {
			t.Errorf("%q: %v", path, err)
		} else if info.bucketPath != want {
			t.Errorf("%q goes to %s, want %s", path, info.bucketPath, want)
		}
	}

	// Without a group there is no bucket to choose, but an address still works.
	if info, err := resolveStorageDestInfoFor(ctx, ""); err == nil {
		t.Errorf("no group: goes to %s, want an error", info.bucketPath)
	} else if !strings.Contains(err.Error(), "no group") {
		t.Errorf("no group: %v", err)
	}
	if _, err := resolveStorageDestInfoFor(ctx, "s3://other/x/"); err != nil {
		t.Errorf("no group, explicit address: %v", err)
	}
}

func nomadGroup(ns string) *config.NomadService { return &config.NomadService{Namespace: ns} }
