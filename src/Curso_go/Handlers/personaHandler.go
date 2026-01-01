package Handlers

import (
	"curso_go/CapaDatos"
	"curso_go/Models"
	"curso_go/utilitarios"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"
)

func Persona(w http.ResponseWriter, r *http.Request) {
	//fmt.Fprintf(w, "Pagina Categoria")
	//http.Redirect(w, r, "/", 301)

	utilitarios.Request(w, "persona", nil)
}

func ListarTipoPersona(w http.ResponseWriter, r *http.Request) {
	listatipopersona := CapaDatos.ListarTipoPersona()
	bytetipopersona, _ := json.Marshal(listatipopersona)
	fmt.Fprintf(w, string(bytetipopersona))
}
func ListarPersona(w http.ResponseWriter, r *http.Request) {
	listapersona := CapaDatos.ListarPersona()
	bytepersona, _ := json.Marshal(listapersona)
	fmt.Fprintf(w, string(bytepersona))
}

func ListarPersonaSinUsuario(w http.ResponseWriter, r *http.Request) {
	listapersona := CapaDatos.ListarPersonaSinUsuario()
	bytepersona, _ := json.Marshal(listapersona)
	fmt.Fprintf(w, string(bytepersona))
}

func GuardarPersona(w http.ResponseWriter, r *http.Request) {

	type PersonaDTO struct {
		Idpersona       int    `json:"Idpersona"`
		Nombre          string `json:"Nombre"`
		Appaterno       string `json:"Appaterno"`
		Apmaterno       string `json:"Apmaterno"`
		Idtipopersona   int    `json:"Idtipopersona"`
		Fechanacimiento string `json:"Fechanacimiento"`
	}

	var dto PersonaDTO
	json.NewDecoder(r.Body).Decode(&dto)

	fecha, err := time.Parse("02/01/2006", dto.Fechanacimiento)
	if err != nil {
		http.Error(w, "Fecha inválida", http.StatusBadRequest)
		return
	}

	persona := Models.Persona{
		Idpersona:       dto.Idpersona,
		Nombre:          dto.Nombre,
		Appaterno:       dto.Appaterno,
		Apmaterno:       dto.Apmaterno,
		Idtipopersona:   dto.Idtipopersona,
		Fechanacimiento: fecha,
	}

	if persona.Idpersona == 0 {
		_, err = CapaDatos.InsertarPersona(persona)
	} else {
		_, err = CapaDatos.ActualizarPersona(persona)
	}

	if err != nil {
		fmt.Fprint(w, "0")
		return
	}

	fmt.Fprint(w, "1")
}

/* func GuardarPersona(w http.ResponseWriter, r *http.Request) {
	oPersona := Models.Persona{}
	//"3"
	data := json.NewDecoder(r.Body)
	err := data.Decode(&oPersona)
	if err != nil {
		panic("Ocurrio un error")
	}
	if oPersona.Idpersona == 0 {
		_, err := CapaDatos.InsertarPersona(oPersona)
		if err != nil {
			fmt.Fprintf(w, "0")
		}
	} else {
		_, err := CapaDatos.ActualizarPersona(oPersona)
		if err != nil {
			fmt.Fprintf(w, "0")
		}
	}
	fmt.Fprintf(w, "1")

} */

func ObtenerPersonaPorId(w http.ResponseWriter, r *http.Request) {
	//Obtener el valor del nombre
	mapa := mux.Vars(r)
	id := mapa["id"]
	numid, _ := strconv.Atoi(id)
	objpersona := CapaDatos.BuscarPersonaPorId(numid)
	bytepersona, _ := json.Marshal(objpersona)
	fmt.Fprintf(w, string(bytepersona))
}

func FiltrarPersona(w http.ResponseWriter, r *http.Request) {
	mapa := mux.Vars(r)
	nombre := mapa["nombre"]
	listapersona := CapaDatos.FiltrarPersona(nombre)
	bytepersona, _ := json.Marshal(listapersona)
	fmt.Fprintf(w, string(bytepersona))
}

func EliminarPersona(w http.ResponseWriter, r *http.Request) {
	mapa := mux.Vars(r)
	id := mapa["id"]
	num, err := strconv.Atoi(id)
	if err != nil {
		fmt.Fprintf(w, "0")
	}
	_, errores := CapaDatos.EliminarPersona(num)
	if errores != nil {
		fmt.Fprintf(w, "0")
	}
	fmt.Fprintf(w, "1")
}
