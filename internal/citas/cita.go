package citas

import "time"

type Cita struct {
	solicitud Solicitud
	inicio    time.Time
}
