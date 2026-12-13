package reportes

import (
	"inventario-tienda/productos"
)

func ValorTotalInventario(inv *productos.Inventario) float64 {
	total := 0.0
	for _, item := range inv.ObtenerItemsInventario() {
		total += item.ValorTotal()
	}
	return total
}

func ResumenPorCategoria(inv *productos.Inventario) map[string]int {
	resumen := make(map[string]int)
	for _, item := range inv.ObtenerItemsInventario() {
		resumen[item.SKU()]++
	}
	return resumen
}
