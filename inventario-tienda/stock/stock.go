package stock

import (
	"errors"
	"inventario-tienda/productos"
)

func RegistrarEntrada(inv *productos.Inventario, sku string, cantidad int) error {
	if cantidad <= 0 {
		return errors.New("la cantidad debe ser mayor a cero")
	}
	return inv.ModificarStock(sku, cantidad)
}

func RegistrarSalida(inv *productos.Inventario, sku string, cantidad int) error {
	if cantidad <= 0 {
		return errors.New("la cantidad debe ser mayor a cero")
	}
	p, err := inv.BuscarProducto(sku)
	if err != nil {
		return err
	}
	if p.Stock() < cantidad {
		return errors.New("no hay suficiente stock")
	}
	return inv.ModificarStock(sku, -cantidad)
}
