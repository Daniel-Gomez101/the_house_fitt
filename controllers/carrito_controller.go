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

func GetAllCarritos(w http.ResponseWriter, r *http.Request) {
	rows, err := config.DB.Query(`SELECT id, usuario_id, activo FROM tienda.carrito WHERE activo = true`)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()
	var carritos []models.Carrito
	for rows.Next() {
		var c models.Carrito
		rows.Scan(&c.ID, &c.UsuarioID, &c.Activo)
		carritos = append(carritos, c)
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(carritos)
}

func GetCarritoByID(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id, _ := strconv.Atoi(params["id"])
	var c models.Carrito
	err := config.DB.QueryRow(`SELECT id, usuario_id, activo FROM tienda.carrito WHERE id = $1 AND activo = true`, id).
		Scan(&c.ID, &c.UsuarioID, &c.Activo)
	if err == sql.ErrNoRows {
		http.Error(w, "Carrito no encontrado", http.StatusNotFound)
		return
	} else if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(c)
}

func CreateCarrito(w http.ResponseWriter, r *http.Request) {
	var c models.Carrito
	json.NewDecoder(r.Body).Decode(&c)
	err := config.DB.QueryRow(`INSERT INTO tienda.carrito (usuario_id) VALUES ($1) RETURNING id`, c.UsuarioID).Scan(&c.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(c)
}

func UpdateCarrito(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id, _ := strconv.Atoi(params["id"])
	var c models.Carrito
	json.NewDecoder(r.Body).Decode(&c)
	_, err := config.DB.Exec(`UPDATE tienda.carrito SET usuario_id=$1, "Fecha_modificacion"=now() WHERE id=$2`, c.UsuarioID, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	c.ID = id
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(c)
}

func PatchCarrito(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id, _ := strconv.Atoi(params["id"])
	var c models.Carrito
	json.NewDecoder(r.Body).Decode(&c)
	_, err := config.DB.Exec(`UPDATE tienda.carrito SET activo=$1, "Fecha_modificacion"=now() WHERE id=$2`, c.Activo, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	c.ID = id
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(c)
}

func DeleteCarrito(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id, _ := strconv.Atoi(params["id"])
	_, err := config.DB.Exec(`UPDATE tienda.carrito SET activo=false, "Fecha_modificacion"=now() WHERE id=$1`, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"mensaje": "Carrito eliminado correctamente"})
}