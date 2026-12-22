package srcapp

import (
	"fmt"
	"strings"
)

// DetailedLifestyle records the six Sprawl Survival Guide p.128 categories.
// Area is -1..6 (Z to AAA); the others are 0..5 (Street to Luxury).
type DetailedLifestyle struct {
	Area, Comforts, Entertainment, Furnishings, Security, Space int
	Months                                                      int
	Name                                                        string
}

// Sprawl Survival Guide p.128, Lifestyle Costs Table. The first index is -1.
var detailedLifestyleCosts = []int{
	0, 15, 30, 45, 60, 70, 85, 100, 250, 400, 550, 700, 850,
	1000, 1650, 2350, 3000, 3650, 4350, 5000, 5850, 6650, 7500,
	8350, 9150, 10000, 25000, 40000, 55000, 70000, 85000,
	100000, 125000, 150000,
}

func (d DetailedLifestyle) Points() int {
	return d.Area + d.Comforts + d.Entertainment + d.Furnishings + d.Security + d.Space
}

func (d DetailedLifestyle) MonthlyCost() (int, error) {
	if d.Area < -1 || d.Area > 6 || d.Comforts < 0 || d.Comforts > 5 ||
		d.Entertainment < 0 || d.Entertainment > 5 || d.Furnishings < 0 || d.Furnishings > 5 ||
		d.Security < 0 || d.Security > 5 || d.Space < 0 || d.Space > 5 {
		return 0, fmt.Errorf("area must be -1 to 6; other lifestyle categories must be 0 to 5")
	}
	if d.Months < 1 || d.Months > 1200 {
		return 0, fmt.Errorf("paid months must be 1–1200")
	}
	// SSG p.129: Z- and E-rated neighborhoods cap Space at Middle.
	if d.Area <= 0 && d.Space > 3 {
		return 0, fmt.Errorf("Z- and E-rated areas cannot have Space above Middle (3)")
	}
	points := d.Points()
	if points < -1 || points > 32 {
		return 0, fmt.Errorf("lifestyle points outside the printed cost table")
	}
	return detailedLifestyleCosts[points+1], nil
}

func (d DetailedLifestyle) Possession() (Possession, error) {
	price, err := d.MonthlyCost()
	if err != nil {
		return Possession{}, err
	}
	name := strings.TrimSpace(d.Name)
	if name == "" {
		name = "Detailed lifestyle"
	}
	d.Name = name
	return Possession{
		Name: name, Kind: "lifestyles", Source: "Sprawl Survival Guide p.128",
		UnitCost: &price, Quantity: d.Months, DetailedLifestyle: &d,
		Notes: fmt.Sprintf("Area %d, Comforts %d, Entertainment %d, Furnishings %d, Security %d, Space %d; %d points; ¥%d/month", d.Area, d.Comforts, d.Entertainment, d.Furnishings, d.Security, d.Space, d.Points(), price),
	}, nil
}
