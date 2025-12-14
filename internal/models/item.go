package models

import "time"

type Item struct {
	ID           int
	Name         string
	Price        float64
	PurchaseDate time.Time
	CategoryID   int
}

func (i Item) UsageDays() int {
	return int(time.Since(i.PurchaseDate).Hours() / 24)
}
