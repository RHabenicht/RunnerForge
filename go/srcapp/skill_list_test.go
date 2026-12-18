package srcapp

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSkillListImportOverlayAndCharacterRoundTrip(t *testing.T) {
	directory := t.TempDir()
	csvPath := filepath.Join(directory, "NightLife skills.csv")
	rows := "name,category,linked_attribute,group\nData Tracking,Knowledge,,Investigations\nMythos:Folklore,Knowledge,,Academic\nImpulseware Operation,Active,Quickness,Technical\n"
	if err := os.WriteFile(csvPath, []byte(rows), 0600); err != nil {
		t.Fatal(err)
	}
	list, err := LoadSkillList(csvPath)
	if err != nil || list.Name != "NightLife skills" || len(list.Skills) != 3 || list.Skills[0].LinkedAttribute != "Intelligence" {
		t.Fatalf("CSV import: %+v, %v", list, err)
	}
	base, err := LoadCatalogue()
	if err != nil {
		t.Fatal(err)
	}
	extended, err := base.WithSkillList(list)
	if err != nil {
		t.Fatal(err)
	}
	for _, query := range []string{"Data Tracking", "Mythos:Folklore", "Impulseware Operation"} {
		if len(extended.Search(query, "skills", 20)) != 1 {
			t.Fatalf("missing imported skill %s", query)
		}
	}
	if len(extended.Search("Pistols", "Active skills", 20)) == 0 || len(extended.Search("Mythos:Folklore", "Knowledge skills", 20)) != 1 || len(extended.Search("Mythos:Folklore", "Language skills", 20)) != 0 {
		t.Fatal("skill category filter")
	}
	ch := NewCharacter()
	for _, name := range []string{"Mythos:Folklore", "Impulseware Operation"} {
		if err := ch.AddPlayerItem(extended.Search(name, "skills", 1)[0]); err != nil {
			t.Fatal(err)
		}
	}
	if ch.Skills[0].Class() != "Knowledge" || ch.Skills[0].Link() != "Intelligence" || ch.Skills[1].Class() != "Active" || ch.Skills[1].Link() != "Quickness" {
		t.Fatalf("wrong custom skill links: %+v", ch.Skills)
	}
	characterPath := filepath.Join(directory, "character.json")
	if err := SaveJSON(characterPath, ch); err != nil {
		t.Fatal(err)
	}
	reopened, err := LoadJSON(characterPath)
	if err != nil || reopened.Skills[1].Link() != "Quickness" {
		t.Fatalf("custom link lost on character save: %+v, %v", reopened, err)
	}
	list.Mode = "replace"
	onlyCustom, err := base.WithSkillList(list)
	if err != nil || len(onlyCustom.Search("", "skills", 1000)) != 3 || len(onlyCustom.Search("Pistols", "skills", 10)) != 0 {
		t.Fatalf("replace mode: %v", err)
	}
	jsonPath := filepath.Join(directory, "gm-list.json")
	if err := SaveSkillList(jsonPath, list); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadSkillList(jsonPath)
	if err != nil || loaded.Mode != "replace" || len(loaded.Skills) != 3 {
		t.Fatalf("JSON round trip: %+v, %v", loaded, err)
	}
	exportCSV := filepath.Join(directory, "export.csv")
	if err := SaveSkillList(exportCSV, loaded); err != nil {
		t.Fatal(err)
	}
	loadedCSV, err := LoadSkillList(exportCSV)
	if err != nil || loadedCSV.Mode != "extend" || len(loadedCSV.Skills) != 3 {
		t.Fatalf("CSV export round trip: %+v, %v", loadedCSV, err)
	}
	list.Mode = "bundled"
	bundled, err := base.WithSkillList(list)
	if err != nil || len(bundled.Search("Mythos:Folklore", "skills", 10)) != 0 || len(bundled.Search("Pistols", "skills", 10)) == 0 {
		t.Fatalf("bundled mode: %v", err)
	}
}

func TestStoredSkillListLoadsForNextCharacter(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	list := SkillList{Name: "GM skills", Mode: "replace", Skills: []SkillDefinition{{Name: "Data Tracking", Category: "Knowledge"}}}
	if err := SaveStoredSkillList(list); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadStoredSkillList()
	if err != nil || loaded.Mode != "replace" || loaded.Skills[0].LinkedAttribute != "Intelligence" {
		t.Fatalf("stored skill list: %+v, %v", loaded, err)
	}
}

func TestSkillListRejectsMissingLinkAndDuplicates(t *testing.T) {
	for _, list := range []SkillList{
		{Mode: "extend", Skills: []SkillDefinition{{Name: "Custom gun", Category: "Active"}}},
		{Mode: "extend", Skills: []SkillDefinition{{Name: "One", Category: "Language", LinkedAttribute: "Strength"}}},
		{Mode: "extend", Skills: []SkillDefinition{{Name: "One", Category: "Knowledge"}, {Name: "one", Category: "Active", LinkedAttribute: "Body"}}},
		{Mode: "extend", Skills: []SkillDefinition{{Name: "Area Knowledge: Seattle", Category: "Active", LinkedAttribute: "Body"}}},
		{Mode: "extend", Skills: []SkillDefinition{{Name: "Area Knowledge:", Category: "Knowledge"}}},
	} {
		if _, err := list.Validated(); err == nil {
			t.Fatalf("invalid skill list accepted: %+v", list)
		}
	}
}

func TestExplicitCustomCategoryOverridesBundledName(t *testing.T) {
	base, err := LoadCatalogue()
	if err != nil {
		t.Fatal(err)
	}
	list := SkillList{Mode: "extend", Skills: []SkillDefinition{{Name: "AC:History", Category: "Active", LinkedAttribute: "Willpower"}}}
	custom, err := base.WithSkillList(list)
	if err != nil {
		t.Fatal(err)
	}
	items := custom.Search("AC:History", "skills", 10)
	if len(items) != 1 || items[0].SkillClass() != "Active" {
		t.Fatalf("skill override: %+v", items)
	}
	ch := NewCharacter()
	if err := ch.AddPlayerItem(items[0]); err != nil {
		t.Fatal(err)
	}
	if ch.Skills[0].Class() != "Active" || ch.Skills[0].Link() != "Willpower" {
		t.Fatalf("custom category/link lost: %+v", ch.Skills[0])
	}
}
