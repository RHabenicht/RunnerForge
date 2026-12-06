package srcapp

import (
	"fmt"
	"strconv"
	"strings"
)

// SR3 pp.220–223: unmodified core utilities. Attack requires a damage level.
func coreUtility(name string) (string, int, bool) {
	key := strings.ToLower(strings.TrimSpace(name))
	key = strings.NewReplacer("-", "", " ", "", "/", "", "(", "", ")", "").Replace(key)
	for _, entry := range []struct {
		name       string
		multiplier int
	}{
		{"Analyze", 3}, {"Browse", 1}, {"Commlink", 1}, {"Deception", 2}, {"Decrypt", 1}, {"Read/Write", 2}, {"Relocate", 2}, {"Scanner", 3}, {"Spoof", 3},
		{"Sleaze", 3}, {"Track", 8}, {"Attack Light", 2}, {"Attack Medium", 3}, {"Attack Serious", 4}, {"Attack Deadly", 5}, {"Black Hammer", 20}, {"Killjoy", 10}, {"Slow", 4}, {"Armor", 3}, {"Cloak", 3}, {"LockOn", 3}, {"Medic", 4},
	} {
		k := strings.NewReplacer(" ", "", "/", "").Replace(strings.ToLower(entry.name))
		if key == k || (entry.name == "Attack Medium" && key == "attackmoderate") || (strings.HasPrefix(entry.name, "Attack ") && key == "attack"+strings.ToLower(entry.name[7:8])) {
			return entry.name, entry.multiplier, true
		}
	}
	return "", 0, false
}

func StandardUtilityMP(name string, rating int) (int, bool) {
	_, multiplier, ok := coreUtility(name)
	if !ok || rating < 1 || rating > 100 {
		return 0, false
	}
	return rating * rating * multiplier, true
}

// SR3 p.304 legal retail price; Street Index applies separately in play.
func StandardUtilityPrice(name string, rating int) (int, bool) {
	mp, ok := StandardUtilityMP(name, rating)
	if !ok {
		return 0, false
	}
	factor := 100
	switch {
	case rating >= 10:
		factor = 1000
	case rating >= 7:
		factor = 500
	case rating >= 4:
		factor = 200
	}
	return mp * factor, true
}

func utilityInventoryName(u DeckUtility) string {
	name, _, ok := coreUtility(u.Name)
	if !ok {
		name = strings.TrimSpace(u.Name)
	}
	return fmt.Sprintf("%s Rating [%d]", name, u.Rating)
}

// Fixed-rating core utility records encode rating in their catalog name.
func coreUtilityCatalogueRating(i Item) (int, bool) {
	if i.Kind != "cyberdecks" || !strings.HasPrefix(i.Category, "Programs / ") {
		return 0, false
	}
	name, tail, ok := strings.Cut(i.Name, " Rating [")
	if !ok || !strings.HasSuffix(tail, "]") {
		return 0, false
	}
	if _, _, ok = coreUtility(name); !ok {
		return 0, false
	}
	r, err := strconv.Atoi(strings.TrimSuffix(tail, "]"))
	return r, err == nil && r > 0
}

func (ch *Character) ownsUtility(u DeckUtility) bool {
	name, _, known := coreUtility(u.Name)
	if !known {
		name = strings.TrimSpace(u.Name)
	}
	for _, p := range ch.Decks {
		if p.Count() < 1 {
			continue
		}
		if strings.EqualFold(strings.TrimSpace(p.Name), utilityInventoryName(u)) {
			return true
		}
		if p.Rating == u.Rating {
			pn, _, pk := coreUtility(p.Name)
			if (known && pk && name == pn) || strings.EqualFold(strings.TrimSpace(p.Name), name) {
				return true
			}
		}
	}
	return false
}
func (ch *Character) ownsDeck(name string) bool {
	for _, p := range ch.Decks {
		if p.Count() > 0 && strings.EqualFold(strings.TrimSpace(p.Name), strings.TrimSpace(name)) {
			return true
		}
	}
	return false
}

func stockDeckPrice(name string) (int, bool) {
	d, ok := StockDeck(name)
	if !ok {
		return 0, false
	}
	return map[int]int{3: 14000, 5: 70000, 6: 125000, 7: 250000, 8: 400000, 9: 600000, 10: 960000, 12: 1500000}[d.MPCP], true
}
func (d DeckLoadout) stockHardware() bool {
	s, ok := StockDeck(d.Name)
	return d.Construction == nil && ok && s.MPCP == d.MPCP && s.Hardening == d.Hardening && s.ResponseIncrease == d.ResponseIncrease && s.ActiveMP == d.ActiveMP && s.StorageMP == d.StorageMP && s.IOSpeed == d.IOSpeed
}

// Only source-verified stock hardware and standard core programs may be
// automatically recorded. Existing custom purchases remain untouched.
// Build a complete plan first so failures cannot partly change inventory.
func (ch *Character) deckPurchasePlan(d DeckLoadout, cat *Catalogue) ([]Item, error) {
	if err := d.Validate(); err != nil {
		return nil, err
	}
	if cat == nil {
		return nil, fmt.Errorf("catalog unavailable")
	}
	var plan []Item
	add := func(name, prefix string, price int) error {
		for _, i := range cat.Entries {
			if i.Kind == "cyberdecks" && strings.HasPrefix(i.Category, prefix) && strings.EqualFold(i.Name, name) {
				actual, err := strconv.Atoi(strings.ReplaceAll(fmt.Sprint(i.Fields["$Cost"]), ",", ""))
				if err != nil || actual != price {
					return fmt.Errorf("catalog price mismatch: %s; record purchase manually", name)
				}
				plan = append(plan, i)
				return nil
			}
		}
		return fmt.Errorf("no matching catalog entry for %s; record purchase manually", name)
	}
	if !ch.ownsDeck(d.Name) {
		if !d.stockHardware() {
			return nil, fmt.Errorf("custom or modified deck needs a manually recorded purchase")
		}
		s, _ := StockDeck(d.Name)
		price, _ := stockDeckPrice(d.Name)
		if err := add(s.Name, "Cyberdecks / Stock Cyberdecks", price); err != nil {
			return nil, err
		}
	}
	seen := map[string]bool{}
	for _, u := range d.Utilities {
		if ch.ownsUtility(u) {
			continue
		}
		mp, ok := StandardUtilityMP(u.Name, u.Rating)
		if !ok || u.MP != mp {
			return nil, fmt.Errorf("custom/modified utility %s requires manual purchase entry", u.Name)
		}
		name := utilityInventoryName(u)
		if seen[name] {
			continue
		}
		seen[name] = true
		price, _ := StandardUtilityPrice(u.Name, u.Rating)
		if err := add(name, "Programs / ", price); err != nil {
			return nil, err
		}
	}
	return plan, nil
}

// Explicit opt-in. Uses the normal possession and creation resource accounting.
func (ch *Character) ConfigureDeckWithPurchases(d DeckLoadout, cat *Catalogue) error {
	plan, err := ch.deckPurchasePlan(d, cat)
	if err != nil {
		return err
	}
	// ConfigureDeck validates before committing either profile.
	if err = ch.ConfigureDeck(&d); err != nil {
		return err
	}
	for _, i := range plan {
		ch.AddItem(i)
	}
	return nil
}

func (ch *Character) DeckPurchaseSummary() string {
	d := ch.DeckLoadout
	if d == nil {
		return ""
	}
	if err := d.Validate(); err != nil {
		return ""
	}
	var cost int64
	unresolved := 0
	missing := 0
	if !ch.ownsDeck(d.Name) {
		missing++
		if d.stockHardware() {
			p, _ := stockDeckPrice(d.Name)
			cost += int64(p)
		} else if d.Construction != nil {
			q, err := d.ConstructionQuote()
			if err == nil {
				cost += q.WholeNuyen()
			}
			unresolved++ // quote is not a recorded purchase
		} else {
			unresolved++
		}
	}
	seen := map[string]bool{}
	for _, u := range d.Utilities {
		if ch.ownsUtility(u) {
			continue
		}
		name := strings.ToLower(utilityInventoryName(u))
		if seen[name] {
			continue
		}
		seen[name] = true
		missing++
		mp, ok := StandardUtilityMP(u.Name, u.Rating)
		if !ok || mp != u.MP {
			unresolved++
			continue
		}
		p, _ := StandardUtilityPrice(u.Name, u.Rating)
		cost += int64(p)
	}
	return fmt.Sprintf("Inventory: %d unrecorded deck/program types; retail/shop estimate ¥%d; %d require manual purchase review. Estimates are not charged until recorded.", missing, cost, unresolved)
}
