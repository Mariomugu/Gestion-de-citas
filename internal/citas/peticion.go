package citas

type Peticion struct {
	clienta        string
	servicio       Servicio
	disponibilidad map[Franja]struct{}
}
