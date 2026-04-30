package routes

import (
	"the_house_fitt_api/controllers"
	"github.com/gorilla/mux"
)

func CategoriaRoutes(r *mux.Router) {
	r.HandleFunc("/categorias", controllers.GetAllCategorias).Methods("GET")
	r.HandleFunc("/categorias/{id}", controllers.GetCategoriaByID).Methods("GET")
	r.HandleFunc("/categorias", controllers.CreateCategoria).Methods("POST")
	r.HandleFunc("/categorias/{id}", controllers.UpdateCategoria).Methods("PUT")
	r.HandleFunc("/categorias/{id}", controllers.PatchCategoria).Methods("PATCH")
	r.HandleFunc("/categorias/{id}", controllers.DeleteCategoria).Methods("DELETE")
}