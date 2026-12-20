package srcapp

import "strings"

// Companion p.37: albinism is independent of metatype and does not change
// creation priority. Its required Flaw is recorded separately, without BP.
var AlbinoFlaws = []string{"Bio-rejection", "Color Blind", "Low Pain Tolerance", "Night Blindness", "Sensitive System"}

func (ch *Character) albinoWillpower(name string) int {
	if ch.Albino && name == "Willpower" {
		return 1
	}
	return 0
}

func albinoFlawKind(name string) string {
	name = strings.ToLower(strings.TrimSpace(name))
	name = strings.SplitN(name, "(", 2)[0]
	name = strings.NewReplacer("-", "", " ", "").Replace(name)
	switch name {
	case "biorejection":
		return "Bio-rejection"
	case "colorblind":
		return "Color Blind"
	case "lowpaintolerance":
		return "Low Pain Tolerance"
	case "nightblindness":
		return "Night Blindness"
	case "sensitivesystem":
		return "Sensitive System"
	}
	return ""
}

func (ch *Character) AlbinoIssues() []string {
	if !ch.Albino {
		if ch.AlbinoFlaw != "" {
			return []string{"Clear the required Albino Flaw when Albino is unchecked"}
		}
		return nil
	}
	if albinoFlawKind(ch.AlbinoFlaw) == "" {
		return []string{"Choose one required Albino Flaw: Bio-rejection, Color Blind, Low Pain Tolerance, Night Blindness or Sensitive System"}
	}
	for _, flaw := range ch.EdgesFlaws {
		if albinoFlawKind(flaw.Name) == albinoFlawKind(ch.AlbinoFlaw) && flaw.Count() > 0 {
			return []string{"The required Albino Flaw is free; remove the paid copy from Edges / Flaws"}
		}
	}
	return nil
}

func (ch *Character) AlbinoDescription() string {
	if !ch.Albino {
		return ""
	}
	flaw := albinoFlawKind(ch.AlbinoFlaw)
	if flaw == "" {
		flaw = "choose required free Flaw"
	}
	return "Albino (Companion p.37): +1 Willpower and racial-modified Willpower limit; Mild sunlight allergy; required Flaw: " + flaw + " (no Build Points or balancing Edge)"
}
