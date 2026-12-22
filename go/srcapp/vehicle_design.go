package srcapp

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"
)

// The supported chassis and gasoline plants below are transcribed from
// Rigger 3 Revised pp.198, 202. Additional power plants require their own
// printed-row verification before this worksheet will quote them.
type vehicleChassis struct {
	Body, CargoTenths, MaxCargoTenths, DP, MarkupHundredths int
	Handling, Seating, Entry                                string
}

var verifiedVehicleChassis = map[string]vehicleChassis{
	"Scooter":       {2, 0, 20, 50, 25, "3/6", "1 motorcycle", "—"},
	"Off-Road":      {2, 10, 90, 338, 25, "4/4", "1 motorcycle", "—"},
	"Skiff":         {3, 60, 250, 50, 125, "3", "2", "—"},
	"Water Scooter": {2, 0, 70, 36, 50, "3", "1", "—"},
	"Speedboat":     {3, 0, 300, 50, 125, "4", "1", "1 door"},
	"Sport Cruiser": {5, 480, 2400, 84, 125, "4", "2", "—"},
	"Yacht":         {8, 2400, 15000, 160, 125, "5", "2", "1 door"},
	"Sand Buggy":    {2, 40, 350, 40, 40, "4/4", "1 bucket", "—"},
	"Sedan":         {3, 60, 300, 50, 100, "4/8", "4", "2 doors + trunk"},
	"Sports Car":    {3, 30, 180, 125, 100, "4/8", "2", "2 doors + trunk"},
	"SUV":           {4, 180, 540, 70, 100, "4/6", "2", "2 doors + trunk"},
	"Subcompact":    {3, 10, 160, 30, 100, "4/8", "1", "1 door"},
	"Van":           {4, 480, 2500, 60, 100, "4/10", "2", "2 doors + sliding door + rear gate"},
}

type vehiclePlant struct {
	LoadStart, LoadMax, SpeedStart, SpeedMax, AccelStart, AccelMax int
	Signature, FuelLiters, DP                                      int
	Economy                                                        string
}

// Gasoline rows; each key must have a chassis above.
var verifiedGasolinePlants = map[string]vehiclePlant{
	"Scooter":       {60, 120, 60, 100, 4, 8, 2, 20, 55, "10 km/l"},
	"Off-Road":      {60, 120, 60, 100, 4, 8, 2, 20, 55, "10 km/l"},
	"Skiff":         {250, 600, 45, 100, 5, 9, 3, 20, 30, "7 km/l"},
	"Water Scooter": {50, 250, 45, 90, 6, 10, 3, 20, 29, "7 km/l"},
	"Speedboat":     {40, 360, 75, 240, 10, 18, 2, 100, 30, "3 km/l"},
	"Sport Cruiser": {650, 1500, 30, 100, 5, 9, 3, 200, 36, "4 km/l"},
	"Yacht":         {500, 3000, 25, 80, 3, 5, 3, 200, 60, "2 km/l"},
	"Sand Buggy":    {40, 400, 90, 120, 6, 9, 3, 40, 20, "8 km/l"},
	"Sedan":         {60, 300, 100, 160, 8, 14, 2, 60, 25, "8 km/l"},
	"Sports Car":    {40, 260, 160, 270, 10, 18, 2, 60, 70, "6 km/l"},
	"SUV":           {250, 1600, 100, 140, 7, 12, 2, 80, 30, "6 km/l"},
	"Subcompact":    {50, 500, 90, 120, 6, 10, 2, 40, 20, "8 km/l"},
	"Van":           {350, 2500, 80, 120, 5, 8, 2, 95, 40, "5 km/l"},
}

// VehicleDesign records four functional improvements from R3R pp.114–115.
// CargoTenths is tenths of a CF so the 0.2 CF increments remain exact.
type VehicleDesign struct {
	Name, Chassis, PowerPlant              string
	Speed, Acceleration, Load, CargoTenths int
}

type VehicleDesignQuote struct {
	DesignPoints, Nuyen, CargoTenths int
	Stats                            map[string]string
}

func VehicleChassisNames() []string {
	return []string{"Scooter", "Off-Road", "Skiff", "Water Scooter", "Speedboat", "Sport Cruiser", "Yacht", "Sand Buggy", "Sedan", "Sports Car", "SUV", "Subcompact", "Van"}
}

func (d VehicleDesign) Quote() (VehicleDesignQuote, error) {
	c, ok := verifiedVehicleChassis[d.Chassis]
	if !ok {
		return VehicleDesignQuote{}, fmt.Errorf("choose a verified chassis: %s", strings.Join(VehicleChassisNames(), ", "))
	}
	if !strings.EqualFold(strings.TrimSpace(d.PowerPlant), "Gasoline") {
		return VehicleDesignQuote{}, fmt.Errorf("the worksheet currently quotes book-verified gasoline power plants only")
	}
	p := verifiedGasolinePlants[d.Chassis]
	if d.Speed < p.SpeedStart || d.Speed > p.SpeedMax || d.Acceleration < p.AccelStart || d.Acceleration > p.AccelMax ||
		d.Load < p.LoadStart || d.Load > p.LoadMax || d.CargoTenths < c.CargoTenths || d.CargoTenths > c.MaxCargoTenths {
		return VehicleDesignQuote{}, fmt.Errorf("speed %d–%d, acceleration %d–%d, load %d–%d kg, cargo %.1f–%.1f CF for %s", p.SpeedStart, p.SpeedMax, p.AccelStart, p.AccelMax, p.LoadStart, p.LoadMax, float64(c.CargoTenths)/10, float64(c.MaxCargoTenths)/10, d.Chassis)
	}
	if (d.Load-p.LoadStart)%10 != 0 || (d.CargoTenths-c.CargoTenths)%2 != 0 {
		return VehicleDesignQuote{}, fmt.Errorf("increase load in 10 kg steps and cargo in 0.2 CF steps")
	}
	// R3R pp.114–115: +2 DP/speed, +25 DP/acceleration,
	// +1 DP/10 kg load, and +1 DP/0.2 CF cargo.
	dp := c.DP + p.DP + 2*(d.Speed-p.SpeedStart) + 25*(d.Acceleration-p.AccelStart) +
		(d.Load-p.LoadStart)/10 + (d.CargoTenths-c.CargoTenths)/2
	price := dp * c.MarkupHundredths // DP × mark-up × 100¥, p.113
	availability := max(2, int(math.Ceil(float64(price)/20000)))
	if availability > 30 {
		return VehicleDesignQuote{}, fmt.Errorf("availability %d exceeds the Rigger 3 Revised p.113 player limit of 30", availability)
	}
	availabilityText := fmt.Sprintf("%d/%d days", availability, availability)
	if availability == 2 {
		availabilityText = "2/24 hours" // R3R p.113 minimum availability/base time.
	}
	stats := map[string]string{
		"Handling": c.Handling, "Speed/Accel": fmt.Sprintf("%d/%d", d.Speed, d.Acceleration),
		"Body/Armor": fmt.Sprintf("%d/0", c.Body), "Sig/Autonav": fmt.Sprintf("%d/0", p.Signature),
		"Pilot/Sensor": "—/0", "Cargo/Load": fmt.Sprintf("%.1f/%d", float64(d.CargoTenths)/10, d.Load),
		"Seating": c.Seating, "Entry Points": c.Entry, "Fuel": fmt.Sprintf("G (%d l)", p.FuelLiters),
		"Economy": p.Economy, "Chassis": d.Chassis, "Design Points": fmt.Sprint(dp),
		"Availability": availabilityText,
		"Street Index": "1", "Book.Page": "r3r.113,114-115,198,202",
	}
	return VehicleDesignQuote{DesignPoints: dp, Nuyen: price, CargoTenths: d.CargoTenths, Stats: stats}, nil
}

func (d VehicleDesign) Possession(authorized bool) (Possession, error) {
	d.Name = strings.TrimSpace(d.Name)
	if d.Name == "" {
		return Possession{}, fmt.Errorf("enter a vehicle design name")
	}
	q, err := d.Quote()
	if err != nil {
		return Possession{}, err
	}
	stats, _ := json.Marshal(q.Stats)
	p := Possession{Name: d.Name, UnitCost: &q.Nuyen, Kind: "vehicles", Quantity: 1,
		Source: "Rigger 3 Revised pp.113, 114–115, 198, 202", VehicleDesign: &d,
		Notes: fmt.Sprintf("%s gasoline design: Handling %s, Speed/Accel %s, Body/Armor %s, Sig/Autonav %s, Cargo/Load %s; %d DP", d.Chassis, q.Stats["Handling"], q.Stats["Speed/Accel"], q.Stats["Body/Armor"], q.Stats["Sig/Autonav"], q.Stats["Cargo/Load"], q.DesignPoints),
	}
	if err := p.AuthorizeCustomShopImport("vehicle", authorized); err != nil {
		return Possession{}, err
	}
	p.Raw = string(stats)
	return p, nil
}
