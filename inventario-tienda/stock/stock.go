package stock

import (
	"errors"
	"inventario-tienda/productos"
)

func RegistrarEntrada(sku string, cantidad int) error {
	if cantidad <= 0 {
		return errors.New("la cantidad debe ser mayor a cero")
	}
	return productos.ModificarStock(sku, cantidad)
}

func RegistrarSalida(sku string, cantidad int) error {
	if cantidad <= 0 {
		return errors.New("la cantidad debe ser mayor a cero")
	}
	p, err := productos.BuscarProducto(sku)
	if err != nil {
		return err
	}
	// Aquí usamos el método Stock() que ya existe
	if p.Stock() < cantidad {
		return errors.New("no hay suficiente stock")
	}
	return productos.ModificarStock(sku, -cantidad)
}

func ConsultarStock(sku string) (int, error) {
	p, err := productos.BuscarProducto(sku)
	if err != nil {
		return 0, err
	}
	return p.Stock(), nil
}

func ProductosBajoStock(minimo int) []string {
	var skus []string
	// Buscamos en la lista de productos
	for _, p := range productos.ObtenerProductosParaJSON() {
		if p.Stock() <= minimo {
			skus = append(skus, p.SKU())
		}
	}
	return skus
}
