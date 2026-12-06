package srcapp

import (
	"fmt"
	"strconv"
	"strings"
)

// Shop-built external cyberdeck quotation, Matrix pp. 66–67, 170.
// Kept separate from the operating ASIST mode (a hot interface can run cold).
type DeckConstruction struct {
	ASIST              string `json:"asist"`
	ICCM               bool   `json:"iccm,omitempty"`
	RealityFilter      bool   `json:"reality_filter,omitempty"`
	RASOverride        bool   `json:"ras_override,omitempty"`
	CableCost          int    `json:"cable_cost,omitempty"`
	ExtraPorts         int    `json:"extra_ports,omitempty"`
	Discount           int    `json:"discount_percent,omitempty"`
	Wireless           string `json:"wireless,omitempty"` // optional additional interface
	WirelessRating     int    `json:"wireless_rating,omitempty"`
	WirelessDeviceCost int    `json:"wireless_device_cost,omitempty"`
	Maser              bool   `json:"maser,omitempty"`
	MiscCost           int    `json:"misc_cost,omitempty"` // supplied base cost of accessories, including required battery/dish if applicable
	Hardwired          string `json:"hardwired,omitempty"` // comma-separated installed component keys, or all

}

// Components are expressed in half-nuyen units to retain fractional memory costs.
type DeckQuote struct{ HardwareHalf, SoftwareHalf, OtherHalf, HardwireHalf, TotalHalf int64 }

func (q DeckQuote) WholeNuyen() int64 { return (q.TotalHalf + 1) / 2 }
func quoteMoney(half int64) string    { return fmt.Sprintf("¥%d.%d", half/2, (half%2)*5) }
func (q DeckQuote) Summary() string {
	return fmt.Sprintf("Custom shop quote: hardware %s, software %s, other %s, hardwiring %s; total %s (whole-nuyen estimate ¥%d)", quoteMoney(q.HardwareHalf), quoteMoney(q.SoftwareHalf), quoteMoney(q.OtherHalf), quoteMoney(q.HardwireHalf), quoteMoney(q.TotalHalf), q.WholeNuyen())
}
func deckSoftwareMultiplier(m int) int64 {
	if m >= 10 {
		return 140
	}
	if m < 1 {
		return 0
	}
	return [...]int64{0, 10, 25, 60, 65, 70, 90, 100, 110, 120}[m]
}
func (d DeckLoadout) ConstructionQuote() (DeckQuote, error) {
	var q DeckQuote
	if d.Construction == nil {
		return q, fmt.Errorf("no custom construction options")
	}
	if err := d.Validate(); err != nil {
		return q, err
	}
	return d.constructionQuoteUnchecked()
}
func (d DeckLoadout) constructionQuoteUnchecked() (DeckQuote, error) {
	var q DeckQuote
	o := d.Construction
	if o == nil {
		return q, fmt.Errorf("no custom construction options")
	}
	if o.ASIST != "hot" && o.ASIST != "cold" {
		return q, fmt.Errorf("construction ASIST must be hot or cold")
	}
	if o.ASIST == "cold" && d.ResponseIncrease > 0 {
		return q, fmt.Errorf("cold-only ASIST cannot provide Response Increase; specify a hot interface")
	}
	if d.IOSpeed%10 != 0 || d.IOSpeed > d.MPCP*100 {
		return q, fmt.Errorf("custom I/O must be a multiple of 10 and at most MPCP × 100")
	}
	if o.CableCost < 0 || o.CableCost > 1000000 || o.ExtraPorts < 0 || o.ExtraPorts > 1000 || o.Discount < 0 || o.Discount > 25 {
		return q, fmt.Errorf("invalid cable cost, extra ports or discount (0–25%%)")
	}
	m := int64(d.MPCP)
	sq := m * m
	components := map[string]int64{}
	software := deckSoftwareMultiplier(d.MPCP)
	add := func(key string, hw, sw int64) {
		h, s := 2*hw*sq, 2*sw*sq*software
		q.HardwareHalf += h
		q.SoftwareHalf += s
		components[key] = h + s
	}
	other := func(key string, half int64) {
		q.OtherHalf += half
		components[key] = half
	}
	add("mpcp", 8, m)
	for _, p := range []struct {
		key      string
		rating   int
		hardware int64
	}{
		{"bod", d.Bod, 1}, {"sensor", d.Sensor, 1}, {"evasion", d.Evasion, 2}, {"masking", d.Masking, 2},
	} {
		if p.rating > 0 {
			add(p.key, p.hardware, int64(p.rating))
		}
	}
	if o.ASIST == "hot" {
		add("asist", 2, m)
	} else {
		add("asist", 1, (m+1)/2)
	}
	if d.Hardening > 0 {
		add("hardening", 8, int64(d.Hardening))
	}
	if d.ResponseIncrease > 0 {
		add("response", 2*int64(d.ResponseIncrease), m)
	}
	if o.ICCM {
		add("iccm", 4, m)
		q.HardwareHalf += 2000
	} // separate biomonitor, not part of filter hardwiring
	if o.RealityFilter {
		add("reality", 8, m)
	}
	other("active", 15*int64(d.ActiveMP))
	other("storage", 12*int64(d.StorageMP))
	other("io", 70*int64(d.IOSpeed))
	other("wired", 2*(35+int64(o.CableCost)))
	if o.ExtraPorts > 0 {
		other("ports", 470*int64(o.ExtraPorts))
	}
	if o.RASOverride {
		other("ras", 2*(35*m+1000))
	}
	if o.Maser {
		other("maser", 6000)
	}
	if o.WirelessDeviceCost < 0 || o.WirelessDeviceCost > 100000000 || o.MiscCost < 0 || o.MiscCost > 100000000 || o.WirelessRating < 0 || o.WirelessRating > 100 {
		return q, fmt.Errorf("invalid wireless rating or device/accessory cost")
	}
	wireless := strings.ToLower(strings.TrimSpace(o.Wireless))
	switch wireless {
	case "", "none":
		if o.WirelessRating != 0 || o.WirelessDeviceCost != 0 {
			return q, fmt.Errorf("wireless device values require an interface")
		}
	case "cellular", "radio":
		if o.WirelessRating < 1 || o.WirelessDeviceCost < 1 {
			return q, fmt.Errorf("wireless interface requires device rating and base cost")
		}
		r := int64(o.WirelessRating)
		other("wireless", 2*(35*r*r+int64(o.WirelessDeviceCost)))
	case "laser", "microwave", "satellite":
		if o.WirelessRating != 0 || o.WirelessDeviceCost < 1 {
			return q, fmt.Errorf("fixed-cost wireless interface requires device cost and rating 0")
		}
		other("wireless", 2*(560+int64(o.WirelessDeviceCost)))
	default:
		return q, fmt.Errorf("unknown wireless interface: %s", wireless)
	}
	// Accessories ordered through the shop receive the published 10% markup.
	if o.MiscCost > 0 {
		other("misc", (22*int64(o.MiscCost)+9)/10)
	}
	subtotal := q.HardwareHalf + q.SoftwareHalf + q.OtherHalf
	var selected int64
	keys := strings.ToLower(strings.TrimSpace(o.Hardwired))
	if keys == "all" {
		for k, v := range components {
			if hardwireEligible(k) {
				selected += v
			}
		}
	} else if keys != "" && keys != "none" {
		seen := map[string]bool{}
		for _, key := range strings.Split(keys, ",") {
			key = strings.TrimSpace(key)
			if seen[key] || !hardwireEligible(key) || components[key] == 0 {
				return q, fmt.Errorf("duplicate, absent or non-hardwireable component: %s", key)
			}
			seen[key] = true
			selected += components[key]
		}
	}
	q.HardwireHalf = min((selected+9)/10, (subtotal+1)/2)
	q.TotalHalf = ((subtotal+q.HardwireHalf)*int64(100-o.Discount) + 99) / 100
	return q, nil
}
func hardwireEligible(key string) bool {
	switch key {
	case "bod", "sensor", "evasion", "masking", "asist", "hardening", "response", "iccm", "reality", "active", "storage", "io", "wired", "ras", "maser", "wireless":
		return true
	}
	return false // MPCP cannot hardwire to itself; ports and bundled accessories are not individually identified.
}
func (o DeckConstruction) String() string {
	yes := func(v bool) string {
		if v {
			return "yes"
		}
		return "no"
	}
	base := fmt.Sprintf("%s/%s/%s/%s/%d/%d/%d", o.ASIST, yes(o.ICCM), yes(o.RealityFilter), yes(o.RASOverride), o.CableCost, o.ExtraPorts, o.Discount)
	if o.Wireless == "" && o.WirelessRating == 0 && o.WirelessDeviceCost == 0 && !o.Maser && o.MiscCost == 0 && o.Hardwired == "" {
		return base
	}
	w, h := o.Wireless, o.Hardwired
	if w == "" {
		w = "none"
	}
	if h == "" {
		h = "none"
	}
	return base + fmt.Sprintf("/%s/%d/%d/%s/%d/%s", w, o.WirelessRating, o.WirelessDeviceCost, yes(o.Maser), o.MiscCost, h)
}
func ParseDeckConstruction(s string) (*DeckConstruction, error) {
	if strings.TrimSpace(s) == "" {
		return nil, nil
	}
	p := strings.Split(strings.ToLower(strings.TrimSpace(s)), "/")
	if len(p) != 7 && len(p) != 13 {
		return nil, fmt.Errorf("construction: use seven base fields, optionally /wireless/rating/device cost/maser/misc cost/hardwired")
	}
	for i := range p {
		p[i] = strings.TrimSpace(p[i])
	}
	if p[0] != "hot" && p[0] != "cold" {
		return nil, fmt.Errorf("construction ASIST must be hot or cold")
	}
	for _, v := range p[1:4] {
		if v != "yes" && v != "no" {
			return nil, fmt.Errorf("construction flags must be yes or no")
		}
	}
	vals := make([]int, 3)
	for i := range vals {
		v, e := strconv.Atoi(p[i+4])
		if e != nil {
			return nil, fmt.Errorf("construction: invalid number %s", p[i+4])
		}
		vals[i] = v
	}
	o := &DeckConstruction{ASIST: p[0], ICCM: p[1] == "yes", RealityFilter: p[2] == "yes", RASOverride: p[3] == "yes", CableCost: vals[0], ExtraPorts: vals[1], Discount: vals[2]}
	if len(p) == 13 {
		o.Wireless = p[7]
		if o.Wireless == "none" {
			o.Wireless = ""
		}
		var err error
		if o.WirelessRating, err = strconv.Atoi(p[8]); err != nil {
			return nil, fmt.Errorf("invalid wireless rating")
		}
		if o.WirelessDeviceCost, err = strconv.Atoi(p[9]); err != nil {
			return nil, fmt.Errorf("invalid wireless device cost")
		}
		if p[10] != "yes" && p[10] != "no" {
			return nil, fmt.Errorf("maser flag must be yes or no")
		}
		o.Maser = p[10] == "yes"
		if o.MiscCost, err = strconv.Atoi(p[11]); err != nil {
			return nil, fmt.Errorf("invalid miscellaneous cost")
		}
		o.Hardwired = p[12]
		if o.Hardwired == "none" {
			o.Hardwired = ""
		}
	}
	return o, nil
}
