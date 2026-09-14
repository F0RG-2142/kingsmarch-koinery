package gold

import "testing"

func TestCostPerUnitKnown(t *testing.T) {
	c, ok := CostPerUnit("divine")
	if !ok {
		t.Fatal("divine should have a known gold cost")
	}
	if c != 800 {
		t.Fatalf("divine gold cost = %v, want 800", c)
	}
}

func TestCostPerUnitUnknown(t *testing.T) {
	if _, ok := CostPerUnit("not-a-real-currency"); ok {
		t.Fatal("unknown item should not have a gold cost")
	}
}

func TestCount(t *testing.T) {
	if Count() == 0 {
		t.Fatal("embedded gold cost table is empty")
	}
	if err := Error(); err != nil {
		t.Fatalf("embedded gold costs failed to load: %v", err)
	}
}
