package srcapp

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestStressRulesSaveAndDefault(t *testing.T) {
	c := NewCharacter()
	if c.StressRules {
		t.Fatal("new characters must default off")
	}
	p := filepath.Join(t.TempDir(), "character.json")
	if err := SaveJSON(p, c); err != nil {
		t.Fatal(err)
	}
	r, err := LoadJSON(p)
	if err != nil || r.StressRules {
		t.Fatalf("legacy-compatible default: %v %v", r, err)
	}
	c.StressRules = true
	if err := SaveJSON(p, c); err != nil {
		t.Fatal(err)
	}
	r, err = LoadJSON(p)
	if err != nil || !r.StressRules {
		t.Fatalf("enabled round trip: %v %v", r, err)
	}
	r.StressRules = false
	if err := SaveJSON(p, r); err != nil {
		t.Fatal(err)
	}
	r, err = LoadJSON(p)
	if err != nil || r.StressRules {
		t.Fatalf("disabled round trip: %v %v", r, err)
	}
}

func TestStressRulesAdvisories(t *testing.T) {
	c := NewCharacter()
	c.Career = true
	index := 5.4
	essence := 1.0
	c.LegacyEssence = &essence
	c.Bioware = []Possession{{CatalogID: 4671, Name: "Used implant", BioQuality: "used", BioIndex: &index}}
	before := c.BiowareBurden()
	for _, enabled := range []bool{false, true, false} {
		c.StressRules = enabled
		issues := strings.Join(c.BiowareQualityIssues(), "\n")
		if !strings.Contains(issues, "verify transplantability") {
			t.Fatal("unrelated warning lost")
		}
		if strings.Contains(issues, "permanent Stress point") != enabled {
			t.Fatalf("wrong used implant warning: %s", issues)
		}
		if strings.Contains(c.BiowareBurdenSummary(), "Light Stress") != enabled {
			t.Fatal("incorrect Stress advisory")
		}
		if c.BiowareBurden() != before {
			t.Fatal("independent Bio Index mechanics changed")
		}
		if c.Bioware[0].BioQuality != "used" {
			t.Fatal("implant modified")
		}
	}
}
