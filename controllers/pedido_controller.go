package controllers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"the_house_fitt_api/config"
	"the_house_fitt_api/models"
	"github.com/gorilla/mux"
)

func GetAllPedidos(w http.ResponseWriter, r *http.Request) {
	rows, err := config.DB.Query(`SELECT id_pedido, usuario_id, subtotal, envio, impuesto, total, metodo_pago, estado_pago, estado_pedido, nombre_receptor, apellido_receptor, email_receptor, telefono, direccion_envio, activo FROM tienda.pedidos WHERE activo = true`)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()
	var pedidos []models.Pedido
	for rows.Next() {
		var p models.Pedido
		rows.Scan(&p.IDPedido, &p.UsuarioID, &p.Subtotal, &p.Envio, &p.Impuesto,
			&p.Total, &p.MetodoPago, &p.EstadoPago, &p.EstadoPedido,
			&p.NombreReceptor, &p.ApellidoReceptor, &p.EmailReceptor,
			&p.Telefono, &p.DireccionEnvio, &p.Activo)
		pedidos = append(pedidos, p)
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(pedidos)
}

func GetPedidoByID(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id, _ := strconv.Atoi(params["id"])
	var p models.Pedido
	err := config.DB.QueryRow(`SELECT id_pedido, usuario_id, subtotal, envio, impuesto, total, metodo_pago, estado_pago, estado_pedido, nombre_receptor, apellido_receptor, email_receptor, telefono, direccion_envio, activo FROM tienda.pedidos WHERE id_pedido = $1 AND activo = true`, id).
		Scan(&p.IDPedido, &p.UsuarioID, &p.Subtotal, &p.Envio, &p.Impuesto,
			&p.Total, &p.MetodoPago, &p.EstadoPago, &p.EstadoPedido,
			&p.NombreReceptor, &p.ApellidoReceptor, &p.EmailReceptor,
			&p.Telefono, &p.DireccionEnvio, &p.Activo)
	if err == sql.ErrNoRows {
		http.Error(w, "Pedido no encontrado", http.StatusNotFound)
		return
	} else if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(p)
}

func CreatePedido(w http.ResponseWriter, r *http.Request) {
	var p models.Pedido
	json.NewDecoder(r.Body).Decode(&p)
	err := config.DB.QueryRow(`INSERT INTO tienda.pedidos (usuario_id, subtotal, envio, impuesto, total, metodo_pago, nombre_receptor, apellido_receptor, email_receptor, telefono, direccion_envio) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11) RETURNING id_pedido`,
		p.UsuarioID, p.Subtotal, p.Envio, p.Impuesto, p.Total, p.MetodoPago,
		p.NombreReceptor, p.ApellidoReceptor, p.EmailReceptor,
		p.Telefono, p.DireccionEnvio).Scan(&p.IDPedido)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(p)
}

func UpdatePedido(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id, _ := strconv.Atoi(params["id"])
	var p models.Pedido
	json.NewDecoder(r.Body).Decode(&p)
	_, err := config.DB.Exec(`UPDATE tienda.pedidos SET usuario_id=$1, subtotal=$2, envio=$3, impuesto=$4, total=$5, metodo_pago=$6, nombre_receptor=$7, apellido_receptor=$8, email_receptor=$9, telefono=$10, direccion_envio=$11, "Fecha_modificacion"=now() WHERE id_pedido=$12`,
		p.UsuarioID, p.Subtotal, p.Envio, p.Impuesto, p.Total, p.MetodoPago,
		p.NombreReceptor, p.ApellidoReceptor, p.EmailReceptor,
		p.Telefono, p.DireccionEnvio, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	p.IDPedido = id
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(p)
}

func PatchPedido(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id, _ := strconv.Atoi(params["id"])
	var p models.Pedido
	json.NewDecoder(r.Body).Decode(&p)
	_, err := config.DB.Exec(`UPDATE tienda.pedidos SET estado_pago=COALESCE(NULLIF($1,''), estado_pago), estado_pedido=COALESCE(NULLIF($2,''), estado_pedido), "Fecha_modificacion"=now() WHERE id_pedido=$3`,
		p.EstadoPago, p.EstadoPedido, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	p.IDPedido = id
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(p)
}

func DeletePedido(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id, _ := strconv.Atoi(params["id"])
	_, err := config.DB.Exec(`UPDATE tienda.pedidos SET activo=false, "Fecha_modificacion"=now() WHERE id_pedido=$1`, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"mensaje": "Pedido eliminado correctamente"})
}