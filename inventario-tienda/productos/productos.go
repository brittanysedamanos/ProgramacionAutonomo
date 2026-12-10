package productos

import (
	"errors"
	"fmt"
	"sync"
)

// Producto representa un artículo.
// Los campos se quedan en minúscula (encapsulación) pero con etiquetas JSON para la web.
type Producto struct {
	sku       string  `json:"sku"`
	nombre    string  `json:"nombre"`
	categoria string  `json:"categoria"`
	precio    float64 `json:"precio"`
	stock     int     `json:"stock"`
}

type ItemInventario interface {
	SKU() string
	Nombre() string
	Precio() float64
	Stock() int
	ValorTotal() float64
}

var (
	mu               sync.RWMutex
	inventario       = []*Producto{}
	indiceInventario = make(map[string]*Producto)
)

// Getters
func (p Producto) SKU() string         { return p.sku }
func (p Producto) Nombre() string      { return p.nombre }
func (p Producto) Categoria() string   { return p.categoria }
func (p Producto) Precio() float64     { return p.precio }
func (p Producto) Stock() int          { return p.stock }
func (p Producto) ValorTotal() float64 { return p.precio * float64(p.stock) }

// Setters
func (p *Producto) SetPrecio(nuevoPrecio float64) error {
	if nuevoPrecio < 0 {
		return errors.New("el precio no puede ser negativo")
	}
	p.precio = nuevoPrecio
	return nil
}

func (p *Producto) SetStock(nuevoStock int) error {
	if nuevoStock < 0 {
		return errors.New("el stock no puede ser negativo")
	}
	p.stock = nuevoStock
	return nil
}

// Funciones del sistema
func ObtenerProductosParaJSON() []*Producto {
	mu.RLock()
	defer mu.RUnlock()
	return inventario
}

func AgregarProducto(sku, nombre, categoria string, precio float64, stockInicial int) error {
	mu.Lock()
	defer mu.Unlock()

	if _, existe := indiceInventario[sku]; existe {
		return fmt.Errorf("el SKU %s ya está registrado", sku)
	}
	if precio < 0 {
		return errors.New("el precio no puede ser negativo")
	}

	// Creamos el producto usando los campos en minúscula
	nuevo := &Producto{sku: sku, nombre: nombre, categoria: categoria, precio: precio, stock: stockInicial}
	inventario = append(inventario, nuevo)
	indiceInventario[sku] = nuevo
	return nil
}

func BuscarProducto(sku string) (*Producto, error) {
	mu.RLock()
	defer mu.RUnlock()
	p, existe := indiceInventario[sku]
	if !existe {
		return nil, fmt.Errorf("producto con SKU %s no encontrado", sku)
	}
	return p, nil
}

func ActualizarPrecio(sku string, nuevoPrecio float64) error {
	mu.Lock()
	defer mu.Unlock()
	p, existe := indiceInventario[sku]
	if !existe {
		return fmt.Errorf("producto con SKU %s no encontrado", sku)
	}
	return p.SetPrecio(nuevoPrecio)
}

func EliminarProducto(sku string) error {
	mu.Lock()
	defer mu.Unlock()
	_, existe := indiceInventario[sku]
	if !existe {
		return fmt.Errorf("producto con SKU %s no encontrado", sku)
	}
	delete(indiceInventario, sku)
	for i, p := range inventario {
		if p.sku == sku {
			inventario = append(inventario[:i], inventario[i+1:]...)
			break
		}
	}
	return nil
}

func ModificarStock(sku string, cantidad int) error {
	mu.Lock()
	defer mu.Unlock()
	p, existe := indiceInventario[sku]
	if !existe {
		return fmt.Errorf("producto con SKU %s no encontrado", sku)
	}
	nuevoStock := p.stock + cantidad
	return p.SetStock(nuevoStock)
}
