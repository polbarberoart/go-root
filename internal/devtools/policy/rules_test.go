// Package policy comprueba con tests las políticas del repo que no cubren el
// compilador ni el linter: el Go en uso igual a la directiva toolchain de
// go.mod (también el de la imagen golang del Dockerfile), el índice de docs
// de AGENTS.md completo y el JS de terceros con su checksum. Solo tiene
// tests, así que entra en `task test` sin una tarea propia (D4 de
// quality-gate).
//
// Cada regla es una función pura (bytes o un fs.FS de entrada, hallazgos de
// salida) con un test de fixtures y otro contra el repo real.
package policy

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// repoRoot abre la raíz del módulo (la de `go env GOMOD`). Las lecturas a
// través de *os.Root no pueden salir de ella.
func repoRoot(t *testing.T) *os.Root {
	t.Helper()
	out, err := exec.CommandContext(t.Context(), "go", "env", "GOMOD").Output()
	if err != nil {
		t.Fatalf("go env GOMOD: %v", err)
	}
	gomod := strings.TrimSpace(string(out))
	if gomod == "" || gomod == os.DevNull {
		t.Fatal("go env GOMOD no devuelve ningún go.mod")
	}
	root, err := os.OpenRoot(path.Dir(gomod))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = root.Close() })
	return root
}

// trackedFiles devuelve los ficheros versionados, para no recorrer bin/ ni
// .git/.
func trackedFiles(t *testing.T, root *os.Root) []string {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "git", "ls-files", "-z")
	cmd.Dir = root.Name()
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("git ls-files: %v", err)
	}
	return strings.FieldsFunc(string(out), func(r rune) bool { return r == 0 })
}

var toolchainRe = regexp.MustCompile(`(?m)^toolchain\s+(\S+)\s*$`)

// checkToolchain falla si running (runtime.Version()) no es exactamente la
// directiva toolchain de go.mod. go.mod tiene que tenerla: es la que fija el
// parche de Go.
func checkToolchain(gomod []byte, running string) error {
	m := toolchainRe.FindSubmatch(gomod)
	if m == nil {
		return fmt.Errorf("go.mod no tiene directiva toolchain: es la que fija la versión exacta de Go")
	}
	if pinned := string(m[1]); running != pinned {
		return fmt.Errorf("se ejecuta con %s y go.mod fija toolchain %s: instala esa versión (en la CI, go-version de setup-go en .github/workflows/ci.yml)", running, pinned)
	}
	return nil
}

// linkRe encuentra los enlaces Markdown en línea: [texto](destino).
var linkRe = regexp.MustCompile(`\[[^\]]*\]\(([^)\s]+)\)`)

// indexFindings compara los enlaces de AGENTS.md con los ficheros
// versionados (rutas relativas a la raíz). Devuelve, en orden, los .md bajo
// docs/ que ningún enlace nombra y los enlaces relativos cuyo destino no es
// un fichero ni una carpeta versionada. Solo mira enlaces, nunca el texto. Se
// ignoran los enlaces externos (con esquema) y las anclas (#…).
func indexFindings(agents []byte, files []string) []string {
	tracked := make(map[string]bool, len(files))
	for _, f := range files {
		tracked[f] = true
	}
	isDir := func(p string) bool {
		for _, f := range files {
			if strings.HasPrefix(f, p+"/") {
				return true
			}
		}
		return false
	}

	var findings []string
	linked := map[string]bool{}
	for _, m := range linkRe.FindAllSubmatch(agents, -1) {
		target := string(m[1])
		if strings.Contains(target, "://") || strings.HasPrefix(target, "mailto:") || strings.HasPrefix(target, "#") {
			continue
		}
		target, _, _ = strings.Cut(target, "#")
		p := path.Clean(target)
		if !tracked[p] && !isDir(p) {
			findings = append(findings, fmt.Sprintf("AGENTS.md enlaza a %s, que no existe o no está versionado", target))
			continue
		}
		linked[p] = true
	}
	for _, f := range files {
		if strings.HasPrefix(f, "docs/") && path.Ext(f) == ".md" && !linked[f] {
			findings = append(findings, fmt.Sprintf("%s no está en el índice de AGENTS.md", f))
		}
	}
	return findings
}

// sha256Re es un SHA-256 en hexadecimal y en minúscula.
var sha256Re = regexp.MustCompile(`^[0-9a-f]{64}$`)

func sha256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// staticFiles devuelve, ordenados, todos los ficheros bajo apps/*/static,
// también en subcarpetas, salvo los ocultos (.DS_Store de Finder y
// parecidos): git los ignora, la CI no los ve y no se sirven, así que el
// gate no puede fallar por ellos solo en el portátil.
func staticFiles(fsys fs.FS) ([]string, error) {
	dirs, err := fs.Glob(fsys, "apps/*/static")
	if err != nil {
		return nil, err
	}
	var files []string
	for _, dir := range dirs {
		err := fs.WalkDir(fsys, dir, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if !d.IsDir() && !strings.HasPrefix(d.Name(), ".") {
				files = append(files, p)
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	slices.Sort(files)
	return files, nil
}

// vendoredManifests devuelve los manifiestos (.json) de ficheros de
// terceros de las apps, también en subcarpetas de static.
func vendoredManifests(fsys fs.FS) ([]string, error) {
	files, err := staticFiles(fsys)
	if err != nil {
		return nil, err
	}
	var manifests []string
	for _, f := range files {
		if path.Ext(f) == ".json" {
			manifests = append(manifests, f)
		}
	}
	return manifests, nil
}

// vendoredManifest describe un fichero de terceros guardado en el repo: el
// fichero, en la misma carpeta que el manifiesto, su versión, los dos
// orígenes de los que se descargó (tienen que coincidir) y su SHA-256.
type vendoredManifest struct {
	File    string   `json:"file"`
	Version string   `json:"version"`
	Sources []string `json:"sources"`
	SHA256  string   `json:"sha256"`
}

func readVendoredManifest(fsys fs.FS, manifestPath string) (vendoredManifest, error) {
	var m vendoredManifest
	data, err := fs.ReadFile(fsys, manifestPath)
	if err != nil {
		return m, err
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&m); err != nil {
		return m, fmt.Errorf("%s: leer: %w", manifestPath, err)
	}
	switch {
	case m.File == "" || path.Base(m.File) != m.File || strings.HasPrefix(m.File, "."):
		return m, fmt.Errorf("%s: file tiene que ser un nombre de fichero de su misma carpeta", manifestPath)
	case m.Version == "":
		return m, fmt.Errorf("%s: falta version", manifestPath)
	case len(m.Sources) < 2:
		return m, fmt.Errorf("%s: sources necesita al menos dos orígenes que coincidan", manifestPath)
	case !sha256Re.MatchString(m.SHA256):
		return m, fmt.Errorf("%s: sha256 tiene que tener 64 caracteres hexadecimales en minúscula", manifestPath)
	}
	return m, nil
}

// checkVendored comprueba que el fichero de un manifiesto existe y coincide
// con su SHA-256.
func checkVendored(fsys fs.FS, manifestPath string) error {
	m, err := readVendoredManifest(fsys, manifestPath)
	if err != nil {
		return err
	}
	file := path.Join(path.Dir(manifestPath), m.File)
	data, err := fs.ReadFile(fsys, file)
	if err != nil {
		return fmt.Errorf("%s: %w", file, err)
	}
	if got := sha256Hex(data); got != m.SHA256 {
		return fmt.Errorf("%s: no coincide con su SHA-256 de %s (tiene %s)", file, manifestPath, got)
	}
	return nil
}

// unmanifestedVendored devuelve los ficheros de apps/*/static (de
// cualquier tipo y en cualquier subcarpeta) que ningún manifiesto de su
// carpeta nombra. Los manifiestos (.json) y el código Go no lo necesitan.
func unmanifestedVendored(fsys fs.FS) ([]string, error) {
	files, err := staticFiles(fsys)
	if err != nil {
		return nil, err
	}
	manifests, err := vendoredManifests(fsys)
	if err != nil {
		return nil, err
	}
	named := map[string]bool{}
	for _, mp := range manifests {
		m, err := readVendoredManifest(fsys, mp)
		if err != nil {
			return nil, err
		}
		named[path.Join(path.Dir(mp), m.File)] = true
	}
	var orphans []string
	for _, f := range files {
		if ext := path.Ext(f); ext != ".json" && ext != ".go" && !named[f] {
			orphans = append(orphans, f)
		}
	}
	return orphans, nil
}

// fromLine es un FROM de un Dockerfile.
type fromLine struct {
	line int
	ref  string // imagen tal como está escrita: nombre[:etiqueta][@digest]
}

var fromRe = regexp.MustCompile(`(?i)^\s*FROM\s+(?:--\S+\s+)*(\S+)(?:\s+AS\s+(\S+))?`)

// froms devuelve los FROM que nombran una imagen externa: ni scratch ni una
// etapa anterior del mismo Dockerfile (FROM build).
func froms(dockerfile []byte) []fromLine {
	var out []fromLine
	stages := map[string]bool{}
	for i, line := range strings.Split(string(dockerfile), "\n") {
		m := fromRe.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		ref := m[1]
		if !strings.EqualFold(ref, "scratch") && !stages[strings.ToLower(ref)] {
			out = append(out, fromLine{line: i + 1, ref: ref})
		}
		if m[2] != "" {
			stages[strings.ToLower(m[2])] = true
		}
	}
	return out
}

// imageName devuelve el nombre de la imagen de una referencia de FROM, sin
// digest, sin etiqueta y sin los prefijos de Docker Hub: golang,
// golang:1.27.4-trixie@sha256:… y docker.io/library/golang@sha256:… dan
// "golang" (auditoría externa del 28-11-2026, hallazgo 10).
func imageName(ref string) string {
	name, _, _ := strings.Cut(ref, "@")
	if i := strings.LastIndex(name, ":"); i > strings.LastIndex(name, "/") {
		name = name[:i]
	}
	name = strings.TrimPrefix(name, "docker.io/")
	return strings.TrimPrefix(name, "library/")
}

var golangTagRe = regexp.MustCompile(`^(?:docker\.io/)?(?:library/)?golang:(\d+\.\d+\.\d+)(?:-[^@]*)?(?:@|$)`)

// checkDockerGo falla si una imagen golang del Dockerfile no lleva
// exactamente la versión de la directiva toolchain de go.mod: con
// GOTOOLCHAIN=local, un Go anterior compila sin avisar (Go se sube en
// bloque).
func checkDockerGo(dockerfile, gomod []byte) error {
	m := toolchainRe.FindSubmatch(gomod)
	if m == nil {
		return fmt.Errorf("go.mod no tiene directiva toolchain")
	}
	pinned := strings.TrimPrefix(string(m[1]), "go")
	for _, f := range froms(dockerfile) {
		if imageName(f.ref) != "golang" {
			continue
		}
		v := golangTagRe.FindStringSubmatch(f.ref)
		if v == nil || v[1] != pinned {
			return fmt.Errorf("línea %d: FROM %s: la imagen de Go tiene que ser golang:%s-… (toolchain de go.mod)", f.line, f.ref, pinned)
		}
	}
	return nil
}
