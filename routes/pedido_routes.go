package routes

import (
	"the_house_fitt_api/controllers"
	"github.com/gorilla/mux"
)

func PedidoRoutes(r *mux.Router) {
	r.HandleFunc("/pedidos", controllers.GetAllPedidos).Methods("GET")
	r.HandleFunc("/pedidos/{id}", controllers.GetPedidoByID).Methods("GET")
	r.HandleFunc("/pedidos", controllers.CreatePedido).Methods("POST")
	r.HandleFunc("/pedidos/{id}", controllers.UpdatePedido).Methods("PUT")
	r.HandleFunc("/pedidos/{id}", controllers.PatchPedido).Methods("PATCH")
	r.HandleFunc("/pedidos/{id}", controllers.DeletePedido).Methods("DELETE")
}