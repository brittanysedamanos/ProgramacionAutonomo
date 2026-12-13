package productos

import (
	"encoding/json"
	"errors"
	"fmt"
	"sync"
)

// Producto representa un artículo físico.
// Los campos están en minúscula para mantener la encapsulación.
type Producto struct {
	sku       string
	nombre    string
	categoria string
	precio    float64
	stock     int
}

// Servicio representa un servicio (2da implementación de la interfaz)
type Servicio struct {
	codigo string
	nombre string
	precio float64
}

// ItemInventario es la interfaz
type ItemInventario interface {
	SKU() string
	Nombre() string
	Precio() float64
	Stock() int
	ValorTotal() float64
}

// --- MÉTODOS DE PRODUCTO ---
func (p Producto) SKU() string         { return p.sku }
func (p Producto) Nombre() string      { return p.nombre }
func (p Producto) Categoria() string   { return p.categoria }
func (p Producto) Precio() float64     { return p.precio }
func (p Producto) Stock() int          { return p.stock }
func (p Producto) ValorTotal() float64 { return p.precio * float64(p.stock) }

// MarshalJSON le dice a Go cómo mostrar el producto en JSON aunque los campos sean privados
func (p Producto) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Sku       string  `json:"sku"`
		Nombre    string  `json:"nombre"`
		Categoria string  `json:"categoria"`
		Precio    float64 `json:"precio"`
		Stock     int     `json:"stock"`
	}{
		Sku:       p.sku,
		Nombre:    p.nombre,
		Categoria: p.categoria,
		Precio:    p.precio,
		Stock:     p.stock,
	})
}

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

// --- MÉTODOS DE SERVICIO ---
func (s Servicio) SKU() string         { return s.codigo }
func (s Servicio) Nombre() string      { return s.nombre }
func (s Servicio) Precio() float64     { return s.precio }
func (s Servicio) Stock() int          { return 1 }
func (s Servicio) ValorTotal() float64 { return s.precio }
func (s Servicio) Categoria() string   { return "Servicio" }

// MarshalJSON para el servicio
func (s Servicio) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Sku    string  `json:"sku"`
		Nombre string  `json:"nombre"`
		Precio float64 `json:"precio"`
	}{
		Sku:    s.codigo,
		Nombre: s.nombre,
		Precio: s.precio,
	})
}

// --- STRUCT INVENTARIO ---
type Inventario struct {
	mu           sync.RWMutex
	productos    []*Producto
	servicios    []*Servicio
	mapProductos map[string]*Producto
}

func NewInventario() *Inventario {
	return &Inventario{
		productos:    []*Producto{},
		servicios:    []*Servicio{},
		mapProductos: make(map[string]*Producto),
	}
}

func (inv *Inventario) AgregarProducto(sku, nombre, categoria string, precio float64, stockInicial int) error {
	inv.mu.Lock()
	defer inv.mu.Unlock()

	if _, existe := inv.mapProductos[sku]; existe {
		return fmt.Errorf("el SKU %s ya está registrado", sku)
	}
	if precio < 0 {
		return errors.New("el precio no puede ser negativo")
	}
	nuevo := &Producto{sku: sku, nombre: nombre, categoria: categoria, precio: precio, stock: stockInicial}
	inv.productos = append(inv.productos, nuevo)
	inv.mapProductos[sku] = nuevo
	return nil
}

func (inv *Inventario) ObtenerProductos() []*Producto {
	inv.mu.RLock()
	defer inv.mu.RUnlock()
	return inv.productos
}

func (inv *Inventario) BuscarProducto(sku string) (*Producto, error) {
	inv.mu.RLock()
	defer inv.mu.RUnlock()
	p, existe := inv.mapProductos[sku]
	if !existe {
		return nil, fmt.Errorf("producto con SKU %s no encontrado", sku)
	}
	return p, nil
}

func (inv *Inventario) EliminarProducto(sku string) error {
	inv.mu.Lock()
	defer inv.mu.Unlock()
	_, existe := inv.mapProductos[sku]
	if !existe {
		return fmt.Errorf("producto con SKU %s no encontrado", sku)
	}
	delete(inv.mapProductos, sku)
	for i, p := range inv.productos {
		if p.sku == sku {
			inv.productos = append(inv.productos[:i], inv.productos[i+1:]...)
			break
		}
	}
	return nil
}

func (inv *Inventario) ModificarStock(sku string, cantidad int) error {
	inv.mu.Lock()
	defer inv.mu.Unlock()
	p, existe := inv.mapProductos[sku]
	if !existe {
		return fmt.Errorf("producto con SKU %s no encontrado", sku)
	}
	nuevoStock := p.stock + cantidad
	return p.SetStock(nuevoStock)
}

func (inv *Inventario) ActualizarPrecio(sku string, nuevoPrecio float64) error {
	inv.mu.Lock()
	defer inv.mu.Unlock()
	p, existe := inv.mapProductos[sku]
	if !existe {
		return fmt.Errorf("producto con SKU %s no encontrado", sku)
	}
	return p.SetPrecio(nuevoPrecio)
}

func (inv *Inventario) ObtenerItemsInventario() []ItemInventario {
	inv.mu.RLock()
	defer inv.mu.RUnlock()
	var items []ItemInventario
	for _, p := range inv.productos {
		items = append(items, p)
	}
	for _, s := range inv.servicios {
		items = append(items, s)
	}
	return items
}

func (inv *Inventario) AgregarServicio(codigo, nombre string, precio float64) {
	inv.mu.Lock()
	defer inv.mu.Unlock()
	inv.servicios = append(inv.servicios, &Servicio{codigo: codigo, nombre: nombre, precio: precio})
}
