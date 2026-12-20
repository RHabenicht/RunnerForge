package srcapp

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAlbinoCreationAndSave(t *testing.T) {
	ch := NewCharacter()
	ch.Attributes["Willpower"] = 6
	spent := ch.AttributeSpent()
	ch.Albino = true
	if ch.EffectiveAttribute("Willpower") != 7 || ch.RacialModifiedLimit("Willpower") != 7 || ch.AttributeSpent() != spent {
		t.Fatal("Albino Willpower must be a free racial change, not a purchased attribute")
	}
	if !strings.Contains(strings.Join(ch.Validate(), "; "), "required Albino Flaw") {
		t.Fatal("missing required free Flaw was accepted")
	}
	ch.AlbinoFlaw = "Night Blindness"
	if issues := ch.Validate(); len(issues) != 0 {
		t.Fatalf("Albino creation review: %v", issues)
	}
	if cost, _ := ch.EdgeFlawPoints(); cost != 0 {
		t.Fatal("required Albino Flaw gave Build Points")
	}
	ch.EdgesFlaws = []Possession{{Name: "Night Blindness(N)", PointCost: ptrFloat(-2)}}
	if !strings.Contains(strings.Join(ch.Validate(), "; "), "paid copy") {
		t.Fatal("required free Flaw was credited again as a paid Flaw")
	}
	ch.EdgesFlaws = nil
	path := filepath.Join(t.TempDir(), "albino.json")
	if err := SaveJSON(path, ch); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadJSON(path)
	if err != nil || !loaded.Albino || loaded.AlbinoFlaw != "Night Blindness" || loaded.EffectiveAttribute("Willpower") != 7 {
		t.Fatalf("Albino settings did not survive save: %+v, %v", loaded, err)
	}
	var sheet bytes.Buffer
	if err := loaded.ExportHTML(&sheet); err != nil || !strings.Contains(sheet.String(), "Mild sunlight allergy") || !strings.Contains(loaded.Summary(), "required Flaw: Night Blindness") {
		t.Fatal("Albino effects missing from character sheet or overview", err)
	}
	loaded.Albino, loaded.AlbinoFlaw = false, ""
	if loaded.EffectiveAttribute("Willpower") != 6 || loaded.RacialModifiedLimit("Willpower") != 6 {
		t.Fatal("removing Albino did not reverse its Willpower modifier")
	}
}

func TestAlbinoShapeshifterKeepsBothTraits(t *testing.T) {
	ch := makeShifter(t, "Fox")
	ch.Albino, ch.AlbinoFlaw = true, "Color Blind"
	for _, form := range []string{"Human", "Animal"} {
		if ch.FormAttribute("Willpower", form) != 5 {
			t.Fatalf("Albino Fox %s Willpower = %d", form, ch.FormAttribute("Willpower", form))
		}
	}
	if ch.RacialModifiedLimit("Willpower") != 8 || len(ch.Validate()) != 0 {
		t.Fatalf("Albino shapeshifter limit or validation: %v", ch.Validate())
	}
	path := filepath.Join(t.TempDir(), "fox.json")
	if err := SaveJSON(path, ch); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadJSON(path)
	if err != nil || loaded.Shapeshifter == nil || loaded.Shapeshifter.Species != "Fox" || !loaded.Albino || loaded.AlbinoFlaw != "Color Blind" {
		t.Fatalf("shapeshifter and Albino status did not survive save: %+v, %v", loaded, err)
	}
}

func TestLegacyAlbinoFlagRequiresFlawReview(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("testdata", "archStreetMage.sr3"))
	if err != nil {
		t.Fatal(err)
	}
	legacy := strings.Replace(string(data), "chkAlbino=False", "chkAlbino=True\r\nAlbinoSel=3", 1)
	ch, err := ParseLegacy(legacy)
	if err != nil || !ch.Albino || ch.AlbinoFlaw != "" || !strings.Contains(strings.Join(ch.LegacyWarnings, "; "), "AlbinoSel: 3") {
		t.Fatalf("legacy Albino flag lost or selection guessed: %+v, %v", ch, err)
	}
}
