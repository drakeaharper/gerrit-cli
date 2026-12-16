package cmd

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/drakeaharper/gerrit-cli/internal/docgen"
)

func TestGeneratedDocsAreCurrent(t *testing.T) {
	tmp := t.TempDir()
	md, man := filepath.Join(tmp, "commands"), filepath.Join(tmp, "man")
	if err := docgen.Write(Root(), md, man); err != nil {
		t.Fatal(err)
	}
	for gen, committed := range map[string]string{md: "../../docs/commands", man: "../../man"} {
		want, _ := os.ReadDir(gen)
		have, _ := os.ReadDir(committed)
		if len(want) != len(have) {
			t.Errorf("%s has %d files, the binary makes %d; run 'go run ./cmd/gendocs'", committed, len(have), len(want))
		}
		for _, f := range want {
			a, _ := os.ReadFile(filepath.Join(gen, f.Name()))
			b, err := os.ReadFile(filepath.Join(committed, f.Name()))
			if err != nil || string(a) != string(b) {
				t.Errorf("%s/%s is out of date; run 'go run ./cmd/gendocs'", committed, f.Name())
			}
		}
	}
}
