package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {

	// Configurar rutas
	http.HandleFunc("/", inicioHandler)
	http.HandleFunc("/contacto", contactoHandler)
	http.HandleFunc("/acerca-de", acercadeHandler)
	http.HandleFunc("/status", statusHandler)
	http.HandleFunc("/api/version", vesionAppHandler)

	// Puerto preferido por Humbertico
	port := ":80"

	// Correre servidor
	fmt.Printf("Servidor corriendo en http://localhost%s\n", port)
	log.Fatal(http.ListenAndServe(port, nil))

}

// Controladores simples
func inicioHandler(w http.ResponseWriter, r *http.Request) {

	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	fmt.Fprintf(w, "Hola desde mi server http hecho en GO")

}

func contactoHandler(w http.ResponseWriter, r *http.Request) {

	fmt.Fprint(w, "EDGIDIO RANZE LEON FLOREZ")

}

func acercadeHandler(w http.ResponseWriter, r *http.Request) {

	fmt.Fprint(w, "PEVITE")

}

func statusHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"status": "ok", "message": "Servidor funcionando"}`)
}

func vesionAppHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"status": "ok", "version": "Servion de mi app 1.0.0"}`)

}
