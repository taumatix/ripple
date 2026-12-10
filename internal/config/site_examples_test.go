package config

import (
	"os"
	"path/filepath"
	"testing"
)

// The website shows these files, so each must stay a valid .ripple.yaml.
func TestWebsiteExamplesAreValid(t *testing.T) {
	files, err := filepath.Glob("../../site/examples/*.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 {
		t.Fatal("no examples under site/examples")
	}
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := ParseNamed(f, data); err != nil {
			t.Error(err)
		}
	}
}
