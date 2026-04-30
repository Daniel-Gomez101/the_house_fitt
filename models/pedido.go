package models

import "time"

type Pedido struct {
	IDPedido          int       `json:"id_pedido"`
	UsuarioID         int       `json:"usuario_id"`
	Subtotal          float64   `json:"subtotal"`
	Envio             float64   `json:"envio"`
	Impuesto          float64   `json:"impuesto"`
	Total             float64   `json:"total"`
	MetodoPago        string    `json:"metodo_pago"`
	EstadoPago        string    `json:"estado_pago"`
	EstadoPedido      string    `json:"estado_pedido"`
	NombreReceptor    string    `json:"nombre_receptor"`
	ApellidoReceptor  string    `json:"apellido_receptor"`
	EmailReceptor     string    `json:"email_receptor"`
	Telefono          string    `json:"telefono"`
	DireccionEnvio    string    `json:"direccion_envio"`
	Activo            bool      `json:"activo"`
	FechaModificacion time.Time `json:"fecha_modificacion"`
	FechaCreacion     time.Time `json:"fecha_creacion"`
}