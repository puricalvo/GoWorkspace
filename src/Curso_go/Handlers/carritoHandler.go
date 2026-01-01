package Handlers

import (
	"curso_go/utilitarios"
	"net/http"
)

func Carrito(w http.ResponseWriter, r *http.Request) {
	//fmt.Fprintf(w, "Pagina Categoria")
	//http.Redirect(w, r, "/", 301)

	utilitarios.Request(w, "producto", nil)

}
