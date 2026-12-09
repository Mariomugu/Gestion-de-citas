package citas

type Peticion struct {
	servicio       Servicio
	disponibilidad map[Franja]struct{}
}
