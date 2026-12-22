package srcapp

import (
	"path/filepath"
	"testing"
)

func TestDetailedLifestyleSourcePriceAndSave(t *testing.T) {
	d := DetailedLifestyle{Name: "Wally's apartment", Area: 3, Comforts: 4, Entertainment: 2, Furnishings: 3, Security: 4, Space: 4, Months: 3}
	p, err := d.Possession()
	if err != nil || *p.UnitCost != 6650 || d.Points() != 20 {
		t.Fatalf("SSG p.128 example: %+v %v", p, err)
	}
	ch := NewCharacter()
	ch.Lifestyles = append(ch.Lifestyles, p)
	if got := ch.ResourceAllocation().Spent; got != 19950 {
		t.Fatalf("three months: %d", got)
	}
	path := filepath.Join(t.TempDir(), "lifestyle.json")
	if err := SaveJSON(path, ch); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadJSON(path)
	if err != nil || loaded.Lifestyles[0].DetailedLifestyle.Area != 3 || *loaded.Lifestyles[0].UnitCost != 6650 {
		t.Fatalf("lifestyle round trip: %+v %v", loaded, err)
	}
	for _, bad := range []DetailedLifestyle{
		{Area: -1, Space: 4, Months: 1},
		{Area: 7, Months: 1},
		{Area: 3, Comforts: 3, Entertainment: 3, Furnishings: 3, Security: 3, Space: 3}, // invalid paid months
	} {
		if _, err := bad.MonthlyCost(); err == nil {
			t.Fatalf("accepted invalid lifestyle: %+v", bad)
		}
	}
}
