package http_router

import (
	"net/http"
)

type ProductHandler interface {
	GetAllProducts(w http.ResponseWriter, r *http.Request)
}

func RegisterRoutes(mux *http.ServeMux, productHandler ProductHandler) {
	mux.HandleFunc("GET /products", productHandler.GetAllProducts)
}
