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

// --- Estructuras para respuestas JSON ---
type Respuesta struct {
	Mensaje string `json:"mensaje"`
	Error   string `json:"error,omitempty"`
}

func main() {
	// 1. Servicio: Listar todos los productos (GET /productos)
	http.HandleFunc("/productos", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			json.NewEncoder(w).Encode(Respuesta{Error: "Método no permitido"})
			return
		}
		// Asumiendo que tienes una función así en productos
		prods := productos.ObtenerProductosParaJSON()
		json.NewEncoder(w).Encode(prods)
	})

	// 2. Servicio: Crear un producto (POST /productos)
	http.HandleFunc("/productos/crear", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			json.NewEncoder(w).Encode(Respuesta{Error: "Método no permitido"})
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
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(Respuesta{Error: "JSON inválido"})
			return
		}
		err := productos.AgregarProducto(p.Sku, p.Nombre, p.Categoria, p.Precio, p.Stock)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(Respuesta{Error: err.Error()})
			return
		}
		json.NewEncoder(w).Encode(Respuesta{Mensaje: "Producto creado exitosamente"})
	})

	// 3. Servicio: Buscar producto por SKU (GET /productos/buscar?sku=A001)
	http.HandleFunc("/productos/buscar", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		sku := r.URL.Query().Get("sku")
		if sku == "" {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(Respuesta{Error: "SKU requerido"})
			return
		}
		// ... lógica para buscar y devolver JSON
		json.NewEncoder(w).Encode(Respuesta{Mensaje: "Aquí va el producto " + sku})
	})

	// 4. Servicio: Registrar Entrada de Stock (POST /stock/entrada)
	http.HandleFunc("/stock/entrada", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		var req struct {
			Sku      string `json:"sku"`
			Cantidad int    `json:"cantidad"`
		}
		json.NewDecoder(r.Body).Decode(&req)
		err := stock.RegistrarEntrada(req.Sku, req.Cantidad)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(Respuesta{Error: err.Error()})
			return
		}
		json.NewEncoder(w).Encode(Respuesta{Mensaje: "Entrada registrada"})
	})

	// 5. Servicio: Registrar Salida de Stock (POST /stock/salida)
	http.HandleFunc("/stock/salida", func(w http.ResponseWriter, r *http.Request) {
		// ... similar al anterior, llamando a stock.RegistrarSalida
	})

	// 6. Servicio: Reporte de Valor Total (GET /reportes/valor)
	http.HandleFunc("/reportes/valor", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		valor := reportes.ValorTotalInventario()
		json.NewEncoder(w).Encode(map[string]float64{"valor_total": valor})
	})

	// 7. Servicio: Reporte por Categoría (GET /reportes/categorias)
	http.HandleFunc("/reportes/categorias", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		resumen := reportes.ResumenPorCategoria()
		json.NewEncoder(w).Encode(resumen)
	})

	// 8. Servicio: Eliminar Producto (DELETE /productos/eliminar?sku=A001)
	http.HandleFunc("/productos/eliminar", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method != http.MethodDelete {
			w.WriteHeader(http.StatusMethodNotAllowed)
			json.NewEncoder(w).Encode(Respuesta{Error: "Método no permitido"})
			return
		}
		sku := r.URL.Query().Get("sku")
		err := productos.EliminarProducto(sku)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(Respuesta{Error: err.Error()})
			return
		}
		json.NewEncoder(w).Encode(Respuesta{Mensaje: "Producto eliminado"})
	})

	fmt.Println("Servidor corriendo en http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
