package citas

import "time"

type Turno struct {
	dia    time.Weekday
	inicio time.Duration
	fin    time.Duration
}

var horario = []Turno{
	{dia: time.Tuesday, inicio: 9*time.Hour + 30*time.Minute, fin: 13 * time.Hour},
	{dia: time.Tuesday, inicio: 16 * time.Hour, fin: 20 * time.Hour},
	{dia: time.Wednesday, inicio: 16 * time.Hour, fin: 20 * time.Hour},
	{dia: time.Thursday, inicio: 9*time.Hour + 30*time.Minute, fin: 13 * time.Hour},
	{dia: time.Thursday, inicio: 16 * time.Hour, fin: 20 * time.Hour},
	{dia: time.Friday, inicio: 9*time.Hour + 30*time.Minute, fin: 13 * time.Hour},
	{dia: time.Friday, inicio: 16 * time.Hour, fin: 20 * time.Hour},
	{dia: time.Saturday, inicio: 9 * time.Hour, fin: 14 * time.Hour},
}
