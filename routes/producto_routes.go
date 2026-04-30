package routes

import (
	"the_house_fitt_api/controllers"
	"github.com/gorilla/mux"
)

func ProductoRoutes(r *mux.Router) {
	r.HandleFunc("/productos", controllers.GetAllProductos).Methods("GET")
	r.HandleFunc("/productos/{id}", controllers.GetProductoByID).Methods("GET")
	r.HandleFunc("/productos", controllers.CreateProducto).Methods("POST")
	r.HandleFunc("/productos/{id}", controllers.UpdateProducto).Methods("PUT")
	r.HandleFunc("/productos/{id}", controllers.PatchProducto).Methods("PATCH")
	r.HandleFunc("/productos/{id}", controllers.DeleteProducto).Methods("DELETE")
}