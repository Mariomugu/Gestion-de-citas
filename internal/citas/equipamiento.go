package citas

import "time"

type TipoEquipamiento string

const (
	Facial     TipoEquipamiento = "facial"
	Maquillaje TipoEquipamiento = "maquillaje"
	Laser      TipoEquipamiento = "laser"
	Cera       TipoEquipamiento = "cera"
)

type Equipamiento struct {
	tipo        TipoEquipamiento
	preparacion time.Duration
	limpieza    time.Duration
}
