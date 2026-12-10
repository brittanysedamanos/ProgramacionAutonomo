package main

import (
	"encoding/json"
	"fmt" // <-- Agregado para el mensaje de bienvenida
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

// Función auxiliar para enviar errores en JSON
func enviarError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(Respuesta{Error: msg})
}

func main() {
	// 0. Ruta raíz (Bienvenida para el navegador)
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// Si la ruta es exactamente "/", mostramos el texto. Si no, es un 404.
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		fmt.Fprintln(w, "=== API DEL SISTEMA DE INVENTARIO ===")
		fmt.Fprintln(w, "Servidor funcionando correctamente.")
		fmt.Fprintln(w, "Servicios disponibles:")
		fmt.Fprintln(w, "- GET /productos")
		fmt.Fprintln(w, "- POST /productos/crear")
		fmt.Fprintln(w, "- GET /productos/buscar?sku=A001")
		fmt.Fprintln(w, "- DELETE /productos/eliminar?sku=A001")
		fmt.Fprintln(w, "- POST /stock/entrada")
		fmt.Fprintln(w, "- POST /stock/salida")
		fmt.Fprintln(w, "- GET /reportes/valor")
		fmt.Fprintln(w, "- GET /reportes/categorias")
	})

	// 1. GET /productos (Listar)
	http.HandleFunc("/productos", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method != http.MethodGet {
			enviarError(w, http.StatusMethodNotAllowed, "Método no permitido")
			return
		}
		json.NewEncoder(w).Encode(productos.ObtenerProductosParaJSON())
	})

	// 2. POST /productos (Crear)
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
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
			enviarError(w, http.StatusBadRequest, "JSON inválido")
			return
		}
		err := productos.AgregarProducto(p.Sku, p.Nombre, p.Categoria, p.Precio, p.Stock)
		if err != nil {
			enviarError(w, http.StatusBadRequest, err.Error())
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(Respuesta{Mensaje: "Producto creado exitosamente"})
	})

	// 3. GET /productos/buscar?sku=A001
	http.HandleFunc("/productos/buscar", func(w http.ResponseWriter, r *http.Request) {
		sku := r.URL.Query().Get("sku")
		p, err := productos.BuscarProducto(sku)
		if err != nil {
			enviarError(w, http.StatusNotFound, err.Error())
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(p)
	})

	// 4. DELETE /productos/eliminar?sku=A001
	http.HandleFunc("/productos/eliminar", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			enviarError(w, http.StatusMethodNotAllowed, "Método no permitido")
			return
		}
		sku := r.URL.Query().Get("sku")
		if err := productos.EliminarProducto(sku); err != nil {
			enviarError(w, http.StatusBadRequest, err.Error())
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(Respuesta{Mensaje: "Producto eliminado correctamente"})
	})

	// 5. POST /stock/entrada
	http.HandleFunc("/stock/entrada", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			enviarError(w, http.StatusMethodNotAllowed, "Método no permitido")
			return
		}
		var req struct {
			Sku      string `json:"sku"`
			Cantidad int    `json:"cantidad"`
		}
		json.NewDecoder(r.Body).Decode(&req)
		if err := stock.RegistrarEntrada(req.Sku, req.Cantidad); err != nil {
			enviarError(w, http.StatusBadRequest, err.Error())
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(Respuesta{Mensaje: "Entrada de stock registrada"})
	})

	// 6. POST /stock/salida
	http.HandleFunc("/stock/salida", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			enviarError(w, http.StatusMethodNotAllowed, "Método no permitido")
			return
		}
		var req struct {
			Sku      string `json:"sku"`
			Cantidad int    `json:"cantidad"`
		}
		json.NewDecoder(r.Body).Decode(&req)
		if err := stock.RegistrarSalida(req.Sku, req.Cantidad); err != nil {
			enviarError(w, http.StatusBadRequest, err.Error())
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(Respuesta{Mensaje: "Salida de stock registrada"})
	})

	// 7. GET /reportes/valor
	http.HandleFunc("/reportes/valor", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]float64{"valor_total": reportes.ValorTotalInventario()})
	})

	// 8. GET /reportes/categorias
	http.HandleFunc("/reportes/categorias", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(reportes.ResumenPorCategoria())
	})

	log.Println("Servidor corriendo en http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
