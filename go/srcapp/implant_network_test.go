package srcapp

import (
	"bytes"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

func checkNetwork(t *testing.T, c *Character, want ...string) {
	t.Helper()
	_, is := c.ImplantNetworkReport()
	s := strings.Join(is, "\n")
	for _, w := range want {
		if !strings.Contains(s, w) {
			t.Fatalf("missing %q in %s", w, s)
		}
	}
	if len(want) == 0 && len(is) != 0 {
		t.Fatal(is)
	}
}
func TestNetworkIndividualRouterCapacity(t *testing.T) {
	c := NewCharacter()
	c.Cyberware = []Possession{{CatalogID: 4301, NetworkID: "R1"}, {CatalogID: 4301, NetworkID: "R2"}}
	for i := 0; i < 11; i++ {
		id := fmt.Sprintf("d%d", i)
		c.Cyberware = append(c.Cyberware, Possession{CatalogID: 4263, NetworkID: id}, Possession{CatalogID: 4302, NetworkHost: "r1", NetworkTarget: id})
	}
	checkNetwork(t, c, "r1 exceeds ten assigned ports")
	c.Cyberware[len(c.Cyberware)-1].NetworkHost = "r2"
	checkNetwork(t, c)
	c.Cyberware = append(c.Cyberware, Possession{CatalogID: 4302, NetworkHost: "r2", NetworkTarget: "r1"})
	checkNetwork(t, c, "requires a port at both ends")
	c.Cyberware = append(c.Cyberware, Possession{CatalogID: 4302, NetworkHost: "r1", NetworkTarget: "r2"})
	checkNetwork(t, c, "r1 exceeds ten assigned ports")
	c.Cyberware[3].NetworkHost = "r2"
	checkNetwork(t, c)
	c.Cyberware[3].NetworkTarget = "missing"
	checkNetwork(t, c, "distinct identified target")
}
func TestNetworkDNI(t *testing.T) {
	c := NewCharacter()
	c.Cyberware = []Possession{{CatalogID: 4301, NetworkID: "r"}, {CatalogID: 4335, InstallID: "arm"}, {CatalogID: 4263, NetworkID: "d", InstalledIn: "arm"}, {CatalogID: 4430, NetworkID: "n", NetworkTarget: "d", InstalledIn: "arm"}, {CatalogID: 4302, NetworkHost: "r", NetworkTarget: "n"}}
	checkNetwork(t, c)
	c.Cyberware[4].NetworkTarget = "d"
	checkNetwork(t, c, "cannot connect directly")
	c.Cyberware[4].NetworkTarget = "n"
	c.Cyberware[3].InstalledIn = "leg"
	checkNetwork(t, c, "same installed host", "no verified device assignment")
	c.Cyberware[3].InstalledIn = "arm"
	c.Cyberware[2].Quantity = 2
	checkNetwork(t, c, "single purchased device", "same installed host")
}
func TestNetworkSmartlink(t *testing.T) {
	c := NewCharacter()
	c.Cyberware = []Possession{{CatalogID: 4069, NetworkID: "s", Grade: "Alpha"}, {CatalogID: 4071, NetworkHost: "s", Grade: "Alpha"}, {CatalogID: 4072, NetworkHost: "s", Grade: "Alpha"}}
	checkNetwork(t, c, "missing eye display")
	c.Cyberware = append(c.Cyberware, Possession{CatalogID: 4193, NetworkHost: "s", Grade: "Alpha"})
	checkNetwork(t, c)
	if !strings.Contains(c.ImplantNetworkSummary(), "−2 ranged TN") {
		t.Fatal(c.ImplantNetworkSummary())
	}
	c.Cyberware[3].Grade = "Basic"
	checkNetwork(t, c, "grade differs")
	c.Cyberware = c.Cyberware[:3]
	c.Cyberware[0].ExternalSmartDisplay = true
	checkNetwork(t, c, "requires purchased smart goggles")
	c.Gear = []Possession{{CatalogID: 689}}
	checkNetwork(t, c)
	if !strings.Contains(c.ImplantNetworkSummary(), "−1 ranged TN") {
		t.Fatal(c.ImplantNetworkSummary())
	}
	path := filepath.Join(t.TempDir(), "network.json")
	if err := SaveJSON(path, c); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadJSON(path)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.ImplantNetworkSummary() != c.ImplantNetworkSummary() {
		t.Fatal("network not preserved")
	}
	var b bytes.Buffer
	if err = loaded.ExportHTML(&b); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(b.String(), "assembled with external display") {
		t.Fatal("missing sheet network")
	}
	c.Cyberware = append(c.Cyberware, Possession{CatalogID: 4068, NetworkID: "S"})
	checkNetwork(t, c, "Duplicate implant network ID")
}

func TestNetworkPortClass(t *testing.T) {
	c := NewCharacter()
	c.Cyberware = []Possession{{CatalogID: 4301, NetworkID: "r"}, {CatalogID: 4181, InstallID: "eyes"}, {CatalogID: 4193, NetworkID: "display", InstalledIn: "eyes"}, {CatalogID: 4303, NetworkHost: "r", NetworkTarget: "display"}}
	checkNetwork(t, c, "requires headware port")
	c.Cyberware[3].CatalogID = 4302
	checkNetwork(t, c)
}
