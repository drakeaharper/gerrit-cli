package cmd

import (
	"testing"

	"github.com/drakeaharper/gerrit-cli/internal/config"
)

func TestChangeRefAndRemote(t *testing.T) {
	refs := map[int]string{5: "refs/changes/05/5/1", 12305: "refs/changes/05/12305/1", 100: "refs/changes/00/100/1"}
	for n, want := range refs {
		if got := changeRef(n, "1"); got != want {
			t.Errorf("changeRef(%d) = %s, want %s", n, got, want)
		}
	}
	cfg := &config.Config{User: "pat", Server: "review.example.org", Port: 29418, Project: "demo/default"}
	if got := buildRemoteURL(cfg, "demo/app"); got != "ssh://pat@review.example.org:29418/demo/app" {
		t.Errorf("remote = %s", got)
	}
	if got := buildRemoteURL(cfg, ""); got != "ssh://pat@review.example.org:29418/demo/default" {
		t.Errorf("fallback remote = %s", got)
	}
	urlOnly := &config.Config{User: "pat", URL: "https://review.example.org/gerrit"}
	if got := buildRemoteURL(urlOnly, ""); got != "ssh://pat@review.example.org:29418" {
		t.Errorf("url-only remote = %s", got)
	}
}
