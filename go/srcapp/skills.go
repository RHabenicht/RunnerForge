package srcapp

import (
	"fmt"
	"strings"
	"sync"
)

// Rating is the final base rating. At creation a specialization has Rating+2,
// and the purchased rating (used for cost) is Rating+1. SR3 pp. 57–59.
func (s Rated) SpecializationRating() int {
	if s.SpecializationValue != nil {
		return *s.SpecializationValue
	}
	if strings.TrimSpace(s.Specialization) == "" {
		return 0
	}
	return s.Rating + 2
}
func (s Rated) PurchasedRating() int {
	if strings.TrimSpace(s.Specialization) != "" {
		return s.Rating + 1
	}
	return s.Rating
}
func (s Rated) ReadWriteRating() int {
	if s.Class() == "Language" {
		return s.Rating / 2
	}
	return 0
}

var skillCodesOnce sync.Once
var skillCodes map[string]string

func skillCatalogCode(name string) string {
	skillCodesOnce.Do(func() {
		skillCodes = map[string]string{}
		// Legacy saved characters may still carry the old importer labels.
		skillCodes["pole arms:staffs"] = "STR"
		skillCodes["unarmed combat-sr3"] = "STR"
		skillCodes["ac:mythos:folklore"] = "KNO"
		skillCodes["artisan"] = "INT"
		skillCodes["performance"] = "CHA"
		skillCodes["forgery"] = "INT"
		skillCodes["ma:juijitsu"] = "STR"
		skillCodes["ma:kick boxing"] = "STR"
		skillCodes["fixed-wing aircraft"] = "REA" // SR3 errata v4.1 p.89; old saves
		cat, err := LoadCatalogue()
		if err != nil {
			return
		}
		for _, it := range cat.Entries {
			if it.Kind == "skills" {
				skillCodes[strings.ToLower(it.Name)] = it.Category
			}
		}
	})
	return skillCodes[strings.ToLower(strings.TrimSpace(name))]
}
func (s Rated) Class() string {
	category := strings.ToLower(s.Category)
	switch {
	case strings.Contains(category, "literacy"):
		return "Literacy"
	case category == "lan" || strings.Contains(category, "language"):
		return "Language"
	case category == "kno" || strings.Contains(category, "knowledge"):
		return "Knowledge"
	case category == "active" || category == "act":
		return "Active"
	}
	if _, area := AreaKnowledgePlace(s.Name); area {
		return "Knowledge"
	}
	switch skillCatalogCode(s.Name) {
	case "KNO":
		return "Knowledge"
	case "LAN":
		return "Language"
	}
	return "Active"
}
func (s Rated) Link() string {
	if s.Class() != "Active" {
		return "Intelligence"
	}
	if s.LinkedAttribute != "" {
		return s.LinkedAttribute
	}
	if _, _, ok := MartialArtsStyle(s.Name); ok {
		return "Strength"
	}
	return map[string]string{"BOD": "Body", "QCK": "Quickness", "STR": "Strength", "CHA": "Charisma", "INT": "Intelligence", "WIL": "Willpower", "REA": "Reaction"}[skillCatalogCode(s.Name)]
}

// SkillLinkDisplay resolves catalog defaults as well as custom skill links.
// Unknown custom skills visibly need a linked attribute before use.
func (ch *Character) SkillLinkDisplay(skill Rated) string {
	link := skill.Link()
	if link == "" {
		return "Set linked attribute"
	}
	rating := ch.skillAttribute(link)
	if link == "Reaction" {
		if ch.Shapeshifter != nil {
			rating = ch.FormReaction("Human") // shapeshifter skills use human form
		} else {
			rating = ch.Reaction()
		}
	}
	return fmt.Sprintf("%s %d", link, rating)
}

// SkillPointCost is the creation cost of one purchased skill rating. The
// linked attribute includes natural adept increases but excludes cyberware.
func (ch *Character) SkillPointCost(skill Rated) (int, bool) {
	if skill.Class() == "Literacy" || skill.PurchasedRating() < 1 {
		return 0, false
	}
	link := skill.Link()
	if link == "" || (!containsAttribute(link) && link != "Reaction") {
		return 0, false
	}
	linked := ch.skillAttribute(link)
	if link == "Reaction" {
		linked = (ch.skillAttribute("Quickness") + ch.skillAttribute("Intelligence")) / 2
	}
	rating := skill.PurchasedRating()
	cost := rating + max(0, rating-linked)
	if ch.CannonMartialArts && skill.Class() == "Active" {
		if _, _, ok := MartialArtsStyle(skill.Name); ok {
			cost += len(skill.Maneuvers) * 2
		}
	}
	return cost, true
}

type SkillAllocation struct {
	Active          int
	Knowledge       int
	Language        int
	KnowledgeBudget int
	LanguageBudget  int
	Issues          []string
}

func (ch *Character) SkillAllocation() SkillAllocation {
	intelligence := max(0, ch.skillAttribute("Intelligence"))
	result := SkillAllocation{KnowledgeBudget: intelligence * 5, LanguageBudget: intelligence * 3 / 2}
	if ch.Shapeshifter != nil {
		result.KnowledgeBudget = intelligence * 3
		result.LanguageBudget = intelligence
	}
	if ch.BuildPoints != nil && ch.BuildPoints.ExtraKnowledge > 0 {
		result.KnowledgeBudget += ch.BuildPoints.ExtraKnowledge
	}
	names := map[string]bool{}
	for _, skill := range ch.Skills {
		name := strings.TrimSpace(skill.Name)
		class := skill.Class()
		key := strings.ToLower(class + ":" + name)
		if names[key] {
			result.Issues = append(result.Issues, "Duplicate skill: "+name)
		}
		names[key] = true
		if name == "" {
			result.Issues = append(result.Issues, "Skill name is required")
		}
		if ch.CannonMartialArts {
			if strings.EqualFold(name, "Unarmed Combat") {
				result.Issues = append(result.Issues, "Cannon Companion martial arts replaces Unarmed Combat with a style skill")
			}
			if err := ValidateMartialArtsSkill(skill, !ch.Career); err != nil {
				result.Issues = append(result.Issues, err.Error())
			}
		}
		if !ch.Career && len(skill.AdditionalSpecializations) > 0 {
			result.Issues = append(result.Issues, "Only one specialization per skill at creation: "+name)
		}
		rating := skill.PurchasedRating()
		if skill.Rating < 1 || (!ch.Career && rating > 6) {
			result.Issues = append(result.Issues, "Creation skill ratings must be 1–6 before specialization: "+name)
		}
		if class == "Literacy" {
			continue
		} // Preserve explicitly imported reading/writing ratings.
		link := skill.Link()
		if link == "" || (!containsAttribute(link) && link != "Reaction") {
			result.Issues = append(result.Issues, "Choose a linked attribute for "+name)
			continue
		}
		cost, _ := ch.SkillPointCost(skill)
		switch class {
		case "Knowledge":
			result.Knowledge += cost
		case "Language":
			result.Language += cost
		default:
			result.Active += cost
		}
		if (strings.EqualFold(name, "Sorcery") || strings.EqualFold(name, "Conjuring")) && !ch.Awakened() {
			result.Issues = append(result.Issues, name+" requires magical ability")
		}
	}
	// Unspent Knowledge points may pay for Language skills; the reverse is not allowed.
	usedKnowledge := result.Knowledge + max(0, result.Language-result.LanguageBudget)
	if !ch.Career && usedKnowledge > result.KnowledgeBudget {
		result.Issues = append(result.Issues, fmt.Sprintf("Knowledge/Language points exceeded (%d / %d Knowledge points after Language allowance).", usedKnowledge, result.KnowledgeBudget))
	}
	return result
}
