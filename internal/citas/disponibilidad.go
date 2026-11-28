package citas

import "time"

type Disponibilidad struct {
	dias  []time.Weekday
	desde time.Duration
	hasta time.Duration
}
