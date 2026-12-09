package citas

import "time"

type Franja struct {
	dia    time.Weekday
	inicio time.Duration
	fin    time.Duration
}
