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
	// Creamos la instancia de nuestro inventario (POO)
	inv := productos.NewInventario()

	// Ruta de bienvenida (Interfaz visual en HTML para el navegador)
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// Si la ruta no es exactamente la raíz, devolvemos 404
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprintf(w, `
		<!DOCTYPE html>
		<html lang="es">
		<head>
			<meta charset="UTF-8">
			<title>API Inventario de Tienda</title>
			<style>
				body { font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif; background-color: #eef2f5; color: #333; padding: 40px; margin: 0; }
				.container { max-width: 800px; margin: auto; background: white; padding: 30px; border-radius: 10px; box-shadow: 0 4px 8px rgba(0,0,0,0.1); }
				h1 { color: #2c3e50; border-bottom: 2px solid #3498db; padding-bottom: 10px; }
				h3 { color: #2980b9; margin-top: 30px; }
				ul { list-style-type: none; padding: 0; }
				li { background: #f8f9fa; margin-bottom: 10px; padding: 12px; border-left: 4px solid #3498db; border-radius: 4px; display: flex; align-items: center; }
				code { background: #e74c3c; color: white; padding: 3px 8px; border-radius: 4px; font-weight: bold; margin-right: 15px; font-size: 0.9em;}
				.ruta { font-family: monospace; font-size: 1.1em; color: #2c3e50; }
			</style>
		</head>
		<body>
			<div class="container">
				<h1> Servidor de Inventario Funcionando</h1>
				<p>Bienvenido a la API desarrollada en Go con Programación Orientada a Objetos </p>
				
				<h3>Servicios disponibles:</h3>
				<ul>
					<li><code>GET</code> <span class="ruta">/productos</span> (Listar todos los productos)</li>
					<li><code>POST</code> <span class="ruta">/productos/crear</span> (Crear un producto)</li>
					<li><code>GET</code> <span class="ruta">/productos/buscar?sku=A001</span> (Buscar por SKU)</li>
					<li><code>DELETE</code> <span class="ruta">/productos/eliminar?sku=A001</span> (Eliminar producto)</li>
					<li><code>POST</code> <span class="ruta">/servicios/crear</span> (Crear un servicio)</li>
					<li><code>POST</code> <span class="ruta">/stock/entrada</span> (Registrar entrada)</li>
					<li><code>POST</code> <span class="ruta">/stock/salida</span> (Registrar salida)</li>
					<li><code>GET</code> <span class="ruta">/reportes/valor</span> (Valor total del inventario)</li>
				</ul>
			</div>
		</body>
		</html>
		`)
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
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
			enviarError(w, http.StatusBadRequest, "JSON inválido")
			return
		}
		err := inv.AgregarProducto(p.Sku, p.Nombre, p.Categoria, p.Precio, p.Stock)
		if err != nil {
			enviarError(w, http.StatusBadRequest, err.Error())
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(Respuesta{Mensaje: "Producto creado exitosamente"})
	})

	// 2. GET /productos
	http.HandleFunc("/productos", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(inv.ObtenerProductos())
	})

	// 3. POST /servicios/crear (Para probar la 2da implementación de la interfaz)
	http.HandleFunc("/servicios/crear", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			enviarError(w, http.StatusMethodNotAllowed, "Método no permitido")
			return
		}
		var s struct {
			Codigo string  `json:"sku"`
			Nombre string  `json:"nombre"`
			Precio float64 `json:"precio"`
		}
		if err := json.NewDecoder(r.Body).Decode(&s); err != nil {
			enviarError(w, http.StatusBadRequest, "JSON inválido")
			return
		}
		inv.AgregarServicio(s.Codigo, s.Nombre, s.Precio)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(Respuesta{Mensaje: "Servicio agregado exitosamente"})
	})

	// 4. POST /stock/entrada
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
		if err := stock.RegistrarEntrada(inv, req.Sku, req.Cantidad); err != nil {
			enviarError(w, http.StatusBadRequest, err.Error())
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(Respuesta{Mensaje: "Entrada de stock registrada"})
	})

	// 5. POST /stock/salida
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
		if err := stock.RegistrarSalida(inv, req.Sku, req.Cantidad); err != nil {
			enviarError(w, http.StatusBadRequest, err.Error())
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(Respuesta{Mensaje: "Salida de stock registrada"})
	})

	// 6. GET /reportes/valor
	http.HandleFunc("/reportes/valor", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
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
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(p)
	})

	// 8. DELETE /productos/eliminar
	http.HandleFunc("/productos/eliminar", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			enviarError(w, http.StatusMethodNotAllowed, "Método no permitido")
			return
		}
		sku := r.URL.Query().Get("sku")
		if err := inv.EliminarProducto(sku); err != nil {
			enviarError(w, http.StatusBadRequest, err.Error())
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(Respuesta{Mensaje: "Producto eliminado correctamente"})
	})

	log.Println("Servidor corriendo en http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
