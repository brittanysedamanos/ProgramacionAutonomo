package reportes

import (
	"inventario-tienda/productos"
)

func ValorTotalInventario() float64 {
	total := 0.0
	for _, p := range productos.ObtenerProductosParaJSON() {
		// p es un *productos.Producto, lo tratamos como interfaz
		var item productos.ItemInventario = p
		total += item.ValorTotal()
	}
	return total
}

func ResumenPorCategoria() map[string]int {
	resumen := make(map[string]int)
	for _, p := range productos.ObtenerProductosParaJSON() {
		resumen[p.Categoria()]++
	}
	return resumen
}

func ListadoBajoStock(minimo int) []string {
	var listado []string
	for _, p := range productos.ObtenerProductosParaJSON() {
		if p.Stock() <= minimo {
			listado = append(listado, p.SKU())
		}
	}
	return listado
}
