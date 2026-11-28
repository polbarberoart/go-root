// Package static sirve los ficheros estáticos de la app desde el binario.
// Hoy solo htmx, guardado con su checksum (htmx.json; spec quality-gate,
// "JS de terceros con checksum").
package static

import (
	"embed"
	"net/http"
)

// HTMX es el nombre del fichero de htmx. Lleva la versión, así que una
// versión nueva es otra URL y se puede servir con caché inmutable.
const HTMX = "htmx-4.0.0.min.js"

// FS solo contiene los ficheros que se sirven: el manifiesto htmx.json se
// queda fuera del binario.
//
//go:embed htmx-4.0.0.min.js
var FS embed.FS

// Register sirve htmx en GET /static/<HTMX>. Solo ese fichero: sin listado
// del directorio ni otras rutas bajo /static/.
func Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /static/"+HTMX, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		http.ServeFileFS(w, r, FS, HTMX)
	})
}
