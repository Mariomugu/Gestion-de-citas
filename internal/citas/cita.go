package citas

import "time"

type Cita struct {
	peticion Peticion
	dia      time.Weekday
	inicio   time.Duration
}
