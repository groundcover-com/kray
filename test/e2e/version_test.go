package e2e

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/groundcover-com/kray/internal/brand"
)

// A binary built without -ldflags, as `go install module@vX.Y.Z` builds it,
// prints the main module version from its build info. A tagged copy of the
// source stands in for the module proxy: go build stamps the tag as the main
// module version, as go install stamps the version that it downloads. A
// version set with -ldflags wins over the build info.
func TestVersionOfABuildWithoutLinkerFlags(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the binary twice")
	}
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed; go build stamps the module version from git")
	}
	const tag = "v0.9.9"
	env := buildEnv()
	src := sourceCopy(t, env)
	for _, args := range [][]string{{"init", "-q"}, {"add", "-A"}, {"commit", "-q", "-m", "source"}, {"tag", tag}} {
		runIn(t, src, env, "git", args...)
	}
	bin := filepath.Join(t.TempDir(), brand.Name)

	runIn(t, src, env, "go", "build", "-o", bin, ".")
	if got, want := versionOf(t, bin), brand.Name+" "+tag; got != want {
		t.Errorf("without -ldflags: got %q, want %q", got, want)
	}

	const linked = "v7.7.7-linked"
	pkg := strings.TrimSpace(runIn(t, src, env, "go", "list", "./internal/brand"))
	runIn(t, src, env, "go", "build", "-ldflags", "-X "+pkg+".Version="+linked, "-o", bin, ".")
	if got, want := versionOf(t, bin), brand.Name+" "+linked; got != want {
		t.Errorf("with -ldflags: got %q, want %q", got, want)
	}
}

// buildEnv is the environment for git and go in the copy. It drops GIT_*
// variables (a git hook sets GIT_DIR, which points at the real repository)
// and the user's git config and GOFLAGS, so that the build is the same on
// every machine.
func buildEnv() []string {
	var env []string
	for _, kv := range os.Environ() {
		if strings.HasPrefix(kv, "GIT_") || strings.HasPrefix(kv, "GOFLAGS=") {
			continue
		}
		env = append(env, kv)
	}
	return append(env,
		"GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_NOSYSTEM=1",
		"GIT_AUTHOR_NAME=test", "GIT_AUTHOR_EMAIL=test@example.invalid",
		"GIT_COMMITTER_NAME=test", "GIT_COMMITTER_EMAIL=test@example.invalid",
		"GOFLAGS=-buildvcs=true",
	)
}

// sourceCopy copies go.mod, go.sum and the Go and embedded files of the
// module packages that the binary is built from into a new directory.
func sourceCopy(t *testing.T, env []string) string {
	t.Helper()
	root := repoRoot(t)
	const format = `{{if .Module}}{{if .Module.Main}}{{.Dir}}{{range .GoFiles}}|{{.}}{{end}}{{range .EmbedFiles}}|{{.}}{{end}}{{end}}{{end}}`
	files := []string{"go.mod", "go.sum"}
	for _, line := range strings.Split(runIn(t, root, env, "go", "list", "-deps", "-f", format, "."), "\n") {
		parts := strings.Split(strings.TrimSpace(line), "|")
		if parts[0] == "" {
			continue
		}
		rel, err := filepath.Rel(root, parts[0])
		if err != nil || strings.HasPrefix(rel, "..") {
			t.Fatalf("package directory %s is not in %s", parts[0], root)
		}
		for _, f := range parts[1:] {
			files = append(files, filepath.Join(rel, f))
		}
	}
	dst := t.TempDir()
	for _, f := range files {
		b, err := os.ReadFile(filepath.Join(root, f))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(filepath.Join(dst, filepath.Dir(f)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dst, f), b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dst
}

func runIn(t *testing.T, dir string, env []string, name string, args ...string) string {
	t.Helper()
	cmd := exec.Command(name, args...)
	cmd.Dir, cmd.Env = dir, env
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("%s %v: %v\n%s", name, args, err, stderr.String())
	}
	return string(out)
}

func versionOf(t *testing.T, bin string) string {
	t.Helper()
	out, err := exec.Command(bin, "version").Output()
	if err != nil {
		t.Fatalf("%s version: %v", brand.Name, err)
	}
	return strings.TrimSpace(string(out))
}
