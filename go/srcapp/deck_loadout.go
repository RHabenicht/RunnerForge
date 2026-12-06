package srcapp

import (
	"fmt"
	"strconv"
	"strings"
)

// SR3 pp.206–207, 220–223; Matrix pp.20–21. A loadout describes one
// selected deck. Purchases and custom construction quotes remain separate.
type DeckUtility struct {
	Name   string `json:"name"`
	Rating int    `json:"rating"`
	MP     int    `json:"mp"`
	Active bool   `json:"active,omitempty"`
}
type DeckLoadout struct {
	Name             string            `json:"name"`
	MPCP             int               `json:"mpcp"`
	Bod              int               `json:"bod"`
	Evasion          int               `json:"evasion"`
	Masking          int               `json:"masking"`
	Sensor           int               `json:"sensor"`
	Hardening        int               `json:"hardening"`
	ResponseIncrease int               `json:"response_increase"`
	ActiveMP         int               `json:"active_mp"`
	StorageMP        int               `json:"storage_mp"`
	IOSpeed          int               `json:"io_speed"`
	DataMP           int               `json:"data_mp,omitempty"`
	Utilities        []DeckUtility     `json:"utilities,omitempty"`
	Construction     *DeckConstruction `json:"construction,omitempty"`
}

// Published stock hardware, excluding persona allocation and separately bought utilities.
func StockDeck(name string) (DeckLoadout, bool) {
	for _, d := range []DeckLoadout{
		{Name: "Allegiance Sigma", MPCP: 3, Hardening: 1, ActiveMP: 200, StorageMP: 500, IOSpeed: 100},
		{Name: "Sony CTY-360-D", MPCP: 5, Hardening: 3, ActiveMP: 300, StorageMP: 600, IOSpeed: 200, ResponseIncrease: 1},
		{Name: "Novatech Hyperdeck-6", MPCP: 6, Hardening: 4, ActiveMP: 500, StorageMP: 1000, IOSpeed: 240, ResponseIncrease: 1},
		{Name: "CMT Avatar", MPCP: 7, Hardening: 4, ActiveMP: 700, StorageMP: 1400, IOSpeed: 300, ResponseIncrease: 1},
		{Name: "Renraku Kraftwerk-8", MPCP: 8, Hardening: 4, ActiveMP: 1000, StorageMP: 2000, IOSpeed: 360, ResponseIncrease: 2},
		{Name: "Transys Highlander", MPCP: 9, Hardening: 4, ActiveMP: 1500, StorageMP: 2500, IOSpeed: 400, ResponseIncrease: 2},
		{Name: "Novatech Slimcase-10", MPCP: 10, Hardening: 5, ActiveMP: 2000, StorageMP: 2500, IOSpeed: 480, ResponseIncrease: 2},
		{Name: "Fairlight Excalibur", MPCP: 12, Hardening: 6, ActiveMP: 3000, StorageMP: 5000, IOSpeed: 600, ResponseIncrease: 3},
	} {
		if strings.EqualFold(strings.TrimSpace(name), d.Name) {
			return d, true
		}
	}
	return DeckLoadout{}, false
}
func (d DeckLoadout) MemoryUsed() (active, stored int64) {
	stored = int64(d.DataMP)
	for _, u := range d.Utilities {
		stored += int64(u.MP)
		if u.Active {
			active += int64(u.MP)
		}
	}
	return
}
func (d DeckLoadout) DetectionFactor() int {
	sleaze := 0
	for _, u := range d.Utilities {
		if u.Active && strings.EqualFold(strings.TrimSpace(u.Name), "sleaze") {
			sleaze = max(sleaze, u.Rating)
		}
	}
	return (d.Masking + sleaze + 1) / 2
}
func (d DeckLoadout) Validate() error {
	if strings.TrimSpace(d.Name) == "" {
		return fmt.Errorf("deck name is required")
	}
	if d.MPCP < 1 || d.MPCP > 100 {
		return fmt.Errorf("MPCP must be 1–100 (application entry limit)")
	}
	if d.Bod < 1 || d.Sensor < 1 || d.Evasion < 0 || d.Masking < 0 {
		return fmt.Errorf("Bod and Sensor must be positive; Evasion and Masking cannot be negative")
	}
	for _, v := range []int{d.Bod, d.Evasion, d.Masking, d.Sensor} {
		if v > d.MPCP {
			return fmt.Errorf("individual persona ratings cannot exceed MPCP")
		}
	}
	if d.Bod+d.Evasion+d.Masking+d.Sensor > 3*d.MPCP {
		return fmt.Errorf("persona total exceeds three times MPCP")
	}
	if d.ResponseIncrease < 0 || d.ResponseIncrease > min(3, d.MPCP/4) {
		return fmt.Errorf("Response Increase exceeds min(3, MPCP/4)")
	}
	// Bounds guard arithmetic and input errors; they are not SR3 equipment limits.
	for _, v := range []int{d.ActiveMP, d.StorageMP, d.IOSpeed} {
		if v < 1 || v > 100000000 {
			return fmt.Errorf("active/storage memory and I/O must be positive, at most 100 million (entry limit)")
		}
	}
	if d.Hardening < 0 || d.Hardening > 100 || d.DataMP < 0 || d.DataMP > d.StorageMP || len(d.Utilities) > 10000 {
		return fmt.Errorf("invalid hardening, reserved data or utility count")
	}
	seen := map[string]bool{}
	for _, u := range d.Utilities {
		name := strings.ToLower(strings.TrimSpace(u.Name))
		if canonical, _, ok := coreUtility(u.Name); ok {
			name = strings.ToLower(canonical)
		}
		if name == "" || u.Rating < 1 || u.Rating > d.MPCP || u.MP < 1 || u.MP > 100000000 {
			return fmt.Errorf("invalid utility name, rating or size: %s", u.Name)
		}
		if u.Active && seen[name] {
			return fmt.Errorf("duplicate active utility: %s", u.Name)
		}
		if u.Active {
			seen[name] = true
		}
	}
	a, s := d.MemoryUsed()
	if a > int64(d.ActiveMP) || s > int64(d.StorageMP) {
		return fmt.Errorf("memory exceeded: active %d/%d Mp; storage %d/%d Mp", a, d.ActiveMP, s, d.StorageMP)
	}
	if d.Construction != nil {
		if _, err := d.constructionQuoteUnchecked(); err != nil {
			return err
		}
	}
	return nil
}

// Enter auto or blank for verified core utility sizes; explicit MP supports custom programs.
func ParseDeckUtilities(s string) ([]DeckUtility, error) {
	var out []DeckUtility
	for i, line := range strings.Split(s, "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		fields := strings.Split(strings.TrimSpace(line), "|")
		if len(fields) != 4 {
			return nil, fmt.Errorf("utility line %d: use name|rating|Mp|active or stored", i+1)
		}
		r, e := strconv.Atoi(strings.TrimSpace(fields[1]))
		mpText := strings.TrimSpace(fields[2])
		mp, e2 := strconv.Atoi(mpText)
		if strings.EqualFold(mpText, "auto") || mpText == "" {
			var ok bool
			mp, ok = StandardUtilityMP(fields[0], r)
			if !ok {
				return nil, fmt.Errorf("utility line %d: unknown standard size; enter explicit Mp (Attack requires a damage level)", i+1)
			}
			e2 = nil
		}
		mode := strings.ToLower(strings.TrimSpace(fields[3]))
		if e != nil || e2 != nil || (mode != "active" && mode != "stored") {
			return nil, fmt.Errorf("invalid utility rating, Mp or mode on line %d", i+1)
		}
		out = append(out, DeckUtility{strings.TrimSpace(fields[0]), r, mp, mode == "active"})
	}
	return out, nil
}
func (ch *Character) ConfigureDeck(d *DeckLoadout) error {
	if d == nil {
		ch.DeckLoadout = nil
		return nil
	}
	if err := d.Validate(); err != nil {
		return err
	}
	copy := *d
	copy.Utilities = append([]DeckUtility(nil), d.Utilities...)
	if d.Construction != nil {
		o := *d.Construction
		copy.Construction = &o
	}
	m := MatrixSetup{Interface: "cold", Connection: "manual"}
	if ch.MatrixSetup != nil {
		m = *ch.MatrixSetup
	}
	m.MPCP = d.MPCP
	m.ResponseIncrease = d.ResponseIncrease
	if d.Construction != nil {
		if d.Construction.ASIST == "cold" {
			m.Interface = "cold"
		}
		if !d.Construction.RealityFilter {
			m.RealityFilter = false
		}
	}
	if err := m.Validate(); err != nil {
		return err
	}
	ch.DeckLoadout = &copy
	ch.MatrixSetup = &m
	return nil
}
func (ch *Character) DeckIssues() []string {
	d := ch.DeckLoadout
	if d == nil {
		return nil
	}
	if err := d.Validate(); err != nil {
		return []string{"Cyberdeck loadout: " + err.Error()}
	}
	var issues []string
	if ch.MatrixSetup == nil || ch.MatrixSetup.MPCP != d.MPCP || ch.MatrixSetup.ResponseIncrease != d.ResponseIncrease {
		issues = append(issues, "Cyberdeck loadout and initiative profile disagree")
	} else if d.Construction != nil && ((d.Construction.ASIST == "cold" && ch.MatrixSetup.Interface == "hot") || (!d.Construction.RealityFilter && ch.MatrixSetup.RealityFilter)) {
		issues = append(issues, "Matrix profile uses hardware absent from custom construction")
	}
	owned := false
	for _, p := range ch.Decks {
		if strings.EqualFold(strings.TrimSpace(p.Name), strings.TrimSpace(d.Name)) && p.Count() > 0 {
			owned = true
		}
	}
	if !owned {
		issues = append(issues, "Cyberdeck loadout has no matching owned deck name; record the purchase separately")
	}
	return issues
}
func (ch *Character) DeckLoadoutSummary() string {
	d := ch.DeckLoadout
	if d == nil {
		return ""
	}
	if err := d.Validate(); err != nil {
		return "Invalid cyberdeck loadout: " + err.Error()
	}
	a, s := d.MemoryUsed()
	quote := ""
	if d.Construction != nil {
		q, _ := d.ConstructionQuote()
		quote = "; " + q.Summary()
		o := d.Construction
		if o.Wireless != "" && o.Wireless != "none" {
			quote += fmt.Sprintf("; %s wireless interface (device cost ¥%d); verify battery, required dish and link utility separately", o.Wireless, o.WirelessDeviceCost)
		}
		if o.Maser {
			quote += "; maser interface"
		}
		if o.Hardwired != "" && o.Hardwired != "none" {
			quote += "; hardwired: " + o.Hardwired
		}
		if o.MiscCost > 0 {
			quote += fmt.Sprintf("; accessory base cost ¥%d", o.MiscCost)
		}
	}
	return fmt.Sprintf("%s — MPCP %d/%d/%d/%d/%d; Hardening %d; Response Increase %d; active %d/%d Mp; storage %d/%d Mp; I/O %d Mp/turn; Detection Factor %d", d.Name, d.MPCP, d.Bod, d.Evasion, d.Masking, d.Sensor, d.Hardening, d.ResponseIncrease, a, d.ActiveMP, s, d.StorageMP, d.IOSpeed, d.DetectionFactor()) + "; " + ch.DeckPurchaseSummary() + quote
}
