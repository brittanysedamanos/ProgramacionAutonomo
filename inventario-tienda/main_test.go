package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"inventario-tienda/productos"
)

// ==========================================
// 1. PRUEBAS UNITARIAS (Lógica de negocio)
// ==========================================
func TestUnitarioAgregarProducto(t *testing.T) {
	inv := productos.NewInventario()

	// Caso de éxito
	err := inv.AgregarProducto("P001", "Cuaderno", "Papeleria", 2.5, 10)
	if err != nil {
		t.Errorf("Se esperaba que el producto se creara sin errores, pero falló: %v", err)
	}

	// Caso de error (precio negativo)
	err = inv.AgregarProducto("P002", "Lápiz", "Papeleria", -1.0, 5)
	if err == nil {
		t.Error("Se esperaba un error por precio negativo, pero no ocurrió")
	}
}

// ==========================================
// 2. PRUEBAS DE SERVICIOS CON NET/HTTP/HTTPTEST
// ==========================================
func TestServicioCrearProductoHTTP(t *testing.T) {
	inv := productos.NewInventario()

	// Creamos el cuerpo de la petición (el JSON)
	body := []byte(`{"sku":"H001","nombre":"Prueba HTTP","categoria":"Test","precio":10.0,"stock":5}`)
	req, err := http.NewRequest("POST", "/productos/crear", bytes.NewBuffer(body))
	if err != nil {
		t.Fatal(err)
	}

	// Usamos httptest para simular la grabación de la respuesta
	rr := httptest.NewRecorder()

	// Creamos un handler de prueba (simulando la lógica que está en el main)
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var p struct {
			Sku       string  `json:"sku"`
			Nombre    string  `json:"nombre"`
			Categoria string  `json:"categoria"`
			Precio    float64 `json:"precio"`
			Stock     int     `json:"stock"`
		}
		json.NewDecoder(r.Body).Decode(&p)
		inv.AgregarProducto(p.Sku, p.Nombre, p.Categoria, p.Precio, p.Stock)
		w.WriteHeader(http.StatusOK)
	})

	// Servimos la petición
	handler.ServeHTTP(rr, req)

	// Verificamos que el código de respuesta sea 200 (OK)
	if status := rr.Code; status != http.StatusOK {
		t.Errorf("El servidor devolvió un código erróneo: se obtuvo %v, se esperaba %v", status, http.StatusOK)
	}
}

// ==========================================
// 3. ESCENARIO DE ACEPTACIÓN (Flujo de usuario)
// ==========================================
func TestEscenarioAceptacion(t *testing.T) {
	inv := productos.NewInventario()

	// PASO 1: El usuario crea un producto
	err := inv.AgregarProducto("A001", "Cuaderno Universitario", "Papeleria", 3.5, 20)
	if err != nil {
		t.Fatalf("Paso 1 falló: no se pudo crear el producto")
	}

	// PASO 2: El usuario lo busca por su SKU
	prod, err := inv.BuscarProducto("A001")
	if err != nil {
		t.Fatalf("Paso 2 falló: no se encontró el producto")
	}

	// PASO 3: El usuario modifica el stock (simulando una venta)
	err = inv.ModificarStock("A001", -3)
	if err != nil {
		t.Fatalf("Paso 3 falló: no se pudo modificar el stock")
	}

	// VERIFICACIÓN FINAL: El stock debe ser 17
	if prod.Stock() != 17 {
		t.Errorf("El stock final es incorrecto. Se esperaba 17, se obtuvo %d", prod.Stock())
	}
}

// ==========================================
// 4. PRUEBA DE CONCURRENCIA (go test -race)
// ==========================================
func TestConcurrenciaInventario(t *testing.T) {
	inv := productos.NewInventario()
	var wg sync.WaitGroup
	cantidad := 100 // 100 usuarios intentando al mismo tiempo

	for i := 0; i < cantidad; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = inv.AgregarProducto("TEST", "Producto Test", "Test", 10.0, 5)
		}()
	}
	wg.Wait()

	lista := inv.ObtenerProductos()
	contador := 0
	for _, p := range lista {
		if p.SKU() == "TEST" {
			contador++
		}
	}

	// Como el Mutex protege los datos, solo debe haberse creado 1 vez, a pesar de las 100 peticiones
	if contador > 1 {
		t.Errorf("Fallo de concurrencia: se crearon %d productos duplicados", contador)
	}
}
