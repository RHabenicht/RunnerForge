package main

import (
	"nsrcgii/srcapp"
	"path/filepath"
	"testing"
)

func TestRaceEditorPriorityRoundTrip(t *testing.T) {
	for _, priority := range racePriorityOptions {
		t.Run(priority, func(t *testing.T) {
			race, err := parseRaceEditor(" Test race ", " 15 ", priority, "House rules", map[string]string{"Body": "2", "Quickness": "-1"})
			if err != nil {
				t.Fatal(err)
			}
			wantPriority := priority
			if priority == raceBuildPointsOnly {
				wantPriority = ""
			}
			if race.Name != "Test race" || race.Priority != wantPriority || race.BuildPointCost != 15 || race.Modifiers["Quickness"] != -1 {
				t.Fatalf("unexpected definition: %+v", race)
			}
			path := filepath.Join(t.TempDir(), "race.json")
			if err := srcapp.SaveRaceDefinition(path, *race); err != nil {
				t.Fatal(err)
			}
			loaded, err := srcapp.LoadRaceDefinition(path)
			if err != nil {
				t.Fatal(err)
			}
			if loaded.Priority != wantPriority || loaded.Traits != "House rules" || loaded.Modifiers["Body"] != 2 {
				t.Fatalf("export lost race settings: %+v", loaded)
			}
			ch := srcapp.NewCharacter()
			if err := ch.SelectPackRace(*loaded); err != nil {
				t.Fatal(err)
			}
			if ch.CustomRace.Priority != wantPriority {
				t.Fatal("selection lost Priority")
			}
			characterPath := filepath.Join(t.TempDir(), "character.json")
			if err := srcapp.SaveJSON(characterPath, ch); err != nil {
				t.Fatal(err)
			}
			reopened, err := srcapp.LoadJSON(characterPath)
			if err != nil {
				t.Fatal(err)
			}
			if reopened.CustomRace == nil || reopened.CustomRace.Priority != wantPriority || reopened.CustomRace.BuildPointCost != 15 {
				t.Fatal("character save lost custom race costs")
			}
		})
	}
}

func TestRaceEditorRejectsInvalidInput(t *testing.T) {
	for _, tc := range []struct{ name, cost, priority, modifier string }{
		{"", "5", "D", "1"}, {"Elf", "5", "D", "1"},
		{"Test race", "five", "D", "1"}, {"Test race", "-1", "D", "1"},
		{"Test race", "5", "", "1"}, {"Test race", "5", "Z", "1"},
		{"Test race", "5", "DE", "1"}, {"Test race", "5", "D", "two"},
		{"Test race", "5", "D", "-6"},
	} {
		if _, err := parseRaceEditor(tc.name, tc.cost, tc.priority, "", map[string]string{"Body": tc.modifier}); err == nil {
			t.Errorf("accepted invalid input: %+v", tc)
		}
	}
}
