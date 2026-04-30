package models

import "time"

type PedidoItem struct {
	Indexes           int       `json:"indexes"`
	PedidoID          int       `json:"pedido_id"`
	ProductoID        int       `json:"producto_id"`
	Cantidad          int       `json:"cantidad"`
	PrecioUnitario    float64   `json:"precio_unitario"`
	Subtotal          float64   `json:"subtotal"`
	Activo            bool      `json:"activo"`
	FechaModificacion time.Time `json:"fecha_modificacion"`
	FechaCreacion     time.Time `json:"fecha_creacion"`
}