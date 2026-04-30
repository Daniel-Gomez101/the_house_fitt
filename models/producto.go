package models

import "time"

type Producto struct {
	ID                int       `json:"id"`
	CategoriaID       int       `json:"categoria_id"`
	Nombre            string    `json:"nombre"`
	Marca             string    `json:"marca"`
	Sabor             string    `json:"sabor"`
	Precio            float64   `json:"precio"`
	PrecioOriginal    float64   `json:"precio_original"`
	Impuesto          float64   `json:"impuesto"`
	PorcionG          int       `json:"porcion_g"`
	Porciones         int       `json:"porciones"`
	Descripcion       string    `json:"descripcion"`
	ImagenURL         string    `json:"imagen_url"`
	Stock             int       `json:"stock"`
	EsNuevo           bool      `json:"es_nuevo"`
	DescuentoPct      int       `json:"descuento_pct"`
	CalificacionProm  float64   `json:"calificacion_prom"`
	TotalResenas      int       `json:"total_resenas"`
	Activo            bool      `json:"activo"`
	FechaModificacion time.Time `json:"fecha_modificacion"`
	FechaCreacion     time.Time `json:"fecha_creacion"`
}