package gold

import (
	_ "embed"
	"encoding/json"
	"fmt"
)

//go:embed gold_costs.json
var goldCostsJSON []byte

var costs = loadCosts()

func loadCosts() map[string]float64 {
	var f struct {
		Costs map[string]float64 `json:"costs"`
	}
	if err := json.Unmarshal(goldCostsJSON, &f); err != nil {
		panic(fmt.Sprintf("gold: embedded gold_costs.json is invalid: %v", err))
	}
	return f.Costs
}

func CostPerUnit(item string) (float64, bool) {
	c, ok := costs[item]
	return c, ok
}
