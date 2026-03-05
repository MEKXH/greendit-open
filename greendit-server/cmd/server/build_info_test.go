package main

import "testing"

func TestResolveBuildInfo_Defaults(t *testing.T) {
	oldVersion, oldBuildTime, oldGitCommit := version, buildTime, gitCommit
	t.Cleanup(func() {
		version = oldVersion
		buildTime = oldBuildTime
		gitCommit = oldGitCommit
	})

	version = ""
	buildTime = ""
	gitCommit = ""

	v, bt, gc := resolveBuildInfo()
	if v == "" || bt == "" || gc == "" {
		t.Fatalf("expected non-empty defaults, got version=%q buildTime=%q gitCommit=%q", v, bt, gc)
	}
}
