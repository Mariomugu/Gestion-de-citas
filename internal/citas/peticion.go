package citas

type Peticion struct {
	clienta        string
	servicio       Servicio
	disponibilidad []Franja
}
