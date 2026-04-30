package routes

import (
	"the_house_fitt_api/controllers"
	"github.com/gorilla/mux"
)

func CarritoRoutes(r *mux.Router) {
	r.HandleFunc("/carrito", controllers.GetAllCarritos).Methods("GET")
	r.HandleFunc("/carrito/{id}", controllers.GetCarritoByID).Methods("GET")
	r.HandleFunc("/carrito", controllers.CreateCarrito).Methods("POST")
	r.HandleFunc("/carrito/{id}", controllers.UpdateCarrito).Methods("PUT")
	r.HandleFunc("/carrito/{id}", controllers.PatchCarrito).Methods("PATCH")
	r.HandleFunc("/carrito/{id}", controllers.DeleteCarrito).Methods("DELETE")
}