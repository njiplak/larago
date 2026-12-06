package feature_test

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"go.laravel.com/laraveltest"

	"app/tests"
)

// registries are the files make:module adds a module to; every other file it writes is new. The tests
// name their modules "probe" so they don't collide with a module the app already has.
var registries = []string{
	"database/migrations/migrations.go",
	"modules/modules.go",
	"resources/js/types/index.d.ts",
	"routes/web.go",
	"services/services.go",
}

func TestMakeModuleWritesAModuleAndRegistersIt(t *testing.T) {
	base := appCopy(t)
	client := tests.New(t, laraveltest.Env(map[string]string{"APP_BASE_PATH": base}))

	client.Command("make:module probe_entry --fields=title:string,views:integer? --soft-deletes").
		AssertSuccessful().
		AssertErrorOutputContains("The probe entry module is ready at /probe-entries.")

	for _, path := range []string{
		"models/probe_entry.go",
		"database/factories/probe_entry.go",
		"repositories/probe_entries.go",
		"handlers/probeentries/probeentries.go",
		"handlers/bulkprobeentrydeletions/bulkprobeentrydeletions.go",
		"handlers/probeentryrestorations/probeentryrestorations.go",
		"handlers/probeentryexports/probeentryexports.go",
		"resources/js/pages/probe-entries/Index.tsx",
		"resources/js/pages/probe-entries/Form.tsx",
		"tests/feature/probe_entries_test.go",
	} {
		if _, err := os.Stat(filepath.Join(base, path)); err != nil {
			t.Errorf("make:module didn't write %s: %v", path, err)
		}
	}
	if migrations, _ := filepath.Glob(filepath.Join(base, "database/migrations/*_create_probe_entries_table.go")); len(migrations) != 1 {
		t.Errorf("make:module wrote %d probe_entries migrations, want one", len(migrations))
	}

	assertFileMatches(t, base, "services/services.go", `ProbeEntries\s+repositories\.ProbeEntryRepository`, `ProbeEntries:\s+repositories\.NewProbeEntries\(\),`)
	assertFileMatches(t, base, "modules/modules.go", `ProbeEntries\s+= Module\{Name: "probe_entry", Actions: CRUD, Nav: Nav\{Title: "Probe entries", Href: "/probe-entries"`, `\n\tProbeEntries,\n\}`)
	assertFileMatches(t, base, "routes/web.go", `"app/handlers/probeentries"`, `resource\(route, "probe-entries", modules\.ProbeEntries,`, `"/probe-entries/\{probe_entry\}/restore"`, `app\.Where\("probe_entry", routing\.Number\)`, `"/probe-entries/export", probeentryexports\.Show`)
	assertFileMatches(t, base, "database/migrations/migrations.go", `_create_probe_entries_table", Run: createProbeEntriesTable\},\n\}`)
	assertFileMatches(t, base, "resources/js/types/index.d.ts", `export interface ProbeEntry \{\n    id: number;\n    title: string;\n    views: number \| null;`)
}

func TestMakeModuleChangesNothingWhenTheModuleExists(t *testing.T) {
	base := appCopy(t)
	client := tests.New(t, laraveltest.Env(map[string]string{"APP_BASE_PATH": base}))
	client.Command("make:module probe").AssertSuccessful()
	services, err := os.ReadFile(filepath.Join(base, "services/services.go"))
	if err != nil {
		t.Fatal(err)
	}

	client.Command("make:module probe").AssertFailed().AssertErrorOutputContains("already exists")

	if again, _ := os.ReadFile(filepath.Join(base, "services/services.go")); !bytes.Equal(again, services) {
		t.Fatal("the failed run changed services/services.go")
	}
}

func TestMakeModuleRejectsUnknownFieldTypes(t *testing.T) {
	base := appCopy(t)
	client := tests.New(t, laraveltest.Env(map[string]string{"APP_BASE_PATH": base}))

	client.Command("make:module probe --fields=total:money").
		AssertFailed().
		AssertErrorOutputContains("needs to look like name:type")

	if _, err := os.Stat(filepath.Join(base, "models/probe.go")); err == nil {
		t.Fatal("make:module wrote a model for a module it rejected")
	}
}

// appCopy is a scratch base path holding copies of the app's registries.
func appCopy(t *testing.T) string {
	t.Helper()

	base := t.TempDir()
	for _, path := range registries {
		source, err := os.ReadFile(filepath.Join("..", "..", path))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(filepath.Dir(filepath.Join(base, path)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(base, path), source, 0o644); err != nil {
			t.Fatal(err)
		}
	}

	return base
}

func assertFileMatches(t *testing.T, base, path string, patterns ...string) {
	t.Helper()

	source, err := os.ReadFile(filepath.Join(base, path))
	if err != nil {
		t.Fatal(err)
	}
	for _, pattern := range patterns {
		if !regexp.MustCompile(pattern).Match(source) {
			t.Errorf("%s doesn't match %s:\n%s", path, pattern, source)
		}
	}
}
