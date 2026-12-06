package srcapp

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestWiredActivation(t *testing.T) {
	c := limbFixture()
	c.Cyberware = []Possession{{CatalogID: 4077, Grade: "alpha"}}
	off := 0
	one := 1
	if c.ConfigureInitiative(&off, nil) == nil {
		t.Fatal("untriggered off")
	}
	c.Cyberware = append(c.Cyberware, Possession{CatalogID: 4078, Grade: "basic"})
	if c.ConfigureInitiative(&off, nil) == nil {
		t.Fatal("mismatched trigger")
	}
	c.Cyberware[1].Grade = "alpha"
	if err := c.ConfigureInitiative(&off, nil); err != nil {
		t.Fatal(err)
	}
	if c.Reaction() != 6 || c.InitiativeDice() != 1 {
		t.Fatal(c.Reaction(), c.InitiativeDice())
	}
	if c.ConfigureInitiative(&one, nil) == nil {
		t.Fatal("normal trigger intermediate")
	}
	c.Cyberware = []Possession{{CatalogID: 4079}}
	if err := c.ConfigureInitiative(&one, nil); err != nil {
		t.Fatal(err)
	}
	if c.Reaction() != 8 || c.InitiativeDice() != 2 {
		t.Fatal(c.Reaction(), c.InitiativeDice())
	}
	c.Cyberware = nil
	if len(c.ModeIssues()) == 0 {
		t.Fatal("orphan state")
	}
}
func TestRiggedAndAstralProfiles(t *testing.T) {
	c := limbFixture()
	c.Cyberware = []Possession{{CatalogID: 4077}, {CatalogID: 4620}, {CatalogID: 4004}}
	r, ok := c.RiggedProfile()
	if !ok || r.Reaction != 10 || r.Dice != 3 || r.Pool != 10 {
		t.Fatal(r, ok)
	}
	c.Bioware = []Possession{{CatalogID: 4688}}
	r, _ = c.RiggedProfile()
	if r.Reaction != 10 {
		t.Fatal("toner changed rigging", r)
	}
	c.Cyberware = append(c.Cyberware, Possession{CatalogID: 3926})
	if _, ok = c.RiggedProfile(); ok {
		t.Fatal("incompatible rig")
	}
	c = limbFixture()
	c.Priority["Magic"] = "A"
	r, ok = c.AstralProfile()
	if !ok || r.Reaction != 6 || r.InitiativeBase != 26 || r.Dice != 1 || r.Pool != 9 {
		t.Fatal(r, ok)
	}
	c.Priority["Magic"] = "B"
	if _, ok = c.AstralProfile(); ok {
		t.Fatal("aspected projection")
	}
}
func TestMatrixProfilesAndPersistence(t *testing.T) {
	c := limbFixture()
	c.Cyberware = []Possession{{CatalogID: 4077}, {CatalogID: 4272}, {CatalogID: 4282}}
	m := &MatrixSetup{MPCP: 8, ResponseIncrease: 2, Interface: "hot", Connection: "pure dni"}
	if err := c.ConfigureInitiative(nil, m); err != nil {
		t.Fatal(err)
	}
	r, ok := c.MatrixProfile()
	if !ok || r.Reaction != 12 || r.Dice != 4 || r.Pool != 9 {
		t.Fatal(r, ok)
	}
	m = c.MatrixSetup
	m.Interface = "cold"
	r, _ = c.MatrixProfile()
	if r.Reaction != 6 || r.Dice != 1 || r.Pool != 0 {
		t.Fatal(r)
	}
	m.Interface = "hot"
	m.Connection = "trodes"
	m.RealityFilter = true
	r, _ = c.MatrixProfile()
	if r.Reaction != 6 || r.Dice != 2 || r.Pool != 9 {
		t.Fatal(r)
	}
	m.ResponseIncrease = 3
	if _, ok = c.MatrixProfile(); ok {
		t.Fatal("excess response")
	}
	m.ResponseIncrease = 2
	b, e := json.Marshal(c)
	if e != nil {
		t.Fatal(e)
	}
	var restored Character
	if e = json.Unmarshal(b, &restored); e != nil {
		t.Fatal(e)
	}
	if restored.MatrixSetup == nil || *restored.MatrixSetup != *m {
		t.Fatal("save roundtrip")
	}
	var out bytes.Buffer
	if e = restored.ExportHTML(&out); e != nil {
		t.Fatal(e)
	}
	if !strings.Contains(out.String(), "Matrix (hot, trodes)") {
		t.Fatal("missing profile")
	}
}
