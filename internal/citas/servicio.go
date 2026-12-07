package citas

import "time"

type Servicio struct {
	nombre       string
	duracion     time.Duration
	equipamiento Equipamiento
}

var (
	LimpiezaFacial      = Servicio{nombre: "Limpieza facial", duracion: 75 * time.Minute, equipamiento: Facial}
	TratamientoFacial   = Servicio{nombre: "Tratamiento facial", duracion: 75 * time.Minute, equipamiento: Facial}
	MaquillajeDeDia     = Servicio{nombre: "Maquillaje de dia", duracion: 60 * time.Minute, equipamiento: Maquillaje}
	MaquillajeMadrina   = Servicio{nombre: "Maquillaje madrina", duracion: 75 * time.Minute, equipamiento: Maquillaje}
	MaquillajeNovia     = Servicio{nombre: "Maquillaje novia", duracion: 75 * time.Minute, equipamiento: Maquillaje}
	CeraLabiosYCejas    = Servicio{nombre: "Cera labios y cejas", duracion: 15 * time.Minute, equipamiento: Cera}
	CeraMediasPiernas   = Servicio{nombre: "Cera medias piernas", duracion: 20 * time.Minute, equipamiento: Cera}
	CeraCompleta        = Servicio{nombre: "Cera completa", duracion: 60 * time.Minute, equipamiento: Cera}
	LaserInglesYAxilas  = Servicio{nombre: "Laser ingles y axilas", duracion: 20 * time.Minute, equipamiento: Laser}
	LaserPiernasEnteras = Servicio{nombre: "Laser piernas enteras", duracion: 40 * time.Minute, equipamiento: Laser}
	LaserEspalda        = Servicio{nombre: "Laser espalda", duracion: 25 * time.Minute, equipamiento: Laser}
)
