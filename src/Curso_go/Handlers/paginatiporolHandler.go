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

func PaginaTipoRol(w http.ResponseWriter, r *http.Request) {
	utilitarios.Request(w, "paginatiporol", nil)
}
func NuevaPaginaTipoRol(w http.ResponseWriter, r *http.Request) {
	utilitarios.Request(w, "nuevapaginatiporol", nil)
}
func EditarPaginaTipoRol(w http.ResponseWriter, r *http.Request) {
	mapa := mux.Vars(r)
	id := mapa["id"]
	num, _ := strconv.Atoi(id)
	otiporol := Models.TipoRol{Idtiporol: num}
	utilitarios.Request(w, "editarpaginatiporol", otiporol)
}

func FiltrarPaginaTipoRolPorId(w http.ResponseWriter, r *http.Request) {
	//Obtener el valor del nombre
	mapa := mux.Vars(r)
	id := mapa["id"]
	num, _ := strconv.Atoi(id)
	listapaginatiporol := CapaDatos.FiltrarPaginaTipoRolPorId(num)
	bytepaginatiporol, _ := json.Marshal(listapaginatiporol)
	fmt.Fprintf(w, string(bytepaginatiporol))
}
