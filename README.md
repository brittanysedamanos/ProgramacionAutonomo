# Inventario de Tienda

**Estudiante:** Brittany Sedamanos

**Carrera:** Ingeniería en Ciberseguridad en línea

**Materia:** Programación Orientada a Objetos

**Fecha:** 13 de diciembre de 2026



Es un sistema de gestión de inventario para una tienda pequeña desarrollado en Go. 
El proyecto busca que la dueña o encargada pueda llevar un control ordenado de sus productos sin depender de un cuaderno 
o de una hoja de Excel que con el tiempo se vuelve difícil de mantener. La organización en paquetes permite que el 
sistema crezca por etapas sin abrumar al usuario con una herramienta compleja desde el primer día, teniendo en cuenta 
que el público objetivo son personas mayores que necesitan interfaces y mensajes claros.


**Objetivo**

Diseñar e implementar un sistema de inventario organizado en paquetes de Go que permita registrar productos, 
consultarlos, modificarlos y eliminarlos. En esta etapa final, el sistema evoluciona de ser una aplicación de consola 
a una aplicación web, exponiendo sus funcionalidades mediante servicios web (API REST) con formato JSON y soporte 
para concurrencia, aplicando una arquitectura estricta de Programación Orientada a Objetos.


**Alcance**

El sistema puede registrar productos con su SKU, nombre, categoría, precio y stock inicial. Puede consultar un producto 
por su SKU, listar todos los productos registrados, filtrar por categoría, modificar el precio y eliminar productos.
En cuanto al stock, el sistema puede registrar entradas cuando llega mercadería y salidas cuando se vende. 
Por el lado de los reportes, el sistema calcula el valor total del inventario y genera un resumen. 
Ahora todos estos datos pueden ser consumidos por otras aplicaciones a través de internet usando JSON.


**Funcionalidades Principales (Servicios Web)**

El sistema expone 8 servicios web (API REST) que intercambian datos en formato JSON:

1. POST /productos/crear: Registra un nuevo producto en el inventario.
2. GET /productos: Lista todos los productos registrados.
3. POST /servicios/crear: Registra un servicio adicional (demostrando polimorfismo).
4. POST /stock/entrada: Registra el ingreso de mercadería.
5. POST /stock/salida: Registra la venta o salida de un producto, validando el stock.
6. GET /reportes/valor: Calcula y devuelve el valor total del inventario.
7. GET /productos/buscar?sku=X: Busca un producto específico por su SKU.
8. DELETE /productos/eliminar?sku=X: Elimina un producto del inventario.

También cuenta con pruebas de concurrencia ("go test -race") para asegurar que el sistema soporta múltiples 
peticiones simultáneas sin corromper los datos gracias al uso de Mutex.


**Módulos y paquetes**

El sistema se divide en tres módulos y cada uno se implementa como un paquete de Go:

El módulo de productos corresponde al paquete productos.

El módulo de stock corresponde al paquete stock.

El módulo de reportes corresponde al paquete reportes.

El paquete main es el único que no corresponde a un módulo del sistema: su función es levantar el servidor web, 
escuchar las peticiones HTTP y llamar a los demás paquetes. La lógica de negocio no se concentra en main.


**Decisiones de diseño**

Para esta etapa se tomaron las siguientes decisiones, basadas en las buenas prácticas de Go y las correcciones del docente:

Entidades, Structs y POO Estricta

Siguiendo las recomendaciones de la evaluación anterior, se refactorizó el sistema. Ahora el estado del inventario 
está encapsulado dentro de un struct Inventario, eliminando las variables globales. Los campos están en minúscula 
para que sean privados y se implementó el método MarshalJSON para poder exportarlos de forma segura a la web.

**Polimorfismo con Interfaces**

Para demostrar el verdadero polimorfismo, se creó el tipo Servicio que, junto con Producto, implementa la interfaz 
ItemInventario. Esto permite que los reportes calculen totales combinando productos físicos y servicios 
usando la misma función.

**Concurrencia y Receptores**

Los getters usan receptor de valor y los setters usan receptor de puntero. Además, se implementó un sync.RWMutex 
dentro del struct Inventario para proteger el Slice y el Map global. Esto es vital en la web porque cada petición 
HTTP se ejecuta en una goroutine distinta, y sin el Mutex los datos podrían corromperse.

**Estructuras de datos (Slices y Maps)**

Se utilizó un slice para almacenar el inventario porque el orden de inserción es importante. 
Además, se implementó un Map o Diccionario para buscar los productos por su SKU de forma mucho más rápida.


**Diagrama de Clases**

```mermaid
classDiagram
    class Producto {
        -sku string
        -nombre string
        -categoria string
        -precio float64
        -stock int
        +SKU() string
        +Nombre() string
        +Categoria() string
        +Precio() float64
        +Stock() int
        +ValorTotal() float64
        +SetPrecio(float64) error
        +SetStock(int) error
        +MarshalJSON() []byte
    }

    class Servicio {
        -codigo string
        -nombre string
        -precio float64
        +SKU() string
        +Nombre() string
        +Precio() float64
        +Stock() int
        +ValorTotal() float64
        +MarshalJSON() []byte
    }

    class ItemInventario {
        <<interface>>
        +SKU() string
        +Nombre() string
        +Precio() float64
        +Stock() int
        +ValorTotal() float64
    }

    class Inventario {
        -mu sync.RWMutex
        -productos []*Producto
        -servicios []*Servicio
        -mapProductos map[string]*Producto
        +NewInventario() *Inventario
        +AgregarProducto(...) error
        +AgregarServicio(...)
        +ObtenerProductos() []*Producto
        +ObtenerItemsInventario() []ItemInventario
    }

    ItemInventario <|.. Producto : Implementa
    ItemInventario <|.. Servicio : Implementa
    Inventario *-- Producto : Contiene
    Inventario *-- Servicio : Contiene
    Inventario *-- Servicio : Contiene
