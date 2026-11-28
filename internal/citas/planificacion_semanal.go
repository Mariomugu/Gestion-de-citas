package citas

import "time"

type PlanificacionSemanal struct {
	semana      time.Time
	solicitudes []Solicitud
	citas       []Cita
}
