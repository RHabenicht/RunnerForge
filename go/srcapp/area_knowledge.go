package srcapp

import (
	"fmt"
	"strings"
)

// Area Knowledge is chosen for a particular place by the player and GM.
// Old AK: names remain readable; new entries use a descriptive display name.
func AreaKnowledgePlace(name string) (string, bool) {
	name = strings.TrimSpace(name)
	lower := strings.ToLower(name)
	switch {
	case lower == "area knowledge":
		return "", true
	case strings.HasPrefix(lower, "area knowledge:"):
		return strings.TrimSpace(name[len("area knowledge:"):]), true
	case strings.HasPrefix(lower, "ak:"):
		return strings.TrimSpace(name[len("ak:"):]), true
	}
	return "", false
}

func AreaKnowledgeName(area string) (string, error) {
	area = strings.TrimSpace(area)
	if place, prefixed := AreaKnowledgePlace(area); prefixed {
		area = place
	}
	if area == "" || len([]rune(area)) > 120 || strings.ContainsAny(area, "\r\n\x00") {
		return "", fmt.Errorf("enter an area name (up to 120 characters)")
	}
	return "Area Knowledge: " + area, nil
}

func NewAreaKnowledgeSkill(area string, rating int) (Rated, error) {
	name, err := AreaKnowledgeName(area)
	if err != nil {
		return Rated{}, err
	}
	if rating < 1 || rating > 6 {
		return Rated{}, fmt.Errorf("enter an Area Knowledge rating from 1 to 6")
	}
	return Rated{Name: name, Category: "Knowledge", LinkedAttribute: "Intelligence", Rating: rating}, nil
}
