package citas

import (
	"fmt"
	"time"
)

type PlanificacionSemanal struct {
	inicioSemana time.Time
	citas        map[time.Weekday]map[time.Duration]Peticion
}

type SinHuecoError struct {
	Peticion Peticion
}

func (e SinHuecoError) Error() string {
	return fmt.Sprintf("no hay hueco para la petición de %s (%s)", e.Peticion.clienta, e.Peticion.servicio.nombre)
}
