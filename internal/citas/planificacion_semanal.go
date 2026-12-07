package citas

import "fmt"

type PlanificacionSemanal struct {
	pendientes []Peticion
	citas      []Cita
}

type SinHuecoError struct {
	Peticion Peticion
}

func (e SinHuecoError) Error() string {
	return fmt.Sprintf("no hay hueco para la petición de %s (%s)", e.Peticion.clienta, e.Peticion.servicio.nombre)
}
