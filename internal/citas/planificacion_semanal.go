package citas

import "errors"

type PlanificacionSemanal struct {
	pendientes []Peticion
	citas      []Cita
}

var ErrSinHueco = errors.New("no hay hueco en el horario de Eva que encaje con la disponibilidad de la clienta")
