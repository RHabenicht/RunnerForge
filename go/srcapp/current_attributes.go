package srcapp

import "fmt"

// Display effective physical ratings separately from the natural rating used
// for purchasing attributes and advancement (SR3 pp. 41, 43, 301; M&M pp.33–34).
func (ch *Character) CurrentAttribute(name string) int {
	switch name {
	case "Body":
		return ch.PhysicalAugmentation().Body
	case "Quickness":
		return ch.AugmentedQuickness()
	case "Strength":
		return ch.PhysicalAugmentation().MeleeStrength
	case "Willpower":
		return ch.BiologicalNaturalAttribute(name) + ch.BiologicalAugmentation().Adrenal
	default:
		return ch.BiologicalNaturalAttribute(name)
	}
}

func (ch *Character) AttributeRatingText(name string) string {
	current, natural := ch.CurrentAttribute(name), ch.BiologicalNaturalAttribute(name)
	if current == natural {
		return fmt.Sprint(current)
	}
	return fmt.Sprintf("%d (natural %d)", current, natural)
}
