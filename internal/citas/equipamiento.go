package citas

import "time"

type Equipamiento struct {
	nombre      string
	preparacion time.Duration
	limpieza    time.Duration
}

var (
	Facial     = Equipamiento{nombre: "facial", preparacion: 10 * time.Minute, limpieza: 5 * time.Minute}
	Maquillaje = Equipamiento{nombre: "maquillaje", preparacion: 5 * time.Minute, limpieza: 5 * time.Minute}
	Laser      = Equipamiento{nombre: "laser", preparacion: 15 * time.Minute, limpieza: 10 * time.Minute}
	Cera       = Equipamiento{nombre: "cera", preparacion: 20 * time.Minute, limpieza: 5 * time.Minute}
)
