package srcapp

import (
	"encoding/json"
	"fmt"
	"strconv"
)

// Source-backed entries are separate from the legacy import. Regenerating
// catalog.json cannot discard these corrections or authorize unrelated rows
// in the original quarantine archive.
func (c *Catalogue) loadEquipmentSupplement() error {
	ids := make(map[int]bool, len(c.Entries))
	for _, item := range c.Entries {
		ids[item.ID] = true
	}
	for _, name := range []string{"equipment_supplement.json", "skill_supplement.json", "printed_r3r_vehicles.json", "printed_r3r_gear.json", "verified_sr3_core_mm_gear.json", "verified_r3r_mits_gear.json", "verified_sr3_errata_gear.json"} {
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
	// The legacy import labels the MITS enchanting table one page early and
	// abbreviates Semi-precious Gems incorrectly. The printed table is p.170.
	for i := range c.Entries {
		item := &c.Entries[i]
		switch {
		case item.ID == 127: // SR3 errata v4.1, p.276
			item.Fields["Damage"] = "6S"
			item.Fields["Source correction"] = "Shadowrun Third Edition errata v4.1 p.276"
		case item.ID == 88: // SR3 errata v4.1, p.275
			item.Fields["Damage"] = "(STR - 1)M Stun + 7S Stun"
			item.Fields["Source correction"] = "Shadowrun Third Edition errata v4.1 p.275"
		case item.ID == 9 || item.ID == 10: // SR3 errata v4.1, p.275
			item.Category = "Weapons / Melee weapons / Clubs/Pole Arms/Staffs"
			item.Fields["Source correction"] = "Shadowrun Third Edition errata v4.1 p.275"
		case item.ID >= 3696 && item.ID <= 3705: // M&M errata v2.0, p.113
			rating := item.ID - 3695
			item.Fields["$Cost"] = strconv.Itoa(rating * 500)
			item.Fields["Source correction"] = "Man & Machine errata v2.0 p.113"
		case item.ID == 3563 || item.ID == 3760: // M&M errata v2.0, p.120
			item.Fields["Legal"] = "6P-X"
			item.Fields["Source correction"] = "Man & Machine errata v2.0 p.120"
		case item.ID >= 4683 && item.ID <= 4690: // M&M errata v2.0, p.67
			item.Fields["LegalCode"] = "4P-Q"
			item.Fields["Source correction"] = "Man & Machine errata v2.0 p.67"
		case item.ID == 8321: // SR3 errata v4.1, p.89
			item.Name = "Winged Aircraft"
			item.Fields["Source correction"] = "Shadowrun Third Edition errata v4.1 p.89"
		case item.ID == 1974: // SR3 errata v4.1, p.287
			item.Fields["Concealability"] = "4"
			item.Fields["Source correction"] = "Shadowrun Third Edition errata v4.1 p.287"
		case item.ID == 3164 || item.ID == 3165: // SR3 errata v4.1, p.296
			memory, err := strconv.Atoi(fmt.Sprint(item.Fields["Memory"]))
			if err != nil {
				return fmt.Errorf("invalid optical memory on %d: %w", item.ID, err)
			}
			item.Fields["$Cost"] = strconv.Itoa(memory / 2)
			item.Fields["Source correction"] = "Shadowrun Third Edition errata v4.1 p.296"
		case item.ID >= 3169 && item.ID <= 3308: // SR3 errata v4.1, p.296
			item.Fields["Concealability"] = "6"
			item.Fields["Source correction"] = "Shadowrun Third Edition errata v4.1 p.296"
		}
		if item.Kind == "magic_gear" && item.Fields["Book.Page"] == "mits.169" &&
			(item.ID >= 7979 && item.ID <= 8011 || item.Name == "1 Unit Orichalcum") {
			item.Fields["Book.Page"] = "mits.170"
			if item.ID >= 7985 && item.ID <= 7987 {
				item.Name = "Semi-precious" + item.Name[len("Sprecious"):]
			}
		}
	}
	return nil
}
