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

func GetAllResenas(w http.ResponseWriter, r *http.Request) {
	rows, err := config.DB.Query(`SELECT id, producto_id, usuario_id, calificacion, activo FROM tienda.resenas_producto WHERE activo = true`)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()
	var resenas []models.Resena
	for rows.Next() {
		var res models.Resena
		rows.Scan(&res.ID, &res.ProductoID, &res.UsuarioID, &res.Calificacion, &res.Activo)
		resenas = append(resenas, res)
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resenas)
}

func GetResenaByID(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id, _ := strconv.Atoi(params["id"])
	var res models.Resena
	err := config.DB.QueryRow(`SELECT id, producto_id, usuario_id, calificacion, activo FROM tienda.resenas_producto WHERE id = $1 AND activo = true`, id).
		Scan(&res.ID, &res.ProductoID, &res.UsuarioID, &res.Calificacion, &res.Activo)
	if err == sql.ErrNoRows {
		http.Error(w, "Reseña no encontrada", http.StatusNotFound)
		return
	} else if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(res)
}

func CreateResena(w http.ResponseWriter, r *http.Request) {
	var res models.Resena
	json.NewDecoder(r.Body).Decode(&res)
	err := config.DB.QueryRow(`INSERT INTO tienda.resenas_producto (producto_id, usuario_id, calificacion) VALUES ($1,$2,$3) RETURNING id`,
		res.ProductoID, res.UsuarioID, res.Calificacion).Scan(&res.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(res)
}

func UpdateResena(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id, _ := strconv.Atoi(params["id"])
	var res models.Resena
	json.NewDecoder(r.Body).Decode(&res)
	_, err := config.DB.Exec(`UPDATE tienda.resenas_producto SET producto_id=$1, usuario_id=$2, calificacion=$3, "Fecha_modificacion"=now() WHERE id=$4`,
		res.ProductoID, res.UsuarioID, res.Calificacion, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	res.ID = id
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(res)
}

func PatchResena(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id, _ := strconv.Atoi(params["id"])
	var res models.Resena
	json.NewDecoder(r.Body).Decode(&res)
	_, err := config.DB.Exec(`UPDATE tienda.resenas_producto SET calificacion=COALESCE(NULLIF($1,0), calificacion), "Fecha_modificacion"=now() WHERE id=$2`,
		res.Calificacion, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	res.ID = id
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(res)
}

func DeleteResena(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id, _ := strconv.Atoi(params["id"])
	_, err := config.DB.Exec(`UPDATE tienda.resenas_producto SET activo=false, "Fecha_modificacion"=now() WHERE id=$1`, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"mensaje": "Reseña eliminada correctamente"})
}