package srcapp

import (
	"fmt"
	"strings"
)

// Cannon Companion pp.88–90. Each style can learn only its printed maneuvers.
// The optional expanded second maneuver per two skill points is not applied.
var martialStyleManeuvers = map[string][]string{
	"Aikido":         {"Close Combat", "Disorient", "Evasion", "Focus Will", "Ground Fighting", "Herding", "Sweep", "Throw", "Whirling"},
	"Arnis De Mano":  {"Close Combat", "Focus Strength", "Ground Fighting", "Kick Attack", "Kip-up", "Multi-Strike", "Sweep", "Throw", "Zoning"},
	"Brawling":       {"Close Combat", "Disorient", "Evasion", "Full Offense", "Ground Fighting", "Herding", "Kick Attack", "Vicious Blow", "Zoning"},
	"Capoeira":       {"Disorient", "Evasion", "Ground Fighting", "Herding", "Kick Attack", "Kip-up", "Multi-Strike", "Sweep", "Whirling"},
	"Carromeleg":     {"Disorient", "Evasion", "Ground Fighting", "Focus Will", "Kick Attack", "Kip-up", "Multi-Strike", "Sweep", "Whirling"},
	"Karate":         {"Blind Fighting", "Focus Strength", "Focus Will", "Full Offense", "Kick Attack", "Vicious Blow", "Sweep", "Throw", "Whirling"},
	"Kung Fu":        {"Blind Fighting", "Focus Strength", "Full Offense", "Ground Fighting", "Kick Attack", "Kip-up", "Multi-Strike", "Vicious Blow", "Whirling"},
	"Muay Thai":      {"Close Combat", "Focus Strength", "Full Offense", "Ground Fighting", "Herding", "Kick Attack", "Kip-up", "Sweep", "Zoning"},
	"Ninjutsu":       {"Blind Fighting", "Close Combat", "Disorient", "Evasion", "Ground Fighting", "Herding", "Kick Attack", "Sweep", "Zoning"},
	"Pentjak-Silat":  {"Blind Fighting", "Close Combat", "Evasion", "Focus Will", "Ground Fighting", "Vicious Blow", "Multi-Strike", "Sweep", "Whirling"},
	"Tae Kwon Do":    {"Focus Strength", "Full Offense", "Herding", "Kick Attack", "Kip-up", "Multi-Strike", "Sweep", "Throw", "Whirling"},
	"Tai Chi Ch'uan": {"Blind Fighting", "Evasion", "Focus Strength", "Focus Will", "Herding", "Kip-up", "Sweep", "Throw", "Whirling"},
	"Wildcat":        {"Blind Fighting", "Close Combat", "Full Offense", "Ground Fighting", "Kick Attack", "Multi-Strike", "Sweep", "Vicious Blow", "Zoning"},
}

var martialAliases = map[string]string{
	"Jujitsu": "Aikido", "Sambo": "Aikido", "Escrima": "Arnis De Mano", "Kali": "Arnis De Mano",
	"Boxing": "Brawling", "Pitfighting": "Brawling", "Kenpo": "Karate",
	"Hwarang-do": "Kung Fu", "Wushu": "Kung Fu", "Kickboxing": "Muay Thai", "Savate": "Muay Thai",
	"Hapkido": "Tae Kwon Do", "Tai Chi Wu": "Tai Chi Ch'uan", "Tai Chi Chen": "Tai Chi Ch'uan",
}

func MartialArtsStyle(name string) (string, []string, bool) {
	name = strings.TrimSpace(name)
	for style, allowed := range martialStyleManeuvers {
		if strings.EqualFold(name, style) {
			return style, append([]string(nil), allowed...), true
		}
	}
	for alias, canonical := range martialAliases {
		if strings.EqualFold(name, alias) {
			return canonical, append([]string(nil), martialStyleManeuvers[canonical]...), true
		}
	}
	return "", nil, false
}

func ValidateMartialArtsSkill(skill Rated, creation bool) error {
	style, allowed, ok := MartialArtsStyle(skill.Name)
	if !ok {
		if len(skill.Maneuvers) != 0 {
			return fmt.Errorf("%s has no book-verified martial arts maneuvers", skill.Name)
		}
		return nil
	}
	if skill.Class() != "Active" || skill.Link() != "Strength" || skill.Specialization != "" {
		return fmt.Errorf("%s is an unspecialized Active skill linked to Strength", style)
	}
	maxManeuvers := skill.Rating / 2
	minManeuvers := (skill.Rating - 1) / 2
	if style == "Brawling" {
		minManeuvers = 0
	}
	if len(skill.Maneuvers) > maxManeuvers || len(skill.Maneuvers) < minManeuvers {
		return fmt.Errorf("%s %d requires %d–%d maneuvers", style, skill.Rating, minManeuvers, maxManeuvers)
	}
	seen := map[string]bool{}
	for _, maneuver := range skill.Maneuvers {
		valid := false
		for _, candidate := range allowed {
			valid = valid || strings.EqualFold(strings.TrimSpace(maneuver), candidate)
		}
		if !valid || seen[strings.ToLower(strings.TrimSpace(maneuver))] {
			return fmt.Errorf("%s cannot learn duplicate or unavailable maneuver %q", style, maneuver)
		}
		seen[strings.ToLower(strings.TrimSpace(maneuver))] = true
	}
	_ = creation
	return nil
}

// LearnMartialManeuver spends the printed 2 Karma. Instructor availability is
// a table decision and is recorded by the GM, rather than fabricated here.
func (ch *Character) LearnMartialManeuver(index int, name string) error {
	if !ch.CannonMartialArts || !ch.Career || index < 0 || index >= len(ch.Skills) {
		return fmt.Errorf("enable Cannon Companion martial arts and select a career skill")
	}
	skill := &ch.Skills[index]
	_, allowed, ok := MartialArtsStyle(skill.Name)
	if !ok {
		return fmt.Errorf("select a book-verified martial arts style")
	}
	canonical := ""
	for _, candidate := range allowed {
		if strings.EqualFold(strings.TrimSpace(name), candidate) {
			canonical = candidate
		}
	}
	if canonical == "" || ch.Karma < 2 || len(skill.Maneuvers) >= skill.Rating/2 {
		return fmt.Errorf("maneuver unavailable, no slot at this rating, or fewer than 2 Karma")
	}
	for _, existing := range skill.Maneuvers {
		if strings.EqualFold(existing, canonical) {
			return fmt.Errorf("maneuver already learned")
		}
	}
	skill.Maneuvers = append(skill.Maneuvers, canonical)
	ch.Karma -= 2
	ch.Advancements = append(ch.Advancements, Advancement{Kind: "Martial maneuver", Name: skill.Name + ": " + canonical, From: 0, To: 1, Karma: 2})
	return nil
}
