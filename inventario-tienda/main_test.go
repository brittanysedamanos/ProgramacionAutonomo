package main

import (
	"inventario-tienda/productos"
	"sync"
	"testing"
)

func TestConcurrenciaInventario(t *testing.T) {
	inv := productos.NewInventario()
	var wg sync.WaitGroup
	cantidad := 100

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

	if contador > 1 {
		t.Errorf("Fallo: se crearon %d productos duplicados", contador)
	}
}
