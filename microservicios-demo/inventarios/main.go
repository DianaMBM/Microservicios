package main

import (
	"encoding/json"
	"net/http"
)

type Producto struct {
	ID       int    `json:"id"`
	Nombre   string `json:"producto"`
	Cantidad int    `json:"cantidad"`
}

func inventarioHandler(w http.ResponseWriter, r *http.Request) {
	productos := []Producto{
		{ID: 1, Nombre: "Laptop", Cantidad: 5},
		{ID: 2, Nombre: "Mouse", Cantidad: 20},
		{ID: 3, Nombre: "Teclado", Cantidad: 15},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(productos)
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"status":"ok"}`))
}

func main() {
	http.HandleFunc("/inventarios", inventarioHandler)
	http.HandleFunc("/health", healthHandler)
	http.ListenAndServe(":3003", nil)
}
