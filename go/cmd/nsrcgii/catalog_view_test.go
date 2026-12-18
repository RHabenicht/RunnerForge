package main

import (
	"nsrcgii/srcapp"
	"strings"
	"testing"
)

func TestCatalogDetailsShowSourceAndSkillLink(t *testing.T) {
	item := srcapp.Item{
		Name: "Sorcery", Kind: "skills", Category: "WIL", Group: "Magical skills",
		Sources: []string{"sr3"}, Fields: map[string]interface{}{
			"page_reference": "sr3.87", "notes": "", "GMApprovalRequired": false,
		},
	}
	got := catalogItemDetails(item, []srcapp.Book{{Code: "sr3", Name: "Shadowrun Third Edition"}}, "Willpower 6")
	for _, want := range []string{"Sorcery", "Active skill", "Linked attribute: Willpower 6", "Shadowrun Third Edition", "Page: sr3.87"} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in %q", want, got)
		}
	}
	if strings.Contains(got, "GMApprovalRequired") || strings.Contains(got, "Notes:") {
		t.Fatal("empty or internal fields in inspector", got)
	}
}

func TestCatalogDetailsShowVehicleStatsWithoutInventingValues(t *testing.T) {
	item := srcapp.Item{Name: "Test bike", Kind: "vehicles", Sources: []string{"r3r"}, Fields: map[string]interface{}{
		"Speed/Accel": "220/13", "$Cost": "26300", "_extra_fields": []interface{}{""},
		"GMApprovalRequired": true,
	}}
	got := catalogItemDetails(item, nil, "")
	for _, want := range []string{"Test bike", "Speed/Accel: 220/13", "Cost (¥): 26300", "GM approval required"} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in %q", want, got)
		}
	}
	if strings.Contains(got, "_extra_fields") || strings.Contains(got, "Handling:") {
		t.Fatal("internal or invented fields in inspector", got)
	}
}
