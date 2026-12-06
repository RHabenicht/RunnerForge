package srcapp

import (
	"bytes"
	"strings"
	"testing"
)

func TestBonusAttributePointAffectsDerivedRatingWithoutSpendingAttributePoints(t *testing.T) {
	cat, err := LoadCatalogue()
	if err != nil {
		t.Fatal(err)
	}
	for i, attribute := range []string{"Body", "Quickness", "Strength", "Charisma", "Intelligence", "Willpower"} {
		ch := NewCharacter()
		beforeSpent := ch.AttributeSpent()
		found := false
		for _, item := range cat.Entries {
			if item.ID == 7410+i {
				ch.AddItem(item)
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("missing %s Edge", attribute)
		}
		if got := ch.EffectiveAttribute(attribute); got != 2 {
			t.Fatalf("%s after purchase = %d, want 2", attribute, got)
		}
		if ch.AttributeSpent() != beforeSpent || ch.Attributes[attribute] != 1 {
			t.Fatalf("%s Edge incorrectly charged an attribute point", attribute)
		}
		var sheet bytes.Buffer
		if err := ch.ExportHTML(&sheet); err != nil || !strings.Contains(sheet.String(), ">2</td>") {
			t.Fatalf("%s not reflected in sheet: %v", attribute, err)
		}
		ch.EdgesFlaws = nil
		if got := ch.EffectiveAttribute(attribute); got != 1 {
			t.Fatalf("%s after Edge removal = %d, want 1", attribute, got)
		}
	}
}

func TestBonusAttributePointMayBeSelectedOnlyOnce(t *testing.T) {
	c := NewCharacter()
	c.EdgesFlaws = []Possession{{CatalogID: 7410, Name: "Bonus Attribute Point(BOD)", PointCost: ptrFloat(2)}, {CatalogID: 7411, Name: "Bonus Attribute Point(QCK)", PointCost: ptrFloat(2)}}
	_, issues := c.EdgeFlawPoints()
	if !strings.Contains(strings.Join(issues, "; "), "only once") {
		t.Fatal(issues)
	}
}

func ptrFloat(n float64) *float64 { return &n }
