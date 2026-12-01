package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type Cliente struct {
	ID             int     `json:"id"`
	Nombre         string  `json:"nombre"`
	Plan           string  `json:"plan"`
	SaldoPendiente float64 `json:"saldo_pendiente"`
}

var clientes = []Cliente{
	{ID: 1, Nombre: "Estudio Creativo Norte", Plan: "Pro", SaldoPendiente: 45.00},
	{ID: 2, Nombre: "Logística Andina C.A.", Plan: "Enterprise", SaldoPendiente: 190.00},
	{ID: 3, Nombre: "Valeria Mendoza", Plan: "Starter", SaldoPendiente: 0.00},
}

func manejarRecursos(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(clientes)
}

func main() {
	http.HandleFunc("/recursos", manejarRecursos)

	fmt.Println("Servidor corriendo en http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
