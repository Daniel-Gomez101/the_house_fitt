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

func GetAllCategorias(w http.ResponseWriter, r *http.Request) {
	rows, err := config.DB.Query(`SELECT id, nombre, icono, "Descripcion", activo FROM tienda.categorias_producto WHERE activo = true`)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()
	var categorias []models.Categoria
	for rows.Next() {
		var c models.Categoria
		rows.Scan(&c.ID, &c.Nombre, &c.Icono, &c.Descripcion, &c.Activo)
		categorias = append(categorias, c)
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(categorias)
}

func GetCategoriaByID(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id, _ := strconv.Atoi(params["id"])
	var c models.Categoria
	err := config.DB.QueryRow(`SELECT id, nombre, icono, "Descripcion", activo FROM tienda.categorias_producto WHERE id = $1 AND activo = true`, id).
		Scan(&c.ID, &c.Nombre, &c.Icono, &c.Descripcion, &c.Activo)
	if err == sql.ErrNoRows {
		http.Error(w, "Categoría no encontrada", http.StatusNotFound)
		return
	} else if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(c)
}

func CreateCategoria(w http.ResponseWriter, r *http.Request) {
	var c models.Categoria
	json.NewDecoder(r.Body).Decode(&c)
	err := config.DB.QueryRow(`INSERT INTO tienda.categorias_producto (nombre, icono, "Descripcion") VALUES ($1,$2,$3) RETURNING id`,
		c.Nombre, c.Icono, c.Descripcion).Scan(&c.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(c)
}

func UpdateCategoria(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id, _ := strconv.Atoi(params["id"])
	var c models.Categoria
	json.NewDecoder(r.Body).Decode(&c)
	_, err := config.DB.Exec(`UPDATE tienda.categorias_producto SET nombre=$1, icono=$2, "Descripcion"=$3, "Fecha_modificacion"=now() WHERE id=$4`,
		c.Nombre, c.Icono, c.Descripcion, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	c.ID = id
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(c)
}

func PatchCategoria(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id, _ := strconv.Atoi(params["id"])
	var c models.Categoria
	json.NewDecoder(r.Body).Decode(&c)
	_, err := config.DB.Exec(`UPDATE tienda.categorias_producto SET nombre=COALESCE(NULLIF($1,''), nombre), icono=COALESCE(NULLIF($2,''), icono), "Fecha_modificacion"=now() WHERE id=$3`,
		c.Nombre, c.Icono, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	c.ID = id
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(c)
}

func DeleteCategoria(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id, _ := strconv.Atoi(params["id"])
	_, err := config.DB.Exec(`UPDATE tienda.categorias_producto SET activo=false, "Fecha_modificacion"=now() WHERE id=$1`, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"mensaje": "Categoría eliminada correctamente"})
}