package srcapp

import (
	"encoding/json"
	"fmt"
)

// Source-backed entries are separate from the legacy import. Regenerating
// catalog.json cannot discard these corrections or authorize unrelated rows
// in the original quarantine archive.
func (c *Catalogue) loadEquipmentSupplement() error {
	ids := make(map[int]bool, len(c.Entries))
	for _, item := range c.Entries {
		ids[item.ID] = true
	}
	for _, name := range []string{"equipment_supplement.json", "skill_supplement.json", "printed_r3r_vehicles.json", "printed_r3r_gear.json", "verified_sr3_core_mm_gear.json"} {
		b, err := embeddedCatalog.ReadFile(name)
		if err != nil {
			return err
		}
		var supplement Catalogue
		if err := json.Unmarshal(b, &supplement); err != nil {
			return err
		}
		for _, item := range supplement.Entries {
			if item.ID <= 0 || ids[item.ID] {
				return fmt.Errorf("%s has invalid or duplicate ID %d", name, item.ID)
			}
			ids[item.ID] = true
		}
		for _, book := range supplement.Books {
			found := false
			for i := range c.Books {
				if c.Books[i].Code == book.Code {
					c.Books[i] = book
					found = true
					break
				}
			}
			if !found {
				c.Books = append(c.Books, book)
			}
		}
		c.Entries = append(c.Entries, supplement.Entries...)
	}
	return nil
}
