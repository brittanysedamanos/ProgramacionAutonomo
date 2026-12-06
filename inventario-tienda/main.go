package main

import (
	"fmt"
	"inventario-tienda/productos"
	"inventario-tienda/reportes"
	"inventario-tienda/stock"
)

func main() {
	fmt.Println("=== SISTEMA DE INVENTARIO ===")

	// 1. Agregar productos
	fmt.Println("\n-- Agregando productos --")
	err := productos.AgregarProducto("A001", "Cuaderno", "Papelería", 2.50, 10)
	if err != nil {
		fmt.Println("Error:", err)
	}

	err = productos.AgregarProducto("A002", "Lápiz", "Papelería", 1.00, 5)
	if err != nil {
		fmt.Println("Error:", err)
	}

	// Probamos el error de SKU repetido
	err = productos.AgregarProducto("A001", "Borrador", "Papelería", 0.50, 20)
	if err != nil {
		fmt.Println("Error esperado:", err)
	}

	// 2. Listar usando el Slice
	fmt.Println("\n-- Lista de SKUs (usando Slice) --")
	fmt.Println(productos.ListarProductos())

	// 3. Movimientos de stock
	fmt.Println("\n-- Movimientos de stock --")
	err = stock.RegistrarEntrada("A001", 5)
	if err != nil {
		fmt.Println("Error:", err)
	}
	err = stock.RegistrarSalida("A002", 2)
	if err != nil {
		fmt.Println("Error:", err)
	}

	// Probamos error de stock insuficiente
	err = stock.RegistrarSalida("A002", 100)
	if err != nil {
		fmt.Println("Error esperado:", err)
	}

	// 4. Consultar stock
	s, err := stock.ConsultarStock("A001")
	if err == nil {
		fmt.Printf("Stock actual de A001: %d\n", s)
	}

	// 5. Reportes (usando la interfaz)
	fmt.Println("\n-- Reportes --")
	fmt.Printf("Valor total del inventario: $%.2f\n", reportes.ValorTotalInventario())
	fmt.Printf("Productos por categoría: %v\n", reportes.ResumenPorCategoria())

	// 6. Probamos la validación del Setter
	err = productos.ActualizarPrecio("A001", -5.00)
	if err != nil {
		fmt.Println("Error esperado (precio negativo):", err)
	}
}
