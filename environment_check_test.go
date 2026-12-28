package wsaa

import "testing"

func TestProductionIsProduction(t *testing.T) {
	if !Production.IsProduction() {
		t.Error("Production.IsProduction() = false, want true")
	}
}

func TestTestingIsNotProduction(t *testing.T) {
	if Testing.IsProduction() {
		t.Error("Testing.IsProduction() = true, want false")
	}
}
