package discover

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"testing"
)

func mustWriteFile(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(path, []byte("services: {}\n"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
}

func labels(targets []Target) []string {
	out := make([]string, 0, len(targets))
	for _, tg := range targets {
		out = append(out, tg.Label)
	}
	return out
}

func TestTargetsFindsDepthOneComposeFiles(t *testing.T) {
	root := t.TempDir()
	mustWriteFile(t, filepath.Join(root, "compose.yaml"))
	mustWriteFile(t, filepath.Join(root, "api", "docker-compose.yml"))
	mustWriteFile(t, filepath.Join(root, "api", "nested", "compose.yaml"))
	mustWriteFile(t, filepath.Join(root, ".git", "compose.yaml"))

	res, err := Targets(root, 1, nil)
	if err != nil {
		t.Fatalf("Targets: %v", err)
	}
	if got := strings.Join(labels(res.Targets), ","); got != ".,api" {
		t.Fatalf("unexpected labels: %s", got)
	}
	if res.Targets[0].ProjectName != defaultProjectName(root) || res.Targets[1].ProjectName != "api" {
		t.Fatalf("unexpected project names: %+v", res.Targets)
	}
}

func TestTargetsUsesCanonicalComposeFile(t *testing.T) {
	root := t.TempDir()
	mustWriteFile(t, filepath.Join(root, "compose.yml"))
	mustWriteFile(t, filepath.Join(root, "docker-compose.yml"))

	res, err := Targets(root, 0, nil)
	if err != nil {
		t.Fatalf("Targets: %v", err)
	}
	if len(res.Targets) != 1 {
		t.Fatalf("expected 1 target, got %d", len(res.Targets))
	}
	if got := filepath.Base(res.Targets[0].File); got != "compose.yml" {
		t.Fatalf("expected compose.yml to win precedence, got %s", got)
	}
}

func TestTargetsRejectsNegativeDepth(t *testing.T) {
	if _, err := Targets(t.TempDir(), -1, nil); err == nil {
		t.Fatal("expected error for negative depth")
	}
}

func TestUniqueProjectNameIsStableAndUnique(t *testing.T) {
	sep := string(os.PathSeparator)
	first := uniqueProjectName(filepath.Join(sep, "tmp", "services", "app"))
	second := uniqueProjectName(filepath.Join(sep, "srv", "examples", "app"))
	repeated := uniqueProjectName(filepath.Join(sep, "tmp", "services", "app"))

	if first != repeated {
		t.Fatalf("expected stable project name, got %q and %q", first, repeated)
	}
	if first == second {
		t.Fatalf("expected different project names for different directories, got %q", first)
	}
	if !regexp.MustCompile(`^mdc-[a-z0-9]+(?:-[a-z0-9]+)*-[0-9a-f]+$`).MatchString(first) {
		t.Fatalf("unexpected project name format: %q", first)
	}
}

func TestDefaultProjectNameUsesDirectoryBasename(t *testing.T) {
	if got := defaultProjectName(filepath.Join(string(os.PathSeparator), "tmp", "Manual Demo")); got != "manual-demo" {
		t.Fatalf("expected manual-demo, got %q", got)
	}
}

func TestTargetsDisambiguatesDuplicateProjectNames(t *testing.T) {
	root := t.TempDir()
	mustWriteFile(t, filepath.Join(root, "services", "app", "compose.yaml"))
	mustWriteFile(t, filepath.Join(root, "examples", "app", "compose.yaml"))

	res, err := Targets(root, 2, nil)
	if err != nil {
		t.Fatalf("Targets: %v", err)
	}
	if len(res.Targets) != 2 {
		t.Fatalf("expected 2 targets, got %d", len(res.Targets))
	}
	a, b := res.Targets[0].ProjectName, res.Targets[1].ProjectName
	if a == b {
		t.Fatalf("expected distinct project names, got %q", a)
	}
	if !strings.HasPrefix(a, "mdc-app-") || !strings.HasPrefix(b, "mdc-app-") {
		t.Fatalf("expected hashed duplicate project names, got %q and %q", a, b)
	}
}

func TestTargetsSkipsUnreadableSubdirectories(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root ignores directory permissions")
	}

	root := t.TempDir()
	mustWriteFile(t, filepath.Join(root, "compose.yaml"))
	mustWriteFile(t, filepath.Join(root, "api", "compose.yaml"))
	locked := filepath.Join(root, "locked")
	mustWriteFile(t, filepath.Join(locked, "compose.yaml"))
	if err := os.Chmod(locked, 0o000); err != nil {
		t.Fatalf("chmod: %v", err)
	}
	t.Cleanup(func() { _ = os.Chmod(locked, 0o755) })

	// Depth 1 hits the stat path, depth 2 the ReadDir path.
	for _, depth := range []int{1, 2} {
		res, err := Targets(root, depth, nil)
		if err != nil {
			t.Fatalf("depth %d: unreadable subdir should be skipped: %v", depth, err)
		}
		got := labels(res.Targets)
		sort.Strings(got)
		if strings.Join(got, ",") != ".,api" {
			t.Fatalf("depth %d: expected [., api], got %v", depth, got)
		}
		if len(res.Warnings) == 0 {
			t.Fatalf("depth %d: expected a warning for the skipped directory", depth)
		}
	}
}

func TestTargetsUsesConfiguredProjectNames(t *testing.T) {
	t.Setenv("COMPOSE_PROJECT_NAME", "shell")
	t.Setenv("STAGE", "prod")

	root := t.TempDir()
	write := func(path, content string) {
		path = filepath.Join(root, path)
		mustWriteFile(t, path)
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatalf("write: %v", err)
		}
	}
	write("a/compose.yaml", "name: web-${STAGE}\n")
	write("b/compose.yaml", "name: ignored\n")
	write("b/.env", "COMPOSE_PROJECT_NAME=from-env-file\n")
	write("c/compose.yaml", "name: ${NAME}\n")
	write("c/.env", "NAME=interpolated\n")
	// Matching configured names are the same compose project.
	write("d/compose.yaml", "name: shared\n")
	write("e/compose.yaml", "name: shared\n")
	// A directory name taken by a configured one is made unique.
	write("f/compose.yaml", "name: g\n")
	write("g/compose.yaml", "services: {}\n")

	res, err := Targets(root, 1, nil)
	if err != nil {
		t.Fatalf("Targets: %v", err)
	}
	var names []string
	for _, tg := range res.Targets {
		names = append(names, tg.ProjectName)
	}
	want := []string{"web-prod", "from-env-file", "interpolated", "shared", "shared", "g", uniqueProjectName(filepath.Join(root, "g"))}
	if !slices.Equal(names, want) {
		t.Fatalf("project names = %v, want %v", names, want)
	}

	envFile := filepath.Join(root, "custom.env")
	write("custom.env", "COMPOSE_PROJECT_NAME=custom\n")
	res, err = Targets(filepath.Join(root, "a"), 0, []string{envFile})
	if err != nil {
		t.Fatalf("Targets: %v", err)
	}
	if got := res.Targets[0].ProjectName; got != "custom" {
		t.Fatalf("project name with env file = %q", got)
	}
}
