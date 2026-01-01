package Handlers

import (
	"curso_go/utilitarios"
	"net/http"
)

func Login(w http.ResponseWriter, r *http.Request) {

	utilitarios.Request(w, "login", nil)
}

func CerrarSesion(w http.ResponseWriter, r *http.Request) {
	utilitarios.EliminarCookie(w, "idusuario", "")
	utilitarios.Request(w, "login", nil)

}
