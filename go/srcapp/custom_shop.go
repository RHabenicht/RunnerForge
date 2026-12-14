package srcapp

import (
	"fmt"
	"strings"
)

// AuthorizeCustomShopImport marks a player-entered vehicle or weapon for the
// character sheet. It does not create a catalog entry or calculate its stats.
func (p *Possession) AuthorizeCustomShopImport(kind string, authorized bool) error {
	if kind != "vehicle" && kind != "weapon" {
		return fmt.Errorf("custom shop import must be a vehicle or weapon")
	}
	if !authorized {
		return fmt.Errorf("authorize the custom %s shop import before adding it", kind)
	}
	if strings.TrimSpace(p.Name) == "" {
		return fmt.Errorf("enter the custom %s name", kind)
	}
	if p.UnitCost == nil || *p.UnitCost < 0 || *p.UnitCost > 1000000000 {
		return fmt.Errorf("enter the custom %s shop price in whole nuyen", kind)
	}
	if strings.TrimSpace(p.Notes) == "" {
		return fmt.Errorf("enter the custom %s statistics and modifications manually", kind)
	}
	p.Name = strings.TrimSpace(p.Name)
	p.Notes = strings.TrimSpace(p.Notes)
	p.CustomShopType = kind
	p.CustomShopAuthorized = true
	p.CatalogID = 0
	p.Raw = ""
	if kind == "vehicle" {
		p.Kind = "vehicles"
	} else {
		p.Kind = "gear"
	}
	if strings.TrimSpace(p.Source) == "" {
		p.Source = "Custom shop (player entry)"
	}
	return nil
}
