package policy

import (
	"cmp"
	"strings"
	"testing"
)

func TestCheckDockerGo(t *testing.T) {
	// Escenario: quality-gate › Go del Dockerfile fijado › Go desfasado en el Dockerfile
	const gomod = "module example.com/m\n\ngo 1.27.0\n\ntoolchain go1.27.5\n"
	digest := "@sha256:" + strings.Repeat("a", 64)
	tests := []struct {
		name    string
		gomod   string // vacío: el de arriba
		file    string
		wantErr string // vacío: sin error
	}{
		{"coincide", "", "FROM golang:1.27.5-trixie" + digest + " AS build\nFROM build AS test\nFROM gcr.io/distroless/static" + digest + "\n", ""},
		{"otro parche", "", "# imagen\nFROM golang:1.27.4-trixie" + digest + " AS build\n", "línea 2: FROM golang:1.27.4-trixie"},
		{"sin versión", "", "FROM golang:latest" + digest + "\n", "golang:latest"},
		{"solo digest", "", "FROM golang" + digest + "\n", "la imagen de Go tiene que ser golang:1.27.5-…"},
		{"sin golang", "", "FROM scratch\n", ""},
		{"sin directiva toolchain", "module example.com/m\n\ngo 1.27.0\n", "FROM scratch\n", "go.mod no tiene directiva toolchain"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mod := cmp.Or(tt.gomod, gomod)
			err := checkDockerGo([]byte(tt.file), []byte(mod))
			switch {
			case tt.wantErr == "" && err != nil:
				t.Errorf("error inesperado: %v", err)
			case tt.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tt.wantErr)):
				t.Errorf("error = %v, se esperaba que contuviera %q", err, tt.wantErr)
			}
		})
	}
}

func TestRepoDockerGoMatchesToolchain(t *testing.T) {
	// Escenario: quality-gate › Go del Dockerfile fijado › Go desfasado en el Dockerfile
	root := repoRoot(t)
	gomod, err := root.ReadFile("go.mod")
	if err != nil {
		t.Fatal(err)
	}
	dockerfile, err := root.ReadFile("Dockerfile")
	if err != nil {
		t.Fatalf("Dockerfile: %v (lo construye task contract)", err)
	}
	if err := checkDockerGo(dockerfile, gomod); err != nil {
		t.Errorf("Dockerfile: %v", err)
	}
}
