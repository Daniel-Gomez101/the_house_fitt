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

func GetAllCarritoItems(w http.ResponseWriter, r *http.Request) {
	rows, err := config.DB.Query(`SELECT id_carrito, carrito_id, producto_id, cantidad, precio_unitario, activo FROM tienda.carrito_items WHERE activo = true`)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()
	var items []models.CarritoItem
	for rows.Next() {
		var i models.CarritoItem
		rows.Scan(&i.IDCarrito, &i.CarritoID, &i.ProductoID, &i.Cantidad, &i.PrecioUnitario, &i.Activo)
		items = append(items, i)
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(items)
}

func GetCarritoItemByID(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id, _ := strconv.Atoi(params["id"])
	var i models.CarritoItem
	err := config.DB.QueryRow(`SELECT id_carrito, carrito_id, producto_id, cantidad, precio_unitario, activo FROM tienda.carrito_items WHERE id_carrito = $1 AND activo = true`, id).
		Scan(&i.IDCarrito, &i.CarritoID, &i.ProductoID, &i.Cantidad, &i.PrecioUnitario, &i.Activo)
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

func CreateCarritoItem(w http.ResponseWriter, r *http.Request) {
	var i models.CarritoItem
	json.NewDecoder(r.Body).Decode(&i)
	err := config.DB.QueryRow(`INSERT INTO tienda.carrito_items (carrito_id, producto_id, cantidad, precio_unitario) VALUES ($1,$2,$3,$4) RETURNING id_carrito`,
		i.CarritoID, i.ProductoID, i.Cantidad, i.PrecioUnitario).Scan(&i.IDCarrito)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(i)
}

func UpdateCarritoItem(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id, _ := strconv.Atoi(params["id"])
	var i models.CarritoItem
	json.NewDecoder(r.Body).Decode(&i)
	_, err := config.DB.Exec(`UPDATE tienda.carrito_items SET carrito_id=$1, producto_id=$2, cantidad=$3, precio_unitario=$4, "Fecha_modificacion"=now() WHERE id_carrito=$5`,
		i.CarritoID, i.ProductoID, i.Cantidad, i.PrecioUnitario, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	i.IDCarrito = id
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(i)
}

func PatchCarritoItem(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id, _ := strconv.Atoi(params["id"])
	var i models.CarritoItem
	json.NewDecoder(r.Body).Decode(&i)
	_, err := config.DB.Exec(`UPDATE tienda.carrito_items SET cantidad=COALESCE(NULLIF($1,0), cantidad), precio_unitario=COALESCE(NULLIF($2,0), precio_unitario), "Fecha_modificacion"=now() WHERE id_carrito=$3`,
		i.Cantidad, i.PrecioUnitario, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	i.IDCarrito = id
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(i)
}

func DeleteCarritoItem(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id, _ := strconv.Atoi(params["id"])
	_, err := config.DB.Exec(`UPDATE tienda.carrito_items SET activo=false, "Fecha_modificacion"=now() WHERE id_carrito=$1`, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"mensaje": "Item eliminado correctamente"})
}