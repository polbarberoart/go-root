package policy

import (
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

// JS de terceros guardado en el repo (design de app-seed, D6; viene de D3
// de demo-walking-skeleton en fde-platform): cada fichero de
// apps/*/static/ lleva al lado un manifiesto JSON con su SHA-256.

const goodSHA = "e484d9171a9db30a39c8f16e3d709d4137f3211c659f8e6125816635033d593f"

func vendoredFS(manifest, content string) fstest.MapFS {
	return fstest.MapFS{
		"static/lib.json":       {Data: []byte(manifest)},
		"static/lib-1.0.min.js": {Data: []byte(content)},
	}
}

const goodManifest = `{
  "file": "lib-1.0.min.js",
  "version": "1.0",
  "sources": ["https://example.org/a/lib.min.js", "https://example.net/b/lib.min.js"],
  "sha256": "` + goodSHA + `"
}`

// manifestFor devuelve goodManifest con el SHA-256 de content: los casos
// no copian aquí el htmx real.
func manifestFor(t *testing.T, content string) string {
	t.Helper()
	return strings.Replace(goodManifest, goodSHA, sha256Hex([]byte(content)), 1)
}

func TestCheckVendored(t *testing.T) {
	// Escenario: quality-gate › JS de terceros con checksum › Fichero alterado
	// Escenario: quality-gate › JS de terceros con checksum › Manifiesto incompleto
	const content = "console.log('lib')\n"
	tests := []struct {
		name     string
		fsys     fstest.MapFS
		wantErrs []string // vacío: sin error
	}{
		{"coincide", vendoredFS(manifestFor(t, content), content), nil},
		{"un byte cambiado", vendoredFS(manifestFor(t, content), "console.log('lib!')\n"),
			[]string{"static/lib-1.0.min.js", "no coincide con su SHA-256"}},
		{"fichero que falta", fstest.MapFS{"static/lib.json": {Data: []byte(goodManifest)}},
			[]string{"static/lib-1.0.min.js"}},
		{"checksum mal formado", vendoredFS(strings.Replace(goodManifest, goodSHA, "abc", 1), content),
			[]string{"static/lib.json", "sha256"}},
		{"campo desconocido", vendoredFS(strings.Replace(goodManifest, `"sha256"`, `"sha"`, 1), content),
			[]string{"static/lib.json"}},
		{"sin versión", vendoredFS(strings.Replace(goodManifest, `"version": "1.0",`, "", 1), content),
			[]string{"static/lib.json", "version"}},
		{"un solo origen", vendoredFS(strings.Replace(goodManifest, `, "https://example.net/b/lib.min.js"`, "", 1), content),
			[]string{"static/lib.json", "dos orígenes"}},
		{"fichero fuera de su carpeta", vendoredFS(strings.Replace(goodManifest, `"file": "lib-1.0.min.js"`, `"file": "../x.js"`, 1), content),
			[]string{"static/lib.json", "file"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := checkVendored(tt.fsys, "static/lib.json")
			if len(tt.wantErrs) == 0 {
				if err != nil {
					t.Fatalf("error inesperado: %v", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("sin error; se esperaba uno que contuviera %q", tt.wantErrs)
			}
			for _, want := range tt.wantErrs {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("error = %v; se esperaba que contuviera %q", err, want)
				}
			}
		})
	}
}

// Todo fichero de apps/*/static, también en subcarpetas y de cualquier
// tipo, necesita manifiesto; los .json (manifiestos), el código Go y los
// ficheros ocultos no.
func TestUnmanifestedVendored(t *testing.T) {
	// Escenario: quality-gate › JS de terceros con checksum › Fichero sin manifiesto
	fsys := fstest.MapFS{
		"apps/a/static/lib.json":           {Data: []byte(goodManifest)},
		"apps/a/static/lib-1.0.min.js":     {Data: []byte("x")},
		"apps/a/static/embed.go":           {Data: []byte("package static")},
		"apps/a/static/embed_test.go":      {Data: []byte("package static")},
		"apps/a/static/otra.js":            {Data: []byte("y")},
		"apps/a/static/estilo.css":         {Data: []byte("z")},
		"apps/a/static/mod.mjs":            {Data: []byte("m")},
		"apps/a/static/vendor/sub.min.js":  {Data: []byte("s")},
		"apps/a/static/vendor/sub.json":    {Data: []byte(strings.Replace(goodManifest, "lib-1.0.min.js", "sub.min.js", 1))},
		"apps/a/static/vendor/suelto.js":   {Data: []byte("v")},
		"apps/a/internal/x/no-estatico.js": {Data: []byte("fuera de static")},
		// Ficheros ocultos que crea el sistema (Finder) y que git ignora: no
		// son de terceros y no se sirven.
		"apps/a/static/.DS_Store":        {Data: []byte("finder")},
		"apps/a/static/vendor/.DS_Store": {Data: []byte("finder")},
	}
	got, err := unmanifestedVendored(fsys)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"apps/a/static/estilo.css",
		"apps/a/static/mod.mjs",
		"apps/a/static/otra.js",
		"apps/a/static/vendor/suelto.js",
	}
	if !slices.Equal(got, want) {
		t.Errorf("unmanifestedVendored = %q; se esperaba %q", got, want)
	}
}

// Los manifiestos de subcarpetas también se comprueban.
func TestVendoredManifestsInSubfolders(t *testing.T) {
	fsys := fstest.MapFS{
		"apps/a/static/lib.json":        {Data: []byte(goodManifest)},
		"apps/a/static/vendor/sub.json": {Data: []byte(goodManifest)},
	}
	got, err := vendoredManifests(fsys)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"apps/a/static/lib.json", "apps/a/static/vendor/sub.json"}
	if !slices.Equal(got, want) {
		t.Errorf("vendoredManifests = %q; se esperaba %q", got, want)
	}
}

// Las mismas reglas contra el repo real.

func TestRepoVendoredFilesMatchChecksum(t *testing.T) {
	// Escenario: quality-gate › JS de terceros con checksum › Fichero alterado
	// Escenario: quality-gate › JS de terceros con checksum › Fichero sin manifiesto
	root := repoRoot(t)
	manifests, err := vendoredManifests(root.FS())
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range manifests {
		if err := checkVendored(root.FS(), m); err != nil {
			t.Error(err)
		}
	}
	orphans, err := unmanifestedVendored(root.FS())
	if err != nil {
		t.Fatal(err)
	}
	for _, o := range orphans {
		t.Errorf("%s: JS de terceros sin manifiesto con su SHA-256 (spec quality-gate)", o)
	}
}
