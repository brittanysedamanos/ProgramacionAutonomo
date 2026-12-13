package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"inventario-tienda/productos"
	"inventario-tienda/reportes"
	"inventario-tienda/stock"
)

type Respuesta struct {
	Mensaje string `json:"mensaje"`
	Error   string `json:"error,omitempty"`
}

func enviarError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(Respuesta{Error: msg})
}

func main() {
	// Creamos la instancia de nuestro inventario
	inv := productos.NewInventario()

	// Ruta de bienvenida
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		fmt.Fprintln(w, "=== API DEL SISTEMA DE INVENTARIO (POO) ===")
		fmt.Fprintln(w, "Servidor funcionando.")
	})

	// 1. POST /productos/crear
	http.HandleFunc("/productos/crear", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			enviarError(w, http.StatusMethodNotAllowed, "Método no permitido")
			return
		}
		var p struct {
			Sku       string  `json:"sku"`
			Nombre    string  `json:"nombre"`
			Categoria string  `json:"categoria"`
			Precio    float64 `json:"precio"`
			Stock     int     `json:"stock"`
		}
		json.NewDecoder(r.Body).Decode(&p)
		err := inv.AgregarProducto(p.Sku, p.Nombre, p.Categoria, p.Precio, p.Stock)
		if err != nil {
			enviarError(w, http.StatusBadRequest, err.Error())
			return
		}
		json.NewEncoder(w).Encode(Respuesta{Mensaje: "Producto creado"})
	})

	// 2. GET /productos
	http.HandleFunc("/productos", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(inv.ObtenerProductos())
	})

	// 3. POST /servicios/crear (Para demostrar la 2da implementación de la interfaz)
	http.HandleFunc("/servicios/crear", func(w http.ResponseWriter, r *http.Request) {
		var s struct {
			Codigo string  `json:"sku"`
			Nombre string  `json:"nombre"`
			Precio float64 `json:"precio"`
		}
		json.NewDecoder(r.Body).Decode(&s)
		inv.AgregarServicio(s.Codigo, s.Nombre, s.Precio)
		json.NewEncoder(w).Encode(Respuesta{Mensaje: "Servicio agregado"})
	})

	// 4. POST /stock/entrada
	http.HandleFunc("/stock/entrada", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Sku      string `json:"sku"`
			Cantidad int    `json:"cantidad"`
		}
		json.NewDecoder(r.Body).Decode(&req)
		if err := stock.RegistrarEntrada(inv, req.Sku, req.Cantidad); err != nil {
			enviarError(w, http.StatusBadRequest, err.Error())
			return
		}
		json.NewEncoder(w).Encode(Respuesta{Mensaje: "Entrada registrada"})
	})

	// 5. POST /stock/salida
	http.HandleFunc("/stock/salida", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Sku      string `json:"sku"`
			Cantidad int    `json:"cantidad"`
		}
		json.NewDecoder(r.Body).Decode(&req)
		if err := stock.RegistrarSalida(inv, req.Sku, req.Cantidad); err != nil {
			enviarError(w, http.StatusBadRequest, err.Error())
			return
		}
		json.NewEncoder(w).Encode(Respuesta{Mensaje: "Salida registrada"})
	})

	// 6. GET /reportes/valor
	http.HandleFunc("/reportes/valor", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]float64{"valor_total": reportes.ValorTotalInventario(inv)})
	})

	// 7. GET /productos/buscar
	http.HandleFunc("/productos/buscar", func(w http.ResponseWriter, r *http.Request) {
		sku := r.URL.Query().Get("sku")
		p, err := inv.BuscarProducto(sku)
		if err != nil {
			enviarError(w, http.StatusNotFound, err.Error())
			return
		}
		json.NewEncoder(w).Encode(p)
	})

	// 8. DELETE /productos/eliminar
	http.HandleFunc("/productos/eliminar", func(w http.ResponseWriter, r *http.Request) {
		sku := r.URL.Query().Get("sku")
		if err := inv.EliminarProducto(sku); err != nil {
			enviarError(w, http.StatusBadRequest, err.Error())
			return
		}
		json.NewEncoder(w).Encode(Respuesta{Mensaje: "Producto eliminado"})
	})

	log.Println("Servidor corriendo en http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
