// Package policy comprueba con tests las políticas del repo que no cubren el
// compilador ni el linter: el Go en uso igual a la directiva toolchain de
// go.mod y el índice de docs de AGENTS.md completo. Solo tiene tests, así
// que entra en `task test` sin una tarea propia (D4 de quality-gate).
//
// Cada regla es una función pura (bytes de entrada, hallazgos de salida) con
// un test de fixtures y otro contra el repo real.
package policy

import (
	"fmt"
	"os"
	"os/exec"
	"path"
	"regexp"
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
