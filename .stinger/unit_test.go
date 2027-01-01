package main

import (
	"strings"
	"testing"
)

func TestMatch(t *testing.T) {
	tests := []struct {
		pat, path string
		want      bool
	}{
		{"stinger/**", "stinger/a/a.go", true},
		{"stinger/**", "stinger/a.go", true},
		{"stinger/**", "stingerish/a.go", false},
		{"stinger/**", "web/stinger/a.go", false},
		{"**/.env", ".env", true},
		{"**/.env", "app/deep/.env", true},
		{"**/.env", "app/.envrc", false},
		{"**/.env.*", "web/.env.local", true},
		{"**/*.pem", "certs/a/server.pem", true},
		{"*.go", "main.go", true},
		{"*.go", "stinger/main.go", false},
		{"stinger/*/a.go", "stinger/x/a.go", true},
		{"stinger/*/a.go", "stinger/x/y/a.go", false},
		{"a?c", "abc", true},
		{"a?c", "a/c", false},
		{"stinger", "stinger/a/a.go", true}, // a directory name covers what is under it
		{"stinger", "stinger", true},
		{"stinger", "stingerer", false},
		{"stinger/", "stinger/a.go", true},
		{"./stinger/a.go", "stinger/a.go", true},
		{"stinger/a.go", "./stinger/a.go", true},
		{"docs/stinger/**", "docs/stinger/sync.md", true},
		{"web/embed.go", "web/embed.go", true},
		{"web/embed.go", "web/embed.go.bak", false},
		{"a.b", "aXb", false}, // dots are literal
	}
	for _, tc := range tests {
		if got := Match(tc.pat, tc.path); got != tc.want {
			t.Errorf("Match(%q, %q) = %v, want %v", tc.pat, tc.path, got, tc.want)
		}
	}
}

func TestClassify(t *testing.T) {
	c := NewClassifier([]string{"stinger/legacy/**", ".stinger/boilerplate-sync.json", "app/special.go"})
	tests := []struct {
		path string
		want Class
	}{
		{"stinger/api/api.go", ClassSynced},
		{".stinger/sync.go", ClassSynced},
		{"docs/screenshots/todos.png", ClassAppOwned},
		{"docker-compose.yaml", ClassAppOwned},
		{"stinger.mk", ClassSynced},
		{"web/vendor/stinger/ui/button.tsx", ClassSynced},
		{".github/workflows/stinger-sync.yml", ClassSynced},
		{"stinger/legacy/old.go", ClassExcluded},           // exclusions override synced
		{".stinger/boilerplate-sync.json", ClassImmutable}, // immutable wins over an exclusion
		{".stinger/sync-report.json", ClassImmutable},
		{".stinger/needs-review/manifest.json", ClassImmutable},
		{"stinger/secrets/.env", ClassImmutable}, // immutable wins over synced
		{"stinger/tls/server.key", ClassImmutable},
		{"app/special.go", ClassExcluded},
		{"app/server.go", ClassAppOwned},
		{"go.mod", ClassAppOwned},
		{"web/package.json", ClassAppOwned},
		{"Makefile", ClassAppOwned},
		{"tools/gen.go", ClassNone},
		{"docs/other.md", ClassNone},
	}
	for _, tc := range tests {
		if got := c.Classify(tc.path); got != tc.want {
			t.Errorf("Classify(%q) = %v, want %v", tc.path, got, tc.want)
		}
	}
	if c.Synced("stinger/legacy/old.go") || !c.Synced("stinger/new.go") {
		t.Error("Synced disagrees with Classify")
	}
}

func TestRewriteModule(t *testing.T) {
	const from, to = "github.com/bharathvaj-ganesan/stinger-go", "example.com/proj"
	tests := []struct {
		name, path, in, want string
	}{
		{"import of a package", "stinger/a/a.go",
			"import \"github.com/bharathvaj-ganesan/stinger-go/stinger/b\"\n",
			"import \"example.com/proj/stinger/b\"\n"},
		{"the module itself", "stinger/a/a.go",
			"import x \"github.com/bharathvaj-ganesan/stinger-go\"\n",
			"import x \"example.com/proj\"\n"},
		{"grouped imports", "stinger/a/a.go",
			"import (\n\t\"fmt\"\n\t\"github.com/bharathvaj-ganesan/stinger-go/stinger/b\"\n\tc \"github.com/bharathvaj-ganesan/stinger-go/stinger/c\"\n)\n",
			"import (\n\t\"fmt\"\n\t\"example.com/proj/stinger/b\"\n\tc \"example.com/proj/stinger/c\"\n)\n"},
		{"a longer module with the same prefix", "stinger/a/a.go",
			"import \"github.com/bharathvaj-ganesan/stinger-go-other/stinger/b\"\n",
			"import \"github.com/bharathvaj-ganesan/stinger-go-other/stinger/b\"\n"},
		{"unquoted mention", "stinger/a/a.go",
			"// see github.com/bharathvaj-ganesan/stinger-go/stinger/b\n",
			"// see github.com/bharathvaj-ganesan/stinger-go/stinger/b\n"},
		{"not a .go file", "docs/stinger/sync.md",
			"import \"github.com/bharathvaj-ganesan/stinger-go/stinger/b\"\n",
			"import \"github.com/bharathvaj-ganesan/stinger-go/stinger/b\"\n"},
		{"go.mod", "go.mod",
			"module github.com/bharathvaj-ganesan/stinger-go\n",
			"module github.com/bharathvaj-ganesan/stinger-go\n"},
		// The sync tool names stinger-go's module itself; a project's copy
		// must keep it (go test ./.stinger runs in every project).
		{"the sync tool's own source", ".stinger/config.go",
			"\tboilerplateModule = \"github.com/bharathvaj-ganesan/stinger-go\"\n",
			"\tboilerplateModule = \"github.com/bharathvaj-ganesan/stinger-go\"\n"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := string(rewriteModule(tc.path, []byte(tc.in), from, to)); got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
	// And back again, as upstream does.
	back := rewriteModule("stinger/a/a.go", []byte("import \"example.com/proj/stinger/b\"\n"), to, from)
	if string(back) != "import \"github.com/bharathvaj-ganesan/stinger-go/stinger/b\"\n" {
		t.Errorf("rewrite back: %q", back)
	}
}

func TestDecide(t *testing.T) {
	const five = "1\n2\n3\n4\n5\n"
	type side struct {
		content string
		has     bool
	}
	in := func(s string) side { return side{s, true} }
	none := side{}
	tests := []struct {
		name         string
		base, theirs side
		ours         side
		wantKind     Kind
		wantContent  string
	}{
		{"new upstream", none, in("t\n"), none, KindAdd, "t\n"},
		{"changed upstream only", in(five), in("1\n2\n3\n4\n5t\n"), in(five), KindUpdate, "1\n2\n3\n4\n5t\n"},
		{"changed on both sides, apart", in(five), in("1\n2\n3\n4\n5t\n"), in("1o\n2\n3\n4\n5\n"),
			KindMerged, "1o\n2\n3\n4\n5t\n"},
		{"changed on both sides, same line", in(five), in("1\n2\n3t\n4\n5\n"), in("1\n2\n3o\n4\n5\n"),
			KindConflict, "1\n2\n<<<<<<< yours\n3o\n||||||| last sync\n3\n=======\n3t\n>>>>>>> stinger-go\n4\n5\n"},
		{"stinger-go's change already here", in("a\nb\nc\n"), in("a\nB\nc\n"), in("x\na\nB\nc\n"), KindLocalChange, ""},
		{"removed upstream, unchanged here", in(five), none, in(five), KindDelete, ""},
		{"removed upstream, changed here", in(five), none, in("1o\n2\n3\n4\n5\n"), KindDeleteReview, ""},
		{"removed on both sides", in(five), none, none, "", ""},
		{"removed here, still upstream", in(five), in("1\n2\n3\n4\n5t\n"), none, KindKeptLocalDeletion, ""},
		{"changed here only", in(five), in(five), in("1o\n2\n3\n4\n5\n"), KindLocalChange, ""},
		{"added here only", none, none, in("o\n"), KindLocalChange, ""},
		{"added on both sides, differently", none, in("t\n"), in("o\n"),
			KindConflict, "<<<<<<< yours\no\n||||||| last sync\n=======\nt\n>>>>>>> stinger-go\n"},
		{"added on both sides, the same", none, in("x\n"), in("x\n"), "", ""},
		{"in sync", in(five), in("1\n2\n3\n4\n5t\n"), in("1\n2\n3\n4\n5t\n"), "", ""},
		{"binary changed on both sides", in("a\x00b"), in("a\x00t"), in("a\x00o"), KindBinaryConflict, ""},
		{"binary added on both sides", none, in("a\x00t"), in("a\x00o"), KindBinaryConflict, ""},
		{"binary changed upstream only", in("a\x00b"), in("a\x00t"), in("a\x00b"), KindUpdate, "a\x00t"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			b := func(s side) []byte {
				if !s.has {
					return nil
				}
				return []byte(s.content)
			}
			it, err := decide("f.txt", b(tc.base), tc.base.has, b(tc.theirs), tc.theirs.has, b(tc.ours), tc.ours.has)
			if err != nil {
				t.Fatal(err)
			}
			if it.Kind != tc.wantKind {
				t.Errorf("kind %q, want %q", it.Kind, tc.wantKind)
			}
			if string(it.Content) != tc.wantContent {
				t.Errorf("content %q, want %q", it.Content, tc.wantContent)
			}
		})
	}
}

func TestReconcileOnlySyncedPathsAndCarriedBase(t *testing.T) {
	base := Tree{"stinger/a.go": []byte("b1\n"), "app/x.go": []byte("x1\n")}
	theirs := Tree{"stinger/a.go": []byte("b1\n"), "app/x.go": []byte("x2\n"), "stinger/new.go": []byte("n\n")}
	ours := Tree{"stinger/a.go": []byte("o\n"), "app/x.go": []byte("x1\n")}
	synced := NewClassifier(nil).Synced

	plan, err := Reconcile(base, theirs, ours, synced, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]Kind{"stinger/a.go": KindLocalChange, "stinger/new.go": KindAdd}
	if got := kinds(plan.Items); !equalMaps(got, want) {
		t.Errorf("plan %v, want %v", got, want)
	}
	if got := plan.Of(KindAdd); len(got) != 1 || got[0] != "stinger/new.go" || plan.Count(KindAdd) != 1 {
		t.Errorf("Of/Count: %v", got)
	}

	// A carried base (an older stinger-go version of stinger/a.go) turns the
	// same trees into a conflict: stinger-go's change is not lost.
	carried := func(p string) ([]byte, bool, bool) {
		if p == "stinger/a.go" {
			return []byte("b0\n"), true, true
		}
		return nil, false, false
	}
	plan, err = Reconcile(base, theirs, ours, synced, carried)
	if err != nil {
		t.Fatal(err)
	}
	want = map[string]Kind{"stinger/a.go": KindConflict, "stinger/new.go": KindAdd}
	if got := kinds(plan.Items); !equalMaps(got, want) {
		t.Errorf("plan with carried base %v, want %v", got, want)
	}
}

func TestCompareVersions(t *testing.T) {
	tests := []struct {
		a, b string
		want int
	}{
		{"v1.2.3", "v1.10.0", -1},
		{"v1.10.0", "v1.2.3", 1},
		{"v1.2.3", "v1.2.3", 0},
		{"v1.2.3", "1.2.3", 0},
		{"v1.2.3-rc.1", "v1.2.3", -1},
		{"v1.2.3", "v1.2.3-rc.1", 1},
		{"v1.2.3-alpha", "v1.2.3-beta", -1},
		{"v1.2.4-alpha", "v1.2.3", 1},
		{"v0.0.0-20230129092748-24d4a6f8daec", "v0.0.0-20240101000000-aaaaaaaaaaaa", -1},
		{"v1.2.3+incompatible", "v1.2.3", 0},
		{"1.26", "1.26.0", 0},
		{"1.26.1", "1.26", 1},
		{"1.27rc1", "1.27.0", -1},
		{"1.27rc1", "1.27rc2", -1},
		{"1.27beta1", "1.27rc1", -1},
		{"1.27rc1", "1.26.5", 1},
		{"", "v0.0.1", -1},
		{"1.22", "", 1},
		{"", "", 0},
	}
	for _, tc := range tests {
		if got := compareVersions(tc.a, tc.b); got != tc.want {
			t.Errorf("compareVersions(%q, %q) = %d, want %d", tc.a, tc.b, got, tc.want)
		}
	}
}

func TestGoModChanges(t *testing.T) {
	parse := func(s string) goModFile {
		t.Helper()
		m, err := parseGoMod([]byte(s))
		if err != nil {
			t.Fatal(err)
		}
		return m
	}
	ours := parse(`module example.com/proj

go 1.25

require (
	example.org/older v1.1.0
	example.org/newer v1.10.0
	example.org/same v1.0.0
)
`)
	theirs := parse(`module github.com/bharathvaj-ganesan/stinger-go

go 1.26.0

require (
	example.com/proj v0.1.0
	example.org/older v1.2.0
	example.org/newer v1.9.0
	example.org/same v1.0.0
	example.org/missing v0.3.0
	example.org/transitive v1.9.0 // indirect
)
`)
	got := goModChanges(ours, theirs)
	want := []GoModChange{
		{Path: "go", From: "1.25", To: "1.26.0"},
		{Path: "example.org/older", From: "v1.1.0", To: "v1.2.0"},
		{Path: "example.org/missing", From: "", To: "v0.3.0"},
	}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("change %d: got %v, want %v", i, got[i], want[i])
		}
	}
	if s := want[2].String(); s != "example.org/missing (none) → v0.3.0" {
		t.Errorf("String: %q", s)
	}

	// Never lowers anything.
	if got := goModChanges(theirs, parse("module x\n\ngo 1.20\n")); len(got) != 0 {
		t.Errorf("lowering: %v", got)
	}
}

func TestChangelogBetween(t *testing.T) {
	log := `# Changelog

Intro text.

## 0.3.0

- Three.

## v0.2.0 - 2026-01-01

- Two.

## 0.1.0

- One.
`
	tests := []struct {
		from, to, want string
	}{
		{"0.1.0", "0.2.0", "## v0.2.0 - 2026-01-01\n\n- Two."},
		{"0.1.0", "0.3.0", "## 0.3.0\n\n- Three.\n\n## v0.2.0 - 2026-01-01\n\n- Two."},
		{"0.1.0", "", "## 0.3.0\n\n- Three.\n\n## v0.2.0 - 2026-01-01\n\n- Two."},
		{"", "0.1.0", "## 0.1.0\n\n- One."},
		{"0.3.0", "0.3.0", ""},
	}
	for _, tc := range tests {
		if got := changelogBetween([]byte(log), tc.from, tc.to); got != tc.want {
			t.Errorf("changelogBetween(%q, %q) = %q, want %q", tc.from, tc.to, got, tc.want)
		}
	}
}

func TestMergePackageJSON(t *testing.T) {
	base := `{"name": "x", "dependencies": {"a": "1", "b": "1", "c": "1", "d": "1"}}`
	theirs := `{"name": "stinger-go-web", "dependencies": {"a": "2", "c": "2", "d": "1", "e": "1"}, "devDependencies": {"vite": "7"}}`
	ours := `{
  "name": "x",
  "scripts": {
    "dev": "vite"
  },
  "dependencies": {
    "a": "1",
    "b": "1",
    "c": "3",
    "d": "5"
  },
  "version": "0.0.1"
}
`
	out, changes, err := mergePackageJSON([]byte(base), []byte(theirs), []byte(ours))
	if err != nil {
		t.Fatal(err)
	}
	// a: taken, b: removed, c: kept (both changed), d: ours (stinger-go
	// unchanged), e: added; devDependencies (new upstream, absent in base)
	// appended. The name and other keys stay the project's, in order.
	wantOut := `{
  "name": "x",
  "scripts": {
    "dev": "vite"
  },
  "dependencies": {
    "a": "2",
    "c": "3",
    "d": "5",
    "e": "1"
  },
  "version": "0.0.1",
  "devDependencies": {
    "vite": "7"
  }
}
`
	if string(out) != wantOut {
		t.Errorf("merged:\n%s\nwant:\n%s", out, wantOut)
	}
	wantChanges := []PkgChange{
		{Section: "dependencies", Name: "a", From: "1", To: "2"},
		{Section: "dependencies", Name: "b", From: "1", To: ""},
		{Section: "dependencies", Name: "c", From: "3", To: "2", Kept: true},
		{Section: "dependencies", Name: "e", From: "", To: "1"},
		{Section: "devDependencies", Name: "vite", From: "", To: "7"},
	}
	if len(changes) != len(wantChanges) {
		t.Fatalf("changes %v, want %v", changes, wantChanges)
	}
	for i := range wantChanges {
		if changes[i] != wantChanges[i] {
			t.Errorf("change %d: %v, want %v", i, changes[i], wantChanges[i])
		}
	}
	if s := changes[2].String(); s != "dependencies c: kept yours (3); stinger-go has 2" {
		t.Errorf("String: %q", s)
	}
}

func TestMergePackageJSONAdoptAddsOnlyMissing(t *testing.T) {
	theirs := `{"dependencies": {"a": "2", "f": "1"}}`
	ours := `{"name": "x", "dependencies": {"a": "0", "z": "9"}}`
	out, changes, err := mergePackageJSON(nil, []byte(theirs), []byte(ours))
	if err != nil {
		t.Fatal(err)
	}
	want := "{\n  \"name\": \"x\",\n  \"dependencies\": {\n    \"a\": \"0\",\n    \"f\": \"1\",\n    \"z\": \"9\"\n  }\n}\n"
	if string(out) != want {
		t.Errorf("got:\n%s\nwant:\n%s", out, want)
	}
	if len(changes) != 1 || changes[0] != (PkgChange{Section: "dependencies", Name: "f", To: "1"}) {
		t.Errorf("changes %v", changes)
	}
}

func TestMergePackageJSONNothingToDo(t *testing.T) {
	pkg := `{"dependencies": {"a": "1"}}`
	out, changes, err := mergePackageJSON([]byte(pkg), []byte(pkg), []byte(`{"dependencies": {"a": "3"}}`))
	if err != nil || out != nil || len(changes) != 0 {
		t.Errorf("got %q %v %v, want nil output and no changes", out, changes, err)
	}
	if _, _, err := mergePackageJSON(nil, []byte(pkg), []byte(`[1]`)); err == nil {
		t.Error("a package.json that is not an object: want an error")
	}
}

func TestStripFences(t *testing.T) {
	tests := []struct{ in, want string }{
		{"```go\npackage a\n```\n", "package a\n"},
		{"```\nline1\nline2\n```", "line1\nline2\n"},
		{"  ```go\npackage a\n```  \n", "package a\n"},
		{"package a\n", "package a\n"},
		{"```go\npackage a\n", "```go\npackage a\n"}, // not closed: left as is
		{"package a\n```go\nx\n```\n", "package a\n```go\nx\n```\n"},
	}
	for _, tc := range tests {
		if got := string(stripFences([]byte(tc.in))); got != tc.want {
			t.Errorf("stripFences(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestHasConflictMarkers(t *testing.T) {
	tests := []struct {
		in   string
		want bool
	}{
		{"a\n<<<<<<< yours\nb\n", true},
		{"a\n>>>>>>> stinger-go\n", true},
		{"a\n||||||| last sync\n", true},
		{"a\n=======\nb\n", true},
		{"a\r\n=======\r\nb\r\n", true},
		{"a\n======== heading\n", false},
		{"x := \"<<<<<<< not at start\"\n", false},
		{"<<<<<<<\n", false}, // a marker carries a label
		{"plain\n", false},
	}
	for _, tc := range tests {
		if got := hasConflictMarkers([]byte(tc.in)); got != tc.want {
			t.Errorf("hasConflictMarkers(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
}

func TestRepoURLs(t *testing.T) {
	norm := []struct{ in, want string }{
		{"https://github.com/bharathvaj-ganesan/stinger-go", "github.com/bharathvaj-ganesan/stinger-go"},
		{"https://github.com/bharathvaj-ganesan/stinger-go.git", "github.com/bharathvaj-ganesan/stinger-go"},
		{"https://github.com/bharathvaj-ganesan/stinger-go/", "github.com/bharathvaj-ganesan/stinger-go"},
		{"git@github.com:bharathvaj-ganesan/stinger-go.git", "github.com/bharathvaj-ganesan/stinger-go"},
		{"ssh://git@github.com/bharathvaj-ganesan/stinger-go.git", "github.com/bharathvaj-ganesan/stinger-go"},
		{"https://x-access-token:abc@github.com/bharathvaj-ganesan/stinger-go.git", "github.com/bharathvaj-ganesan/stinger-go"},
	}
	for _, tc := range norm {
		if got := normalizeRepo(tc.in); got != tc.want {
			t.Errorf("normalizeRepo(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
	if !sameRepo("git@github.com:bharathvaj-ganesan/stinger-go.git", "https://github.com/bharathvaj-ganesan/stinger-go") {
		t.Error("ssh and https forms of one repo: want same")
	}
	if sameRepo("https://github.com/example/stinger", "https://github.com/bharathvaj-ganesan/stinger-go") {
		t.Error("two different repos: want different")
	}

	slugs := []struct{ in, want string }{
		{"https://github.com/bharathvaj-ganesan/stinger-go", "bharathvaj-ganesan/stinger-go"},
		{"git@github.com:bharathvaj-ganesan/stinger-go.git", "bharathvaj-ganesan/stinger-go"},
	}
	for _, tc := range slugs {
		if got, err := githubSlug(tc.in); err != nil || got != tc.want {
			t.Errorf("githubSlug(%q) = %q, %v; want %q", tc.in, got, err, tc.want)
		}
	}
	for _, bad := range []string{"https://gitlab.com/a/b", "https://github.com/a", "https://github.com/a/b/c", "/srv/git/stinger-go.git"} {
		if got, err := githubSlug(bad); err == nil {
			t.Errorf("githubSlug(%q) = %q, want an error", bad, got)
		}
	}
}

func TestVersionRefString(t *testing.T) {
	if got := (VersionRef{Version: "0.2.0", Commit: "0123456789abcdef"}).String(); got != "v0.2.0 (0123456)" {
		t.Errorf("got %q", got)
	}
	if got := (VersionRef{Commit: "0123456789abcdef"}).String(); got != "0123456" {
		t.Errorf("got %q", got)
	}
}

func TestLoadConfigRejectsBadCommit(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{configPath: `{"last_sync": {"commit": "main"}}`})
	_, err := loadConfig(dir)
	if err == nil || !strings.Contains(err.Error(), `last_sync.commit "main" is not a 7-40 character hex commit SHA`) {
		t.Errorf("err = %v", err)
	}
	writeFiles(t, dir, map[string]string{configPath: `{"last_sync": {"commit": "abcdef0"}}`})
	c, err := loadConfig(dir)
	if err != nil {
		t.Fatal(err)
	}
	if c.Boilerplate.Module != "github.com/bharathvaj-ganesan/stinger-go" || c.Boilerplate.Repo != "https://github.com/bharathvaj-ganesan/stinger-go" {
		t.Errorf("defaults: %+v", c.Boilerplate)
	}
}
