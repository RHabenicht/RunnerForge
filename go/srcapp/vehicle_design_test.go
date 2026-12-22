package srcapp

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestRigger3RevisedGasolineVehicleDesign(t *testing.T) {
	d := VehicleDesign{Name: "Bayou skiff", Chassis: "Skiff", PowerPlant: "Gasoline", Speed: 55, Acceleration: 6, Load: 350, CargoTenths: 100}
	q, err := d.Quote()
	if err != nil {
		t.Fatal(err)
	}
	// Chassis 50 + plant 30 + speed 20 + acceleration 25 + load 10 + cargo 20.
	if q.DesignPoints != 155 || q.Nuyen != 19375 || q.Stats["Cargo/Load"] != "10.0/350" || q.Stats["Availability"] != "2/24 hours" {
		t.Fatalf("book calculation: %+v", q)
	}
	if _, err := d.Possession(false); err == nil {
		t.Fatal("unapproved shop import succeeded")
	}
	p, err := d.Possession(true)
	if err != nil || !p.CustomShopAuthorized || p.VehicleDesign == nil || !strings.Contains(p.Raw, "Speed/Accel") {
		t.Fatalf("approved design import: %+v %v", p, err)
	}
	ch := NewCharacter()
	ch.Vehicles = append(ch.Vehicles, p)
	path := filepath.Join(t.TempDir(), "vehicle.json")
	if err := SaveJSON(path, ch); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadJSON(path)
	if err != nil || loaded.Vehicles[0].VehicleDesign.Chassis != "Skiff" || *loaded.Vehicles[0].UnitCost != q.Nuyen {
		t.Fatalf("vehicle round trip: %+v %v", loaded, err)
	}
	bad := d
	bad.Speed = 105
	if _, err := bad.Quote(); err == nil {
		t.Fatal("unverified speed accepted")
	}
	bad = d
	bad.CargoTenths = 101
	if _, err := bad.Quote(); err == nil {
		t.Fatal("non-table cargo increment accepted")
	}
	bad = d
	bad.PowerPlant = "Fusion"
	if _, err := bad.Quote(); err == nil {
		t.Fatal("unverified power plant accepted")
	}
	if _, err := (VehicleDesign{Chassis: "Yacht", PowerPlant: "Gasoline", Speed: 25, Acceleration: 3, Load: 500, CargoTenths: 15000}).Quote(); err == nil {
		t.Fatal("vehicle above the printed player availability limit accepted")
	}
}
