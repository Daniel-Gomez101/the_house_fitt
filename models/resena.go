package models

import "time"

type Resena struct {
	ID                int       `json:"id"`
	ProductoID        int       `json:"producto_id"`
	UsuarioID         int       `json:"usuario_id"`
	Calificacion      int       `json:"calificacion"`
	Activo            bool      `json:"activo"`
	FechaModificacion time.Time `json:"fecha_modificacion"`
	FechaCreacion     time.Time `json:"fecha_creacion"`
}