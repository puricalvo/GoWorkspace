package Models

import "errors"

type Categoria struct {
	IdCategoria  int
	Nombre       string
	Descripcion  string
	ExisteError  bool
	MensajeError string
}

func MaximoNombreCategoria(nombre string) error {
	if len(nombre) > 150 {
		return errors.New("El nombre de la categoria maximo tiene que tener 150 caracteres")
	}
	return nil
}

func MaximoDescripcionCategoria(descripcion string) error {
	if len(descripcion) > 800 {
		return errors.New("La descripcion de la categoria maximo tiene que tener 800 caracteres")
	}
	return nil
}
