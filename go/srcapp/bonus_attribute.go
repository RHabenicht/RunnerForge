package srcapp

// Companion Bonus Attribute Point entries are tied to a named attribute in
// the catalog. The point is an Edge benefit, not a purchased base rating.
// Keeping it derived lets removal of the Edge reverse the benefit without
// changing the character's attribute-point expenditure or saved base value.
func (ch *Character) bonusAttributePoint(name string) int {
	id := 0
	switch name {
	case "Body":
		id = 7410
	case "Quickness":
		id = 7411
	case "Strength":
		id = 7412
	case "Charisma":
		id = 7413
	case "Intelligence":
		id = 7414
	case "Willpower":
		id = 7415
	default:
		return 0
	}
	for _, edge := range ch.EdgesFlaws {
		if edge.CatalogID == id && edge.Count() > 0 {
			return 1
		}
	}
	return 0
}
