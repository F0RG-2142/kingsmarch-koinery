package gold

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"sync"
)

// gold_costs.json is captured from poe2db item pages (the "Currency Exchange"
// field). Each value is the gold cost to exchange one unit of that item.
//
//go:embed gold_costs.json
var goldCostsJSON []byte

type goldCostFile struct {
	Source   string             `json:"source"`
	Captured string             `json:"captured"`
	Note     string             `json:"note"`
	Costs    map[string]float64 `json:"costs"`
}

var (
	loadOnce sync.Once
	costs    map[string]float64
	loadErr  error
)

func load() {
	loadOnce.Do(func() {
		var f goldCostFile
		if err := json.Unmarshal(goldCostsJSON, &f); err != nil {
			loadErr = fmt.Errorf("parse gold costs: %w", err)
			return
		}
		costs = f.Costs
	})
}

// CostPerUnit returns the exchange gold cost to receive one unit of the given
// currency. The second return is false when the item has no known cost.
//
// The Currency Exchange charges gold per unit of the item you receive. When a
// trade buys the tracked currency, the fee is cost-per-unit times the quantity.
func CostPerUnit(item string) (float64, bool) {
	load()
	if loadErr != nil {
		return 0, false
	}
	c, ok := costs[item]
	return c, ok
}

// Count returns how many currencies have a known gold cost.
func Count() int {
	load()
	return len(costs)
}

// Error reports any failure loading the embedded cost table.
func Error() error {
	load()
	return loadErr
}
