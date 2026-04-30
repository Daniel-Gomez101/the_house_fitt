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

func GetAllPedidoItems(w http.ResponseWriter, r *http.Request) {
	rows, err := config.DB.Query(`SELECT indexes, pedido_id, producto_id, cantidad, precio_unitario, subtotal, activo FROM tienda.pedido_items WHERE activo = true`)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()
	var items []models.PedidoItem
	for rows.Next() {
		var i models.PedidoItem
		rows.Scan(&i.Indexes, &i.PedidoID, &i.ProductoID, &i.Cantidad, &i.PrecioUnitario, &i.Subtotal, &i.Activo)
		items = append(items, i)
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(items)
}

func GetPedidoItemByID(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id, _ := strconv.Atoi(params["id"])
	var i models.PedidoItem
	err := config.DB.QueryRow(`SELECT indexes, pedido_id, producto_id, cantidad, precio_unitario, subtotal, activo FROM tienda.pedido_items WHERE indexes = $1 AND activo = true`, id).
		Scan(&i.Indexes, &i.PedidoID, &i.ProductoID, &i.Cantidad, &i.PrecioUnitario, &i.Subtotal, &i.Activo)
	if err == sql.ErrNoRows {
		http.Error(w, "Item no encontrado", http.StatusNotFound)
		return
	} else if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(i)
}

func CreatePedidoItem(w http.ResponseWriter, r *http.Request) {
	var i models.PedidoItem
	json.NewDecoder(r.Body).Decode(&i)
	err := config.DB.QueryRow(`INSERT INTO tienda.pedido_items (pedido_id, producto_id, cantidad, precio_unitario, subtotal) VALUES ($1,$2,$3,$4,$5) RETURNING indexes`,
		i.PedidoID, i.ProductoID, i.Cantidad, i.PrecioUnitario, i.Subtotal).Scan(&i.Indexes)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(i)
}

func UpdatePedidoItem(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id, _ := strconv.Atoi(params["id"])
	var i models.PedidoItem
	json.NewDecoder(r.Body).Decode(&i)
	_, err := config.DB.Exec(`UPDATE tienda.pedido_items SET pedido_id=$1, producto_id=$2, cantidad=$3, precio_unitario=$4, subtotal=$5, "Fecha_modificacion"=now() WHERE indexes=$6`,
		i.PedidoID, i.ProductoID, i.Cantidad, i.PrecioUnitario, i.Subtotal, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	i.Indexes = id
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(i)
}

func PatchPedidoItem(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id, _ := strconv.Atoi(params["id"])
	var i models.PedidoItem
	json.NewDecoder(r.Body).Decode(&i)
	_, err := config.DB.Exec(`UPDATE tienda.pedido_items SET cantidad=COALESCE(NULLIF($1,0), cantidad), subtotal=COALESCE(NULLIF($2,0), subtotal), "Fecha_modificacion"=now() WHERE indexes=$3`,
		i.Cantidad, i.Subtotal, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	i.Indexes = id
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(i)
}

func DeletePedidoItem(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id, _ := strconv.Atoi(params["id"])
	_, err := config.DB.Exec(`UPDATE tienda.pedido_items SET activo=false, "Fecha_modificacion"=now() WHERE indexes=$1`, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"mensaje": "Item eliminado correctamente"})
}