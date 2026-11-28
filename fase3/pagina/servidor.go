package main

import (
	"log"
	"net/http"
)

func main() {
	log.Println("Demo de avisos disponible en http://localhost:5173")
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" && r.URL.Path != "/index.html" {
			http.NotFound(w, r)
			return
		}
		http.ServeFile(w, r, "index.html")
	})
	log.Fatal(http.ListenAndServe(":5173", handler))
}
