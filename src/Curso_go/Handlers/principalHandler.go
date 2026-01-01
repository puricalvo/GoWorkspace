package Handlers

import (
	"curso_go/utilitarios"
	"net/http"
)

func Principal(w http.ResponseWriter, r *http.Request) {

	utilitarios.Request(w, "index", nil)
}
