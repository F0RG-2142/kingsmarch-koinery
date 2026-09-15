package model

import "time"

type Recommendation struct {
	Name        string
	Display     string
	Current     float64
	BuyTarget   float64
	SellTarget  float64
	BulkSell    float64
	HalfLife    time.Duration
	ProfitPer1k float64
	GoldKnown   bool
}
