package engine

import (
	"context"
	"sort"
	"strconv"
	"strings"

	"golang.org/x/mod/module"
	"golang.org/x/mod/semver"

	"github.com/taumatix/ripple/internal/config"
	"github.com/taumatix/ripple/internal/model"
	"github.com/taumatix/ripple/internal/rules"
)

// DefaultMaxBackfill bounds how many jobs one scan may create for dependencies the repo
// did not have before (the server setting RIPPLE_MAX_BACKFILL changes it). The remainder
// is not dropped: it is carried to the repo's next scan (backfillCursor).
const DefaultMaxBackfill = 10

// backfillLookupsPerJob bounds the store reads of one scan to this many per allowed job,
// so a repo that registers thousands of dependencies at once costs a bounded number of reads.
const backfillLookupsPerJob = 10

// backfillMajorProbe is how many majors above the one a dependency is on are looked for on
// its line by default: a module that skipped further than this is found by the feed when it
// releases, unless Engine.BackfillMajors (RIPPLE_BACKFILL_MAJORS) raises it.
const backfillMajorProbe = 3

// backfillFarMisses is how many consecutive majors beyond backfillMajorProbe the module
// proxy may not know before the far probe stops: a skipped major is rare, a run of them is
// the end of the line.
const backfillFarMisses = 2

// MaxBackfillMajors is the upper bound of Engine.BackfillMajors.
const MaxBackfillMajors = 50

// backfillProxyLookups bounds the module proxy requests of one scan.
const backfillProxyLookups = 20

// backfillCursor names the per-repo cursor holding the dependencies a scan could not serve
// within its bounds, one "datasource|package" per line.
const backfillCursor = "backfill|"

// ReleaseLookup finds the latest release of one module path the feed never recorded.
type ReleaseLookup interface {
	// Latest reports ok=false, with no error, for a path the source does not know.
	Latest(ctx context.Context, pkg string) (model.Release, bool, error)
}

// backfill gives each dependency that is new to the repo (absent from prev), and each one
// an earlier scan left unserved, the jobs releases of it would have got had the repo
// imported it when they came out. The targets are the newest update inside the major it is
// on and the newest later major: from the stored releases of its own path and of the next
// majors on the same line, and, for a module with no stored release at all, what the
// optional Lookup finds (bounded per scan). The cooldown, schedule and ignore rules are
// those of a fed release (decide), and the job key makes a rescan a no-op. What the bounds
// leave unserved is written to the repo's backfill cursor for the next scan.
func (e *Engine) backfill(ctx context.Context, repo string, cfg *config.Repo, prev, deps []model.Dependency) error {
	if !cfg.Backfills() {
		return nil
	}
	limit := e.MaxBackfill
	if limit <= 0 {
		limit = DefaultMaxBackfill
	}
	key := func(d model.Dependency) string { return d.Datasource + "|" + d.Package }
	skip := func(d model.Dependency) bool {
		return d.Datasource == model.DatasourceGoToolchain || d.Datasource == model.DatasourceGitHubTags || d.Datasource == model.DatasourceDocker || d.Datasource == model.DatasourceNpm || d.Datasource == model.DatasourceCargo || d.Datasource == model.DatasourcePip || d.Datasource == model.DatasourceHelm || d.Datasource == model.DatasourceRubygems || d.Datasource == model.DatasourcePackagist || d.Datasource == model.DatasourceNuget || d.Datasource == model.DatasourceMaven || d.Datasource == model.DatasourceTerraform
	}
	known := map[string]bool{}
	for _, d := range prev {
		known[key(d)] = true
	}
	raw, err := e.Store.GetCursor(ctx, backfillCursor+repo)
	if err != nil {
		return err
	}
	carried := map[string]bool{}
	for _, k := range strings.Split(raw, "\n") {
		if k != "" {
			carried[k] = true
		}
	}
	var todo, fresh []model.Dependency
	seen := map[string]bool{}
	for _, d := range deps {
		k := key(d)
		if skip(d) || seen[k] {
			continue
		}
		seen[k] = true
		switch {
		case carried[k]:
			todo = append(todo, d)
		case !known[k]:
			fresh = append(fresh, d)
		}
	}
	byPkg := func(ds []model.Dependency) {
		sort.Slice(ds, func(i, j int) bool { return ds[i].Package < ds[j].Package })
	}
	byPkg(todo)
	byPkg(fresh)
	todo = append(todo, fresh...)

	rs := &repoState{found: true, cfg: cfg}
	jobs, lookups, proxy := 0, 0, 0
	var rest []model.Dependency
	for i, d := range todo {
		if jobs >= limit || lookups >= limit*backfillLookupsPerJob || proxy >= backfillProxyLookups {
			rest = todo[i:]
			break
		}
		targets, err := e.backfillTargets(ctx, d, fromPseudoOptIn(cfg, d), &lookups, &proxy)
		if err != nil {
			return err
		}
		var wanted []model.Job
		for _, t := range targets {
			dec, ok := e.decide(rs, d, t.typ, t.rel.Time)
			if !ok || !dec.Enabled {
				continue
			}
			wanted = append(wanted, model.Job{
				Key: model.JobKey(repo, d.Datasource, t.rel.Package, t.rel.Version), Repo: repo,
				Datasource: d.Datasource, Package: t.rel.Package, Version: t.rel.Version,
				ReleasedAt: t.rel.Time, State: model.JobPending, NotBefore: dec.NotBefore,
			})
		}
		// One dependency's jobs are made in one scan, or a limit of 1 would never get
		// past the first.
		if jobs > 0 && jobs+len(wanted) > limit {
			rest = todo[i:]
			break
		}
		for _, j := range wanted {
			jobs++
			if _, err := e.Store.EnqueueJob(ctx, j); err != nil {
				return err
			}
		}
	}
	var lines []string
	for _, d := range rest {
		lines = append(lines, key(d))
	}
	if next := strings.Join(lines, "\n"); next != raw {
		if err := e.Store.SetCursor(ctx, backfillCursor+repo, next); err != nil {
			return err
		}
	}
	if len(todo) > 0 {
		e.log().Info("backfilled new dependencies", "repo", repo, "new", len(fresh), "considered", len(todo), "jobs", jobs, "carried", len(rest))
	}
	return nil
}

type backfillRelease struct {
	rel *model.Release
	typ rules.UpdateType
}

// backfillTargets picks the releases d should be brought to: of the stored releases of its
// own path and of the next majors on its line, the newest minor or patch update and the
// newest major one, falling back to a Lookup only for a dependency whose own path has no
// stored release at all.
func (e *Engine) backfillTargets(ctx context.Context, d model.Dependency, fromPseudo bool, lookups, proxy *int) ([]backfillRelease, error) {
	paths := []string{d.Package}
	if d.Datasource == model.DatasourceGo && d.Manager == "gomod" {
		paths = append(paths, majorPaths(d.Package, e.backfillMajors())...)
	}
	var cands []model.Release
	empty := map[string]bool{}
	// paths[1:backfillMajorProbe+1] are read from the store and, when the dependency's own
	// path has nothing stored, asked of the proxy; the far majors beyond are asked of the
	// proxy only (see below).
	near := paths
	if len(near) > backfillMajorProbe+1 {
		near = near[:backfillMajorProbe+1]
	}
	far := paths[len(near):]
	for _, p := range near {
		*lookups++
		rels, err := e.Store.ListReleases(ctx, d.Datasource, p)
		if err != nil {
			return nil, err
		}
		empty[p] = len(rels) == 0
		cands = append(cands, rels...)
	}
	if empty[d.Package] && e.Lookup != nil && d.Datasource == model.DatasourceGo {
		for _, p := range near {
			if !empty[p] {
				continue
			}
			*proxy++
			r, ok, err := e.Lookup.Latest(ctx, p)
			if err != nil {
				e.log().Warn("backfill lookup failed", "package", p, "err", err)
				continue
			}
			if ok {
				r.Package = p
				cands = append(cands, r)
			}
		}
	}
	// Far majors: a module that skipped past the near probe has no stored release on its new
	// path, so the proxy is asked path by path until it stops knowing them.
	misses := 0
	for _, p := range far {
		if e.Lookup == nil || *proxy >= backfillProxyLookups || misses >= backfillFarMisses {
			break
		}
		*lookups++
		rels, err := e.Store.ListReleases(ctx, d.Datasource, p)
		if err != nil {
			return nil, err
		}
		if len(rels) > 0 {
			cands = append(cands, rels...)
			misses = 0
			continue
		}
		*proxy++
		r, ok, err := e.Lookup.Latest(ctx, p)
		if err != nil {
			e.log().Warn("backfill lookup failed", "package", p, "err", err)
			break
		}
		if !ok {
			misses++
			continue
		}
		misses = 0
		r.Package = p
		cands = append(cands, r)
	}
	var line, major backfillRelease
	for i := range cands {
		typ, ok := applicable(d, d.Datasource, cands[i].Package, cands[i].Version)
		if !ok && fromPseudo {
			// A pseudo-version moves to the first release that can contain it, not the newest.
			if typ, ok = applicablePseudoRelease(d, cands[i].Package, cands[i].Version, cands[i].Time); ok &&
				(line.rel == nil || semver.Compare(cands[i].Version, line.rel.Version) < 0) {
				line = backfillRelease{&cands[i], typ}
			}
			continue
		}
		if !ok {
			continue
		}
		slot := &line
		if typ == rules.Major {
			slot = &major
		}
		if slot.rel == nil || semver.Compare(cands[i].Version, slot.rel.Version) > 0 {
			*slot = backfillRelease{&cands[i], typ}
		}
	}
	var out []backfillRelease
	for _, t := range []backfillRelease{line, major} {
		if t.rel != nil {
			out = append(out, t)
		}
	}
	return out, nil
}

func (e *Engine) backfillMajors() int {
	if e.BackfillMajors > 0 {
		return min(e.BackfillMajors, MaxBackfillMajors)
	}
	return backfillMajorProbe
}

// majorPaths are the module paths of the next n majors above pkg's own, on its line.
func majorPaths(pkg string, n int) []string {
	prefix, _, ok := module.SplitPathVersion(pkg)
	if !ok {
		return nil
	}
	cur := model.PathMajor(model.DatasourceGo, pkg)
	var out []string
	for k := cur + 1; k <= cur+n; k++ {
		p := prefix + "/v" + strconv.Itoa(k)
		if strings.HasPrefix(prefix, "gopkg.in/") {
			p = prefix + ".v" + strconv.Itoa(k)
		}
		if module.CheckPath(p) == nil {
			out = append(out, p)
		}
	}
	return out
}

// fromPseudoOptIn reports whether d is a pseudo-version dependency whose update entry set
// from-pseudo-versions.
func fromPseudoOptIn(cfg *config.Repo, d model.Dependency) bool {
	if d.Datasource != model.DatasourceGo || !module.IsPseudoVersion(d.Version) {
		return false
	}
	u, ok := cfg.UpdateFor(d.Manager, d.File)
	return ok && u.FromPseudoVersions
}
