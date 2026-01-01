package main

import (
	"fmt"
	"html/template"
	"net/http"
)

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Mi pagina principal")
	})
	http.HandleFunc("/productos", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Pagina Productos")

		fmt.Println("URL", r.URL)
		mapa := r.URL.Query()
		mapa.Add("precio", "10")
		fmt.Println(mapa.Encode())
		fmt.Println("Raw Query (Parametros) ", r.URL.RawQuery)
		fmt.Println("Id Producto ", r.URL.Query().Get("idproducto"))
		fmt.Println("Nombre ", r.URL.Query().Get("nombre"))

	})
	http.HandleFunc("/categorias", func(w http.ResponseWriter, r *http.Request) {
		//fmt.Fprintf(w, "Pagina Categoria")
		//http.Redirect(w, r, "/", 301)
		template, err := template.ParseFiles("../html/principal/index.html")
		if err != nil {
			panic("Ocurrio un error")
		}
		template.Execute(w, nil)
	})

	http.HandleFunc("/carrito", func(w http.ResponseWriter, r *http.Request) {
		//fmt.Fprintf(w, "Pagina Categoria")
		//http.Redirect(w, r, "/", 301)
		oPersona := Persona{IdPersona: 1, Nombre: "Puri", ApPaterno: "Calvo", Edad: 19, EsHombre: false}
		template, err := template.ParseFiles("../html/categoria/categoria.html")
		if err != nil {
			panic("Ocurrio un error")
		}
		template.Execute(w, oPersona)
	})

	http.HandleFunc("/venta", func(w http.ResponseWriter, r *http.Request) {
		//fmt.Fprintf(w, "Pagina Categoria")
		//http.Redirect(w, r, "/", 301)
		oPasatiempo := []Pasatiempo{
			Pasatiempo{Nombre: "Correr", Descripcion: "Ejercicio"},
			Pasatiempo{Nombre: "Dormir", Descripcion: "Soñar"},
		}
		oAmigos := []string{"Eduardo", "Licito", "Jorge", "Grabiel"}
		oPersona := Persona{IdPersona: 1, Nombre: "Puri", ApPaterno: "Calvo",
			Edad: 19, EsHombre: false, Amigos: oAmigos, Hobby: oPasatiempo}

		template := template.Must(template.ParseFiles("../html/producto/producto.html"))

		template.Execute(w, oPersona)
	})

	http.HandleFunc("/persona", func(w http.ResponseWriter, r *http.Request) {
		//fmt.Fprintf(w, "Pagina Categoria")
		//http.Redirect(w, r, "/", 301)
		oPasatiempo := []Pasatiempo{
			Pasatiempo{Nombre: "Correr", Descripcion: "Ejercicio"},
			Pasatiempo{Nombre: "Dormir", Descripcion: "Soñar"},
		}
		oAmigos := []string{"Eduardo", "Licito", "Jorge", "Grabiel"}
		oPersona := Persona{IdPersona: 1, Nombre: "Puri", ApPaterno: "Calvo", Edad: 19, EsHombre: false, Amigos: oAmigos, Hobby: oPasatiempo}
		mapa := template.FuncMap{
			"Bienvenido":       Bienvenido,
			"BienvenidoNombre": BienvenidoNombre,
		}
		templatet := template.Must(template.New("persona.html").Funcs(mapa).ParseFiles("../html/persona/persona.html", "../html/includes/mensaje.html"))

		templatet.Execute(w, oPersona)
	})

	http.HandleFunc("/noencontro", func(w http.ResponseWriter, r *http.Request) {

		http.NotFound(w, r)
	})
	http.HandleFunc("/error", func(w http.ResponseWriter, r *http.Request) {

		http.Error(w, "Error en el servidor", 500)
	})

	http.ListenAndServe(":8000", nil)
}

type Pasatiempo struct {
	Nombre      string
	Descripcion string
}

type Persona struct {
	IdPersona int
	Nombre    string
	ApPaterno string
	Edad      int
	EsHombre  bool
	Amigos    []string
	Hobby     []Pasatiempo
}

func Bienvenido() string {
	return "Bienvenido a la pagina"
}

func BienvenidoNombre(nombrePagina string) string {
	return "Bienvenido a la pagina " + nombrePagina
}
