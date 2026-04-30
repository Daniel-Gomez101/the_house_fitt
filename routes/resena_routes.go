package routes

import (
	"the_house_fitt_api/controllers"
	"github.com/gorilla/mux"
)

func ResenaRoutes(r *mux.Router) {
	r.HandleFunc("/resenas", controllers.GetAllResenas).Methods("GET")
	r.HandleFunc("/resenas/{id}", controllers.GetResenaByID).Methods("GET")
	r.HandleFunc("/resenas", controllers.CreateResena).Methods("POST")
	r.HandleFunc("/resenas/{id}", controllers.UpdateResena).Methods("PUT")
	r.HandleFunc("/resenas/{id}", controllers.PatchResena).Methods("PATCH")
	r.HandleFunc("/resenas/{id}", controllers.DeleteResena).Methods("DELETE")
}