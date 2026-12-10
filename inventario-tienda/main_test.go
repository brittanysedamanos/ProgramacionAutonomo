package main

import (
	"inventario-tienda/productos"
	"sync"
	"testing"
)

func TestConcurrenciaAgregarProducto(t *testing.T) {
	var wg sync.WaitGroup
	cantidadGoroutines := 100

	// Lanzamos 100 peticiones al mismo tiempo
	for i := 0; i < cantidadGoroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = productos.AgregarProducto("TEST", "Producto Test", "Test", 10.0, 5)
		}()
	}
	wg.Wait()

	// Verificamos que el Mutex evitó que se duplicara 100 veces
	lista := productos.ObtenerProductosParaJSON()
	contador := 0
	for _, p := range lista {
		if p.SKU() == "TEST" {
			contador++
		}
	}

	if contador > 1 {
		t.Errorf("Fallo de concurrencia: se crearon %d productos duplicados", contador)
	}
}
