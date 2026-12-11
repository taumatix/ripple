package e2e

import (
	"context"
	"sort"
	"strings"
	"testing"

	"github.com/taumatix/ripple/internal/model"
	"github.com/taumatix/ripple/internal/store"
)

// recordMajor puts a v2.0.0 of mod/v2 in the store, as the feed would have.
func (e *env) recordMajor(mod string) {
	e.t.Helper()
	stubModule(e, mod+"/v2", "v2.0.0")
	if _, err := e.st.RecordRelease(context.Background(), model.Release{
		Datasource: model.DatasourceGo, Package: mod + "/v2", Version: "v2.0.0", Time: e.clock.Now()}); err != nil {
		e.t.Fatal(err)
	}
}

func (e *env) backfillTitles() []string {
	var out []string
	for _, pr := range e.gh.PRs(backfillApp) {
		out = append(out, pr.Title)
	}
	sort.Strings(out)
	return out
}

// A newer major does not hide the update on the line the repo is on: each gets its PR,
// as it would have had the repo imported the module when the releases came out.
func TestBackfillProposesTheCurrentLineBesideANewerMajor(t *testing.T) {
	forEach(t, func(t *testing.T, st store.Store) {
		e := backfillEnv(t, st, "", "example.com/maj")
		e.recordMajor("example.com/maj")
		e.importAll("example.com/maj")
		e.tick()
		got := e.backfillTitles()
		if len(got) != 2 || !strings.HasSuffix(got[0], "example.com/maj to v1.1.0") || !strings.HasSuffix(got[1], "example.com/maj/v2 to v2.0.0") {
			t.Fatalf("want a PR for v1.1.0 and one for v2.0.0, got %q", got)
		}
	})
}

// A repo that ignores majors still gets the update on its own line.
func TestBackfillWithMajorsIgnoredProposesTheCurrentLine(t *testing.T) {
	forEach(t, func(t *testing.T, st store.Store) {
		cfg := "updates:\n  - ecosystem: gomod\n    ignore:\n      - dependency: \"*\"\n        update-types: [major]\n"
		e := backfillEnv(t, st, cfg, "example.com/maj")
		e.recordMajor("example.com/maj")
		e.importAll("example.com/maj")
		e.tick()
		got := e.backfillTitles()
		if len(got) != 1 || !strings.HasSuffix(got[0], "v1.1.0") {
			t.Fatalf("want one PR for v1.1.0, got %q", got)
		}
	})
}

// The per-scan bound counts jobs, and the two jobs of one dependency are made together.
func TestBackfillBoundKeepsADependencysTwoJobsTogether(t *testing.T) {
	forEach(t, func(t *testing.T, st store.Store) {
		mods := []string{"example.com/a", "example.com/b"}
		e := backfillEnv(t, st, "", mods...)
		e.app.Engine.MaxBackfill = 2
		e.recordMajor("example.com/a")
		e.recordMajor("example.com/b")
		e.importAll(mods...)
		e.tick()
		if got := e.backfillTitles(); len(got) != 2 || !strings.Contains(got[0], "example.com/a") || !strings.Contains(got[1], "example.com/a") {
			t.Fatalf("want the two PRs of example.com/a, got %q", got)
		}
		e.rescan(mods...)
		e.tick()
		if got := e.backfillTitles(); len(got) != 4 {
			t.Fatalf("after a rescan want 4 PRs, got %q", got)
		}
	})
}
