package utilitarios

import (
	"crypto/sha256"
	"curso_go/db"
	"encoding/hex"
	"errors"
	"fmt"
	"html/template"
	"io/ioutil"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

func GenerarURL(uri, host, protocolo string, mapa map[string]string) string {
	u, _ := url.Parse(uri)
	u.Host = host
	u.Scheme = protocolo
	mapaFuncion := u.Query()
	for key, value := range mapa {
		mapaFuncion.Add(key, value)
	}
	u.RawQuery = mapaFuncion.Encode()
	return u.String()
}

func Saludar() {
	fmt.Println("Hola amigos como estan")
}

var mapa = template.FuncMap{
	"Bienvenido": Bienvenido,
}

/* var templateTodos = template.Must(
	template.New("T").Funcs(mapa).
	ParseFiles("../html/persona/persona.html",
	"../html/principal/index.html",
	"../html/categoria/categoria.html",
	"../html/producto/producto.html",
	"../html/includes/mensaje.html",
)) */

var templateTodos = template.Must(
	template.New("T").Funcs(mapa).
		ParseGlob("../html/**/*.html"))

var templateError = template.Must(
	template.ParseFiles("../html/error/error.html"))

func Request(w http.ResponseWriter, nombrepagina string, estructura interface{}) {
	w.Header().Set("Content-Type", "text/html")
	err := templateTodos.ExecuteTemplate(w, nombrepagina, estructura)
	if err != nil {
		w.WriteHeader(500)
		templateError.Execute(w, nil)
	}
}

func RequestURL(metodo, url string) string {
	//url := utilitarios.GenerarURL("/productos", "localhost:8000", "http", nil)
	//fmt.Println(url)
	r, e := http.NewRequest(metodo, url, nil)
	if e != nil {
		panic("Hubo un problema con el request")
	}
	cliente := &http.Client{}
	rpta, e := cliente.Do(r)
	if e != nil {
		panic("Hubo un problema con el cliente")
	}
	bytes, err := ioutil.ReadAll(rpta.Body)
	if err != nil {
		panic("Ocurrio un problema al leer")
	}
	return string(bytes)
	//fmt.Println("Status", rpta.Status)
	//fmt.Println("Body", string(bytes))
}

func Bienvenido() string {
	return "Bienvenido a la pagina"
}

func Required(valor string, nombrecampo string) error {
	if valor == "" {
		return errors.New("El campo " + nombrecampo + " debe ser obligatorio")
	}
	return nil
}

func MaxLength(valor, nombrecampo string, longitudMaxima int) error {
	if len(valor) > longitudMaxima {
		return errors.New("La longitud maxima del campo " + nombrecampo + " es " + strconv.Itoa(longitudMaxima))
	}
	return nil
}

func MinLength(valor, nombrecampo string, longitudMinima int) error {
	if len(valor) < longitudMinima {
		return errors.New("La longitud minima del campo " + nombrecampo + " es " + strconv.Itoa(longitudMinima))
	}
	return nil
}

func ValidarEntero(valor, nombrecampo string) error {
	_, err := strconv.Atoi(valor)
	if err != nil {
		return errors.New("El valor del campo " + nombrecampo + " debe ser entero")
	}
	return nil
}

func ValidarDecimal(valor, nombrecampo string) error {
	_, err := strconv.ParseFloat(valor, 64)
	if err != nil {
		return errors.New("El valor del campo " + nombrecampo + " debe ser decimal")
	}
	return nil
}

func ExisteInsertar(tabla, campo, valor string) error {

	sql := "select count(*) from " + tabla + " where upper(" + campo + ")='" + strings.ToUpper(valor) + "'"
	var cantidad int
	db.Open()
	rows, _ := db.Query(sql)
	for rows.Next() {
		rows.Scan(&cantidad)
	}

	db.Close()
	if cantidad > 0 {
		return errors.New("Ya existe el campo " + campo + " llamado " + valor)
	} else {
		return nil
	}
}

func ExisteActualizar(tabla, campo, valor, campoid string, id int) error {

	sql := "select count(*) from " + tabla + " where upper(" + campo + ")='" + strings.ToUpper(valor) +
		"' and " + campoid + "!=" + strconv.Itoa(id)
	var cantidad int
	db.Open()
	rows, _ := db.Query(sql)
	for rows.Next() {
		rows.Scan(&cantidad)
	}

	db.Close()
	if cantidad > 0 {
		return errors.New("Ya existe el campo " + campo + " llamado " + valor)
	} else {
		return nil
	}
}

func Cifrar(claveACifrar string) string {
	bytecifrado := sha256.Sum256([]byte(claveACifrar))
	claveCifrada := hex.EncodeToString(bytecifrado[:])
	return claveCifrada
}

func CrearCookie(w http.ResponseWriter, nombre string, valor string) {

	cookie := &http.Cookie{
		Name:  nombre,
		Value: valor,
		Path:  "/",
	}
	http.SetCookie(w, cookie)
}

func EliminarCookie(w http.ResponseWriter, nombre string, valor string) {

	cookie := &http.Cookie{
		Name:   nombre,
		Value:  valor,
		Path:   "/",
		MaxAge: -1,
	}
	http.SetCookie(w, cookie)
}
