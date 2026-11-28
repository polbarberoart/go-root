package policy

import (
	"runtime"
	"slices"
	"strings"
	"testing"
)

func TestCheckToolchain(t *testing.T) {
	// Escenario: quality-gate › Go fijado › Otro parche de Go
	// Escenario: quality-gate › Go fijado › Sin directiva toolchain
	const gomod = "module example.com/m\n\ngo 1.27.0\n\ntoolchain go1.27.4\n"
	tests := []struct {
		name    string
		gomod   string
		running string
		wantErr string // vacío: sin error
	}{
		{"coincide", gomod, "go1.27.4", ""},
		{"otro parche", gomod, "go1.27.0", "se ejecuta con go1.27.0 y go.mod fija toolchain go1.27.4"},
		{"otra minor", gomod, "go1.28.1", "se ejecuta con go1.28.1"},
		{"sin directiva toolchain", "module example.com/m\n\ngo 1.27.0\n", "go1.27.0", "go.mod no tiene directiva toolchain"},
		{"versión de desarrollo", gomod, "devel go1.28-abcdef", "se ejecuta con devel go1.28-abcdef"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := checkToolchain([]byte(tt.gomod), tt.running)
			switch {
			case tt.wantErr == "" && err != nil:
				t.Errorf("error inesperado: %v", err)
			case tt.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tt.wantErr)):
				t.Errorf("error = %v, se esperaba que contuviera %q", err, tt.wantErr)
			}
		})
	}
}

// GOTOOLCHAIN=local no basta: Go acepta cualquier versión que cumpla la
// directiva go y trata toolchain como una preferencia. Este test hace que un
// Go distinto del fijado falle en task check, en el portátil, el hook y la CI.
// Mira los tres go.mod: Go se sube en bloque (docs/base/herramientas.md), y
// uno olvidado pasaba el gate (auditoría externa del 28-11-2026, hallazgo 10).
func TestRepoGoMatchesToolchain(t *testing.T) {
	// Escenario: quality-gate › Go fijado › Otro parche de Go
	root := repoRoot(t)
	for _, mod := range []string{"go.mod", "tools/go.mod", "tools/golangci-lint/go.mod"} {
		data, err := root.ReadFile(mod)
		if err != nil {
			t.Fatal(err)
		}
		if err := checkToolchain(data, runtime.Version()); err != nil {
			t.Errorf("%s: %v", mod, err)
		}
	}
}

func TestIndexFindings(t *testing.T) {
	// Escenario: quality-gate › Índice de docs completo › Documento sin indexar
	// Escenario: quality-gate › Índice de docs completo › Enlace roto
	files := []string{"AGENTS.md", "README.md", "docs/a.md", "docs/sub/b.md", "docs/img.png", "openspec/config.yaml"}
	tests := []struct {
		name   string
		agents string
		want   []string
	}{
		{"índice completo", "| [A](docs/a.md) | x |\n| [B](./docs/sub/b.md#uso) | y |\n", nil},
		{"documento sin indexar", "[A](docs/a.md)\n", []string{"docs/sub/b.md no está en el índice de AGENTS.md"}},
		{"enlace roto", "[A](docs/a.md) [B](docs/sub/b.md) [C](docs/c.md)\n",
			[]string{"AGENTS.md enlaza a docs/c.md, que no existe o no está versionado"}},
		{"enlaces fuera de docs, externos y anclas", "[A](docs/a.md) [B](docs/sub/b.md) [R](README.md) [O](openspec/) [W](https://example.org/x.md) [S](#sección)\n", nil},
		{"sin índice", "", []string{"docs/a.md no está en el índice de AGENTS.md", "docs/sub/b.md no está en el índice de AGENTS.md"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := indexFindings([]byte(tt.agents), files)
			if !slices.Equal(got, tt.want) {
				t.Errorf("indexFindings = %q, se esperaba %q", got, tt.want)
			}
		})
	}
}

func TestRepoDocsIndexComplete(t *testing.T) {
	// Escenario: quality-gate › Índice de docs completo › Documento sin indexar
	// Escenario: quality-gate › Índice de docs completo › Enlace roto
	root := repoRoot(t)
	agents, err := root.ReadFile("AGENTS.md")
	if err != nil {
		t.Fatalf("AGENTS.md: %v (lleva el índice de docs/)", err)
	}
	for _, f := range indexFindings(agents, trackedFiles(t, root)) {
		t.Error(f)
	}
}
