package models

import "time"

type CarritoItem struct {
	IDCarrito         int       `json:"id_carrito"`
	CarritoID         int       `json:"carrito_id"`
	ProductoID        int       `json:"producto_id"`
	Cantidad          int       `json:"cantidad"`
	PrecioUnitario    float64   `json:"precio_unitario"`
	Activo            bool      `json:"activo"`
	FechaModificacion time.Time `json:"fecha_modificacion"`
	FechaCreacion     time.Time `json:"fecha_creacion"`
}