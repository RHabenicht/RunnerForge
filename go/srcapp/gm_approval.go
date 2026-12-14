package srcapp

import (
	"fmt"
	"strconv"
	"strings"
)

// Catalog metadata, not a global character option. Missing metadata is false.
func (i Item) RequiresGMApproval() bool {
	approved, _ := i.Fields["GMApprovalRequired"].(bool)
	return approved
}

// Explicit GM price metadata distinguishes unknown price from a printed zero.
// Missing/non-numeric prices on approved monetary items also require entry.
func (i Item) RequiresGMPrice() bool {
	if !i.RequiresGMApproval() {
		return false
	}
	if required, _ := i.Fields["GMPriceRequired"].(bool); required {
		return true
	}
	switch i.Kind {
	case "skills", "spells", "adept_powers", "edges_flaws", "totems":
		return false
	}
	price, err := strconv.Atoi(strings.ReplaceAll(fmt.Sprint(i.Fields["$Cost"]), ",", ""))
	return err != nil || price < 0
}

func (i Item) validateGMApproval(approved bool, price *int) error {
	if !i.RequiresGMApproval() {
		if price != nil {
			return fmt.Errorf("GM price is not required for %s", i.Name)
		}
		return nil
	}
	if !approved {
		return fmt.Errorf("GM Approval must be checked before adding %s", i.Name)
	}
	if i.Kind == "skills" {
		return fmt.Errorf("GM-approved skills require a separate skill workflow")
	}
	if i.RequiresGMPrice() {
		switch i.Kind {
		case "spells", "adept_powers", "edges_flaws", "totems":
			return fmt.Errorf("GM pricing is not a nuyen price for %s", i.Name)
		}
		if price == nil || *price < 0 || *price > 1000000000 {
			return fmt.Errorf("Enter a GM-approved whole-number price for %s (0–1,000,000,000 nuyen)", i.Name)
		}
	} else if price != nil {
		return fmt.Errorf("Preserve the catalog price for %s", i.Name)
	}
	return nil
}
