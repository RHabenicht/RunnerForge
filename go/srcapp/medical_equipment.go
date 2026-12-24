package srcapp

import (
	"fmt"
	"strconv"
	"strings"
)

// Man & Machine p.136: medical gear available to players is capped at
// Rating 6, including career characters. Higher-rated world facilities
// may exist; retaining their catalog rows preserves IDs and legacy saves.
func (i Item) PlayerMedicalGearRestricted() bool {
	if i.Kind != "gear" || fmt.Sprint(i.Fields["Book.Page"]) != "mm.138" {
		return false
	}
	const base = "Biotech / Medical equipment / "
	category := strings.TrimPrefix(i.Category, base)
	if category == i.Category || !(category == "Medkits" ||
		strings.HasPrefix(category, "Medical Clinics (Shops) / ") ||
		strings.HasPrefix(category, "Hospitals (facilities) / ")) {
		return false
	}
	rating, err := strconv.Atoi(strings.TrimSpace(fmt.Sprint(i.Fields["Rating"])))
	return err == nil && rating > 6
}

// AddPlayerItem is the checked player-facing acquisition entry point.
// AddItem remains a low-level operation for existing internal/import/GM
// workflows. Do not use it for unchecked player-facing catalog additions.
func (ch *Character) AddPlayerItem(i Item) error {
	return ch.AddPlayerItemWithApproval(i, false, nil)
}

func (ch *Character) AddPlayerItemWithApproval(i Item, approved bool, gmPrice *int) error {
	if i.PlayerMedicalGearRestricted() {
		return fmt.Errorf("Medical gear above Rating 6 is not available to player characters (Man & Machine p. 136): %s", i.Name)
	}
	if err := i.validateGMApproval(approved, gmPrice); err != nil {
		return err
	}
	// Anatomical slots are not shared by multiple replacements. Paired
	// limbs occupy both sides, and must be purchased as separate hosts.
	if i.Kind == "cyberware" {
		p := Possession{CatalogID: i.ID}
		kind, need := p.LimbPositionKind(), 1
		if pairedLimb(i.ID) {
			kind, need = (Possession{CatalogID: singleLimbID(i.ID)}).LimbPositionKind(), 2
		}
		if kind != "" && len(ch.availableLimbPositions(kind)) < need {
			return fmt.Errorf("Not enough unassigned %s positions. Review existing cyberlimbs in Implant installation first.", kind)
		}
	}
	ch.addItem(i, i.RequiresGMApproval() && approved, gmPrice)
	return nil
}
