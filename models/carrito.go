package models

import "time"

type Carrito struct {
	ID                int       `json:"id"`
	UsuarioID         int       `json:"usuario_id"`
	Activo            bool      `json:"activo"`
	FechaModificacion time.Time `json:"fecha_modificacion"`
	FechaCreacion     time.Time `json:"fecha_creacion"`
}