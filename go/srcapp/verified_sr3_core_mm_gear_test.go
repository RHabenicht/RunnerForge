package srcapp

import (
	"strconv"
	"strings"
	"testing"
)

func TestVerifiedCoreAndManMachineGear(t *testing.T) {
	cat, err := LoadCatalogue()
	if err != nil {
		t.Fatal(err)
	}
	checks := []struct {
		name, kind, source, page, availability, detailKey, detail string
		cost                                                      int
	}{
		{"Samuvani Criscraft Otter", "vehicles", "sr3", "sr3.309", "2/48hrs", "Handling", "4", 32500},
		{"Sendanko Marlin", "vehicles", "sr3", "sr3.309", "2/2days", "Cargo/Load", "12/150", 18750},
		{"Hughes WK-2 Stallion", "vehicles", "sr3", "sr3.310", "13/13days", "Speed/Accel", "190/14", 257500},
		{"Generic Surveillance Drone", "vehicles", "sr3", "sr3.312", "2/24hrs", "Pilot/Sensor", "2/1", 8125},
		{"External Firmpoint Fixed Mount", "vehicles", "sr3", "sr3.312", "6/7days", "CF", "1", 750},
		{"External Hardpoint Fixed Mount", "vehicles", "sr3", "sr3.312", "6/7days", "CF", "2", 2000},
		{"Internal Firmpoint Fixed Mount", "vehicles", "sr3", "sr3.312", "6/7days", "CF", "5", 1500},
		{"Internal Hardpoint Fixed Mount", "vehicles", "sr3", "sr3.312", "6/7days", "CF", "7", 3000},
		{"ASIST Converter (external plug-in)", "gear", "mm", "mm.19", "4/24hrs", "Legal", "Legal", 50},
		{"Optiscan Remote Adaptor", "gear", "mm", "mm.15", "8/2wks", "Legal", "3P–N", 2000},
		{"External Transducer", "gear", "mm", "mm.19", "3/72hrs", "Legal", "Legal", 1000},
		{"Induction Adaptor", "gear", "mm", "mm.21", "4/48hrs", "Street Index", "1.5", 100},
	}
	ch := NewCharacter()
	total := 0
	for _, tc := range checks {
		found := cat.Search(tc.name, tc.kind, 100)
		var matches []Item
		for _, item := range found {
			if item.Name == tc.name {
				matches = append(matches, item)
			}
		}
		if len(matches) != 1 {
			t.Fatalf("expected one %s: %v", tc.name, matches)
		}
		item := matches[0]
		if item.Fields["Book.Page"] != tc.page || item.Fields["Availability"] != tc.availability ||
			item.Fields[tc.detailKey] != tc.detail || item.Fields["$Cost"] != strconv.Itoa(tc.cost) ||
			len(item.Sources) != 1 || item.Sources[0] != tc.source {
			t.Fatalf("source fields changed for %s: %+v", tc.name, item)
		}
		ch.AddItem(item)
		total += tc.cost
	}
	if allocation := ch.ResourceAllocation(); allocation.Spent != total || len(allocation.Issues) != 0 {
		t.Fatalf("verified equipment cost: %+v, want %d", allocation, total)
	}
	if !strings.Contains(ch.Vehicles[3].Raw, "Rigger Adaptation") {
		t.Fatal("surveillance drone's published factory features were lost")
	}
	pintle := cat.Search("Pintle Mount", "vehicles", 20)
	if len(pintle) != 1 || pintle[0].ID != 5938 ||
		pintle[0].Fields["Availability"] != "4/96hrs" ||
		pintle[0].Fields["Street Index"] != "1.5" || pintle[0].Fields["RC"] != "2" {
		t.Fatalf("legacy Pintle mount was not corrected from SR3 p.312: %+v", pintle)
	}
}
