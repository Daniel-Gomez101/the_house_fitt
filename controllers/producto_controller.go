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

func GetAllProductos(w http.ResponseWriter, r *http.Request) {
	rows, err := config.DB.Query(`SELECT id, categoria_id, nombre, marca, sabor, precio, precio_original, "Impuesto", porcion_g, porciones, descripcion, imagen_url, stock, es_nuevo, descuento_pct, calificacion_prom, total_resenas, activo FROM tienda.productos WHERE activo = true`)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()
	var productos []models.Producto
	for rows.Next() {
		var p models.Producto
		rows.Scan(&p.ID, &p.CategoriaID, &p.Nombre, &p.Marca, &p.Sabor,
			&p.Precio, &p.PrecioOriginal, &p.Impuesto, &p.PorcionG, &p.Porciones,
			&p.Descripcion, &p.ImagenURL, &p.Stock, &p.EsNuevo, &p.DescuentoPct,
			&p.CalificacionProm, &p.TotalResenas, &p.Activo)
		productos = append(productos, p)
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(productos)
}

func GetProductoByID(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id, _ := strconv.Atoi(params["id"])
	var p models.Producto
	err := config.DB.QueryRow(`SELECT id, categoria_id, nombre, marca, sabor, precio, precio_original, "Impuesto", porcion_g, porciones, descripcion, imagen_url, stock, es_nuevo, descuento_pct, calificacion_prom, total_resenas, activo FROM tienda.productos WHERE id = $1 AND activo = true`, id).
		Scan(&p.ID, &p.CategoriaID, &p.Nombre, &p.Marca, &p.Sabor,
			&p.Precio, &p.PrecioOriginal, &p.Impuesto, &p.PorcionG, &p.Porciones,
			&p.Descripcion, &p.ImagenURL, &p.Stock, &p.EsNuevo, &p.DescuentoPct,
			&p.CalificacionProm, &p.TotalResenas, &p.Activo)
	if err == sql.ErrNoRows {
		http.Error(w, "Producto no encontrado", http.StatusNotFound)
		return
	} else if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(p)
}

func CreateProducto(w http.ResponseWriter, r *http.Request) {
	var p models.Producto
	json.NewDecoder(r.Body).Decode(&p)
	err := config.DB.QueryRow(`INSERT INTO tienda.productos (categoria_id, nombre, marca, sabor, precio, precio_original, "Impuesto", porcion_g, porciones, descripcion, imagen_url, stock, es_nuevo, descuento_pct) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14) RETURNING id`,
		p.CategoriaID, p.Nombre, p.Marca, p.Sabor, p.Precio, p.PrecioOriginal,
		p.Impuesto, p.PorcionG, p.Porciones, p.Descripcion, p.ImagenURL,
		p.Stock, p.EsNuevo, p.DescuentoPct).Scan(&p.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(p)
}

func UpdateProducto(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id, _ := strconv.Atoi(params["id"])
	var p models.Producto
	json.NewDecoder(r.Body).Decode(&p)
	_, err := config.DB.Exec(`UPDATE tienda.productos SET categoria_id=$1, nombre=$2, marca=$3, sabor=$4, precio=$5, precio_original=$6, "Impuesto"=$7, porcion_g=$8, porciones=$9, descripcion=$10, imagen_url=$11, stock=$12, es_nuevo=$13, descuento_pct=$14, "Fecha_modificacion"=now() WHERE id=$15`,
		p.CategoriaID, p.Nombre, p.Marca, p.Sabor, p.Precio, p.PrecioOriginal,
		p.Impuesto, p.PorcionG, p.Porciones, p.Descripcion, p.ImagenURL,
		p.Stock, p.EsNuevo, p.DescuentoPct, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	p.ID = id
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(p)
}

func PatchProducto(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id, _ := strconv.Atoi(params["id"])
	var p models.Producto
	json.NewDecoder(r.Body).Decode(&p)
	_, err := config.DB.Exec(`UPDATE tienda.productos SET stock=COALESCE(NULLIF($1,0), stock), precio=COALESCE(NULLIF($2,0), precio), activo=COALESCE($3, activo), "Fecha_modificacion"=now() WHERE id=$4`,
		p.Stock, p.Precio, p.Activo, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	p.ID = id
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(p)
}

func DeleteProducto(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id, _ := strconv.Atoi(params["id"])
	_, err := config.DB.Exec(`UPDATE tienda.productos SET activo=false, "Fecha_modificacion"=now() WHERE id=$1`, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"mensaje": "Producto eliminado correctamente"})
}