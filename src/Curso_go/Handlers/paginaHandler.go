package Handlers

import (
	"curso_go/CapaDatos"
	"curso_go/Models"
	"curso_go/utilitarios"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

func Pagina(w http.ResponseWriter, r *http.Request) {
	utilitarios.Request(w, "pagina", nil)
}

func ListarPagina(w http.ResponseWriter, r *http.Request) {
	listapagina := CapaDatos.ListarPagina()
	bytepagina, _ := json.Marshal(listapagina)
	fmt.Fprintf(w, string(bytepagina))
}

func ObtenerPaginaporId(w http.ResponseWriter, r *http.Request) {
	// Obtener el valor del nombre
	mapa := mux.Vars(r)
	id := mapa["id"]
	numid, _ := strconv.Atoi(id)
	objpagina := CapaDatos.BuscarPaginaPorId(numid)
	bytepagina, _ := json.Marshal(objpagina)
	fmt.Fprintf(w, string(bytepagina))
}

func GuardarPagina(w http.ResponseWriter, r *http.Request) {
	oPagina := Models.Pagina{}
	data := json.NewDecoder(r.Body)
	err := data.Decode(&oPagina)
	if err != nil {
		panic(err)
	}
	if oPagina.Idpagina == 0 {
		_, err := CapaDatos.InsertarPagina(oPagina)
		if err != nil {
			fmt.Fprintf(w, "0")
		}
	} else {
		_, err := CapaDatos.ActualizarPagina(oPagina)
		if err != nil {
			fmt.Fprintf(w, "0")
		}
	}
	fmt.Fprintf(w, "1")

}

func LlenarMenu(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("idusuario")
	if err != nil {
		panic(err)
	}
	numid, _ := strconv.Atoi(cookie.Value)
	objpagina := CapaDatos.BuscarPaginasPorUsuario(numid)
	bytepagina, _ := json.Marshal(objpagina)
	fmt.Fprintf(w, string(bytepagina))

}

func EliminarPagina(w http.ResponseWriter, r *http.Request) {
	mapa := mux.Vars(r)
	id := mapa["id"]
	num, err := strconv.Atoi(id)
	if err != nil {
		fmt.Fprintf(w, "0")
	}
	_, errores := CapaDatos.EliminarPagina(num)
	if errores != nil {
		fmt.Fprintf(w, "0")
	}
	fmt.Fprintf(w, "1")
}
