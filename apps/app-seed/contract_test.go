//go:build contract

// Package appseed_test comprueba la imagen de app-seed desde fuera, con el
// contenedor en marcha (design D2 a D4 de image-contract-docker). Solo cubre
// lo que no ven los tests de platform/ ni los de la app: que la imagen
// arranca y sirve, el puerto desde fuera del contenedor, las señales con la
// app como PID 1 y el usuario. Cada fallo nombra entre corchetes el
// requisito que incumple. Se ejecuta con task contract, que construye la
// imagen antes.
package appseed_test

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/polbarberoart/go-root/platform/pgtest"
)

// containerPort es el PORT de la app dentro del contenedor. Se publica en un
// puerto libre del 127.0.0.1 del host.
const containerPort = "18080"

func TestImageRunsAsNonRoot(t *testing.T) {
	// Escenario: image-contract › Imagen sin root › Usuario
	const req = "Imagen sin root"
	out, err := exec.CommandContext(t.Context(), "docker", "image", "inspect", "--format", "{{.Config.User}}", image(t)).Output() //nolint:gosec // G204: la imagen la fija task contract
	if err != nil {
		t.Fatalf("docker image inspect: %v", err)
	}
	user := strings.TrimSpace(string(out))
	uid, _, _ := strings.Cut(user, ":")
	if user == "" || uid == "root" || uid == "0" {
		t.Errorf("[%s] el usuario de la imagen es %q, quiero uno que no sea root", req, user)
	}
}

func TestImageServesAndStops(t *testing.T) {
	// Escenario: image-contract › Escucha en PORT › Puerto asignado
	// Escenario: quality-gate › Contrato de la imagen en el gate › Contenedor que incumple el contrato
	c := startServe(t, "200ms")

	if code, _ := c.get(t, "/readyz"); code != http.StatusOK {
		t.Errorf("[Disponibilidad para recibir tráfico] /readyz = %d, quiero 200", code)
	}
	code, page := c.get(t, "/")
	if code != http.StatusOK || !strings.Contains(page, "Hola, Ada Seed") {
		t.Errorf("[Saludo al usuario de la BD] / = %d, quiero 200 con \"Hola, Ada Seed\":\n%s", code, page)
	}
	m := scriptSrc.FindStringSubmatch(page)
	if m == nil {
		t.Fatalf("[Fragmento con htmx] la página no carga ningún script:\n%s", page)
	}
	if code, _ := c.get(t, m[1]); code != http.StatusOK {
		t.Errorf("[htmx servido por la app con su versión fijada] %s = %d, quiero 200", m[1], code)
	}

	c.signal(t)
	if code := c.wait(t, 10*time.Second); code != 0 {
		t.Errorf("[Apagado ordenado] tras SIGTERM, código de salida = %d, quiero 0", code)
	}
}

// Con la app como PID 1, el kernel no aplica la acción por defecto de una
// señal: la segunda solo la termina porque server.Run deja de capturarlas
// tras la primera.
func TestImageSecondSignalExitsAtOnce(t *testing.T) {
	// Escenario: image-contract › Apagado ordenado › Segunda señal
	const req = "Apagado ordenado"
	c := startServe(t, "10s")

	c.signal(t)
	// /readyz a 503: la app ya está en el apagado.
	for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(50 * time.Millisecond) {
		if code, _, err := c.tryGet(t, "/readyz"); err == nil && code == http.StatusServiceUnavailable {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("[%s] /readyz no pasó a 503 tras SIGTERM", req)
		}
	}

	// server.Run deja de capturar en una goroutine al empezar el apagado: si
	// la segunda señal llegara antes, se perdería. Se repite hasta que el
	// contenedor sale, para que el test no dependa de ese instante.
	tick := time.NewTicker(200 * time.Millisecond)
	defer tick.Stop()
	timeout := time.After(2 * time.Second) // muy por debajo de SHUTDOWN_DELAY=10s
	for {
		c.signal(t)
		select {
		case <-c.exited:
			if c.code == 0 {
				t.Errorf("[%s] salida por la segunda señal con código 0, quiero distinto de 0", req)
			}
			return
		case <-timeout:
			t.Fatalf("[%s] la segunda señal no terminó el contenedor en 2 s", req)
		case <-tick.C:
		}
	}
}

var scriptSrc = regexp.MustCompile(`<script src="([^"]+)"`)

// image es la imagen a probar. Sin ella el test falla: nunca se salta.
func image(t *testing.T) string {
	t.Helper()
	img := os.Getenv("CONTRACT_IMAGE")
	if img == "" {
		t.Fatal("falta CONTRACT_IMAGE con la imagen a probar: ejecuta task contract, que la construye")
	}
	return img
}

// composeNetwork es la red del Postgres del compose: el contenedor llega a
// él como db:5432 (D3). Se busca desde el contenedor para no depender del
// nombre de la carpeta del repo, que da nombre a la red.
func composeNetwork(t *testing.T) string {
	t.Helper()
	id, err := exec.CommandContext(t.Context(), "docker", "compose", "ps", "-q", "db").Output()
	if err != nil || len(bytes.TrimSpace(id)) == 0 {
		t.Fatalf("no encuentro el Postgres del compose: ejecuta task db:up (%v)", err)
	}
	out, err := exec.CommandContext(t.Context(), "docker", "inspect", "--format", //nolint:gosec // G204: id lo devuelve docker compose
		"{{range $k, $v := .NetworkSettings.Networks}}{{$k}}\n{{end}}", string(bytes.TrimSpace(id))).Output()
	if err != nil {
		t.Fatalf("docker inspect: %v", err)
	}
	network, _, _ := strings.Cut(strings.TrimSpace(string(out)), "\n")
	return network
}

// migratedEnv crea una BD propia del test, la migra con la imagen y
// devuelve el entorno para serve.
func migratedEnv(t *testing.T, network string) map[string]string {
	t.Helper()
	if os.Getenv("TEST_DATABASE_URL") != "" {
		t.Fatal("el test de contrato usa el Postgres del compose (db:5432 en su red): ejecútalo sin TEST_DATABASE_URL")
	}
	u, err := url.Parse(pgtest.New(t))
	if err != nil {
		t.Fatal(err)
	}
	u.Host = "db:5432" // pgtest la crea por 127.0.0.1; el contenedor la ve por la red del compose
	env := map[string]string{"APP_ENV": "local", "DATABASE_URL": u.String()}
	m := run(t, network, env, "migrate")
	if code := m.wait(t, 60*time.Second); code != 0 {
		t.Fatalf("[Subcomando migrate] migrate en la imagen terminó con código %d", code)
	}
	return env
}

// startServe migra una BD nueva y arranca serve con ese SHUTDOWN_DELAY;
// vuelve cuando /healthz responde por el puerto publicado.
func startServe(t *testing.T, shutdownDelay string) *container {
	t.Helper()
	network := composeNetwork(t)
	env := migratedEnv(t, network)
	env["PORT"] = containerPort
	env["SHUTDOWN_DELAY"] = shutdownDelay
	env["SHUTDOWN_TIMEOUT"] = "5s"
	c := run(t, network, env, "serve")

	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		select {
		case <-c.exited:
			t.Fatalf("serve terminó al arrancar con código %d", c.code)
		default:
		}
		if c.addr == "" {
			c.addr = c.publishedAddr(t)
		}
		if c.addr != "" {
			if code, _, err := c.tryGet(t, "/healthz"); err == nil && code == http.StatusOK {
				return c
			}
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatalf("[Escucha en PORT] serve no respondió en /healthz por el puerto publicado (%q) en 30 s", c.addr)
	return nil
}

type container struct {
	name   string
	addr   string        // host:puerto publicado en el host; vacío hasta que docker lo asigna
	out    *bytes.Buffer // solo se lee cuando el contenedor ha terminado: cmd.Wait la deja completa
	exited chan struct{}
	code   int
}

// run arranca el contenedor con docker run, sin esperar. El código de
// salida de docker run es el del contenedor.
func run(t *testing.T, network string, env map[string]string, args ...string) *container {
	t.Helper()
	c := &container{
		name:   fmt.Sprintf("app-seed-contract-%d", time.Now().UnixNano()),
		out:    &bytes.Buffer{},
		exited: make(chan struct{}),
	}
	dargs := []string{"run", "--rm", "--name", c.name, "--network", network, "-p", "127.0.0.1::" + containerPort}
	for k, v := range env {
		dargs = append(dargs, "-e", k+"="+v)
	}
	dargs = append(dargs, image(t))
	dargs = append(dargs, args...)
	cmd := exec.Command("docker", dargs...) //nolint:gosec,noctx // G204: argumentos del propio test; sin contexto, porque el contenedor se para con docker kill y se espera su código
	cmd.Stdout, cmd.Stderr = c.out, c.out
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	go func() {
		_ = cmd.Wait()
		c.code = cmd.ProcessState.ExitCode()
		close(c.exited)
	}()
	t.Cleanup(func() {
		// t.Context() ya está cancelado en el Cleanup. Se repite el rm por si
		// docker aún no había creado el contenedor; si no sale, se mata el
		// docker run para no colgar el test.
		for range 10 {
			_ = exec.Command("docker", "rm", "-f", c.name).Run() //nolint:gosec,noctx // G204: name lo genera el test; sin contexto: el del test ya está cancelado
			select {
			case <-c.exited:
			case <-time.After(time.Second):
				continue
			}
			break
		}
		select {
		case <-c.exited:
		default:
			_ = cmd.Process.Kill()
			<-c.exited
		}
		if t.Failed() {
			t.Logf("salida de %s %v:\n%s", c.name, args, c.out)
		}
	})
	return c
}

// publishedAddr devuelve el host:puerto del host al que docker publicó
// containerPort, o "" si aún no lo ha hecho.
func (c *container) publishedAddr(t *testing.T) string {
	t.Helper()
	out, err := exec.CommandContext(t.Context(), "docker", "port", c.name, containerPort+"/tcp").Output() //nolint:gosec // G204: name lo genera el test
	if err != nil {
		return ""
	}
	addr, _, _ := strings.Cut(strings.TrimSpace(string(out)), "\n")
	return addr
}

func (c *container) tryGet(t *testing.T, path string) (int, string, error) {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "http://"+c.addr+path, nil)
	if err != nil {
		return 0, "", err
	}
	resp, err := (&http.Client{Timeout: 5 * time.Second}).Do(req)
	if err != nil {
		return 0, "", err
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(resp.Body)
	return resp.StatusCode, string(body), err
}

func (c *container) get(t *testing.T, path string) (int, string) {
	t.Helper()
	code, body, err := c.tryGet(t, path)
	if err != nil {
		t.Fatalf("GET %s: %v", path, err)
	}
	return code, body
}

// signal envía SIGTERM al proceso de la app (PID 1 del contenedor).
func (c *container) signal(t *testing.T) {
	t.Helper()
	if out, err := exec.CommandContext(t.Context(), "docker", "kill", "--signal", "SIGTERM", c.name).CombinedOutput(); err != nil { //nolint:gosec // G204: name lo genera el test
		t.Fatalf("docker kill: %v\n%s", err, out)
	}
}

// wait espera a que el contenedor termine y devuelve su código.
func (c *container) wait(t *testing.T, within time.Duration) int {
	t.Helper()
	select {
	case <-c.exited:
		return c.code
	case <-time.After(within):
		t.Fatalf("el contenedor no terminó en %v", within)
		return -1
	}
}
