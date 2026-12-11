package syschecks_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestDocsUseCanonicalHostAndTokenPrefix(t *testing.T) {
	badHost := "api." + "syschecks.com"
	badTokenRe := regexp.MustCompile(`\b` + "sk" + `_`)

	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == ".git" {
				return filepath.SkipDir
			}
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		text := string(data)
		if strings.Contains(text, badHost) {
			t.Errorf("%s contains non-existent host %q; use https://syschecks.com", path, badHost)
		}
		if badTokenRe.MatchString(text) {
			t.Errorf("%s contains non-PAT token prefix; use pat_...", path)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("WalkDir: %v", err)
	}
}
