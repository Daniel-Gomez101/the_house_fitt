package routes

import (
	"the_house_fitt_api/controllers"
	"github.com/gorilla/mux"
)

func CarritoItemsRoutes(r *mux.Router) {
	r.HandleFunc("/carrito-items", controllers.GetAllCarritoItems).Methods("GET")
	r.HandleFunc("/carrito-items/{id}", controllers.GetCarritoItemByID).Methods("GET")
	r.HandleFunc("/carrito-items", controllers.CreateCarritoItem).Methods("POST")
	r.HandleFunc("/carrito-items/{id}", controllers.UpdateCarritoItem).Methods("PUT")
	r.HandleFunc("/carrito-items/{id}", controllers.PatchCarritoItem).Methods("PATCH")
	r.HandleFunc("/carrito-items/{id}", controllers.DeleteCarritoItem).Methods("DELETE")
}