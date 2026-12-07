package citas

import (
	"fmt"
	"time"
)

type PlanificacionSemanal struct {
	inicioSemana time.Time
	pendientes   []Peticion
	citas        []Cita
}

type SinHuecoError struct {
	Peticion Peticion
}

func (e SinHuecoError) Error() string {
	return fmt.Sprintf("no hay hueco para la petición de %s (%s)", e.Peticion.clienta, e.Peticion.servicio.nombre)
}
