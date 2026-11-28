package citas

import "time"

type TipoServicio string

const (
	LimpiezaFacial      TipoServicio = "Limpieza facial"
	TratamientoFacial   TipoServicio = "Tratamiento facial"
	MaquillajeDeDia     TipoServicio = "Maquillaje de dia"
	MaquillajeMadrina   TipoServicio = "Maquillaje madrina"
	MaquillajeNovia     TipoServicio = "Maquillaje novia"
	CeraLabiosYCejas    TipoServicio = "Cera labios y cejas"
	CeraMediasPiernas   TipoServicio = "Cera medias piernas"
	CeraCompleta        TipoServicio = "Cera completa"
	LaserInglesYAxilas  TipoServicio = "Laser ingles y axilas"
	LaserPiernasEnteras TipoServicio = "Laser piernas enteras"
	LaserEspalda        TipoServicio = "Laser espalda"
)

type Servicio struct {
	tipo         TipoServicio
	duracion     time.Duration
	equipamiento Equipamiento
}
