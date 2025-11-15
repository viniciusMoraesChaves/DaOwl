package models

import "time"

type Category struct {
	ID   uint
	Name string
}
type Income struct {
	ID     uint
	Amount float64
	Source string
	Date   time.Time
}

type OutCome struct {
	ID       uint
	Amount   float64
	category Category
	Note     string
	Date     time.Time
}
