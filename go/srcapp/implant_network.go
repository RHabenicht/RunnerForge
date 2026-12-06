package srcapp

import (
	"fmt"
	"strings"
)

// Network identifiers are independent of anatomical installation IDs. They
// identify individual purchases; splitting a quantity is required to wire it.
// Paid adaptation is explicit; already-adapted devices do not need this option.
func (p Possession) CanPurchaseDNIAdaptation() bool {
	_, replacement := p.ImplantCapacity()
	return p.Count() == 1 && p.NetworkRole() == "device" && !replacement && !p.SensoryHost()
}

func (p Possession) NetworkRole() string {
	switch p.CatalogID {
	case 4301:
		return "router"
	case 4302, 4303:
		return "router port"
	case 4430:
		return "DNI"
	case 4064, 4065, 4319, 4320, 4525, 4526:
		return "complete smartlink"
	case 4068, 4069:
		return "smartlink processor"
	case 4066, 4067, 4070, 4071, 4072, 4073, 4074, 4321, 4193, 4188, 4263, 4268, 4607, 4608:
		return "smartlink component or substitute"
	}
	return "device"
}

// M&M pp. 21–22, 32, 38, 45: explicit wiring checks. The model does
// not infer wiring or charge additional gear merely because it is needed.
func (ch *Character) ImplantNetworkReport() (string, []string) {
	var issues, summary []string
	add := func(s string) { issues = append(issues, s) }
	devices := map[string]Possession{}
	duplicates := map[string]bool{}
	routerActive := false
	for _, p := range ch.Cyberware {
		if (p.NetworkRole() == "router" || p.NetworkRole() == "router port") && (p.NetworkID != "" || p.NetworkHost != "" || p.NetworkTarget != "") {
			routerActive = true
		}
		id := implantKey(p.NetworkID)
		if id == "" {
			continue
		}
		if _, ok := devices[id]; ok {
			duplicates[id] = true
			add("Duplicate implant network ID: " + id)
		}
		devices[id] = p
		if p.Count() != 1 {
			add("Network ID requires a single purchased device: " + p.Name)
			duplicates[id] = true
		}
	}
	lookup := func(id string) (Possession, bool) {
		k := implantKey(id)
		p, ok := devices[k]
		return p, ok && !duplicates[k] && k != ""
	}
	ports := map[string]int{}
	links := map[[2]string]bool{}
	dniTargets := map[string]bool{}
	validDNI := map[string]bool{}
	members := map[string][]Possession{}
	// DNI is separate from router communication; it must be assigned to the
	// same replacement as the device. A custom adaptation remains GM review.
	for _, p := range ch.Cyberware {
		if p.CatalogID != 4430 || implantKey(p.NetworkTarget) == "" {
			continue
		}
		t, ok := lookup(p.NetworkTarget)
		if p.Count() != 1 || !ok || t.CatalogID == 4430 || t.NetworkRole() == "router port" || !ch.isLimbNetworkDevice(p) || implantKey(p.InstalledIn) != implantKey(t.InstalledIn) {
			add("DNI must identify one device in the same installed host: " + p.Name)
			continue
		}
		k := implantKey(p.NetworkTarget)
		if dniTargets[k] {
			add("Multiple DNI assignments to device: " + k)
		}
		dniTargets[k] = true
		if _, valid := lookup(p.NetworkID); valid {
			validDNI[implantKey(p.NetworkID)] = true
		}
		summary = append(summary, fmt.Sprintf("DNI %s → %s (device adaptation subject to review)", p.NetworkID, k))
	}
	for _, p := range ch.Cyberware {
		role := p.NetworkRole()
		if p.DNIAdapted {
			if !p.CanPurchaseDNIAdaptation() {
				add("DNI adaptation requires one eligible device: " + p.Name)
			} else {
				summary = append(summary, "DNI-adapted device: "+p.Name+" (150% device price)")
			}
		}
		host := implantKey(p.NetworkHost)
		target := implantKey(p.NetworkTarget)
		if target != "" && role != "router port" && role != "DNI" {
			add("Target assignment is only supported for router ports and DNI: " + p.Name)
		}
		if p.ExternalSmartDisplay && role != "smartlink processor" && role != "complete smartlink" {
			add("External display setting requires a smartlink system: " + p.Name)
		}
		if role == "smartlink processor" && implantKey(p.NetworkID) == "" {
			add("Smartlink processor requires a system ID and component assignments: " + p.Name)
		}
		if (p.CatalogID == 4070 || p.CatalogID == 4071 || p.CatalogID == 4072 || p.CatalogID == 4321) && host == "" {
			add("Smartlink subsystem requires a system assignment: " + p.Name)
		}
		if role == "DNI" && implantKey(p.NetworkID) != "" && target == "" {
			add("DNI target assignment missing: " + p.Name)
		}
		if role == "router port" {
			if host == "" && target == "" {
				if routerActive {
					add("Router port assignment missing: " + p.Name)
				}
				continue
			}
			r, ok := lookup(host)
			t, ok2 := lookup(target)
			if !ok || r.CatalogID != 4301 {
				add("Router port requires an identified router: " + p.Name)
				continue
			}
			if p.Count() != 1 {
				add("Split router ports into individual purchases before assigning: " + p.Name)
				continue
			}
			ports[host]++
			if _, _, valid := r.CyberGrade(); !valid {
				add("Invalid router grade: " + host)
			}
			if _, _, valid := p.CyberGrade(); !valid {
				add("Invalid router port grade: " + host)
			}
			if implantGrade(r.Grade) != implantGrade(p.Grade) {
				add("Router port grade differs from router: " + host)
			}
			if !ok2 || target == host || t.NetworkRole() == "router port" {
				add("Router port requires a distinct identified target device: " + p.Name)
				continue
			}
			if t.CatalogID == 4430 && !validDNI[target] {
				add("Router target DNI has no verified device assignment: " + target)
			}
			if ch.isLimbNetworkDevice(t) && t.CatalogID != 4430 {
				add("Router cannot connect directly to a limb-installed device; connect to its DNI: " + target)
				continue
			}
			// The source uses headware pricing for the DNI endpoint of a limb.
			// Other port classes are checked only when the catalog explicitly identifies headware.
			if t.CatalogID == 4430 || t.CatalogID == 4301 {
				if p.CatalogID != 4302 {
					add("Router target requires headware port: " + target)
				}
			} else if item, ok := eligibilityItem(t.CatalogID); ok && (fmt.Sprint(item.Fields["Category"]) == "H" || fmt.Sprint(item.Fields["Category"]) == "E") && !ch.isLimbNetworkDevice(t) {
				if p.CatalogID != 4302 {
					add("Router target requires headware port: " + target)
				}
			}
			key := [2]string{host, target}
			if links[key] {
				add("Duplicate router connection: " + host + " → " + target)
			}
			links[key] = true
			summary = append(summary, fmt.Sprintf("Router %s → %s", host, target))
		} else if host != "" {
			h, ok := lookup(host)
			if !ok || (h.NetworkRole() != "smartlink processor" && h.NetworkRole() != "complete smartlink") || host == implantKey(p.NetworkID) {
				add("Smartlink component requires an identified system or processor: " + p.Name)
				continue
			}
			if role != "smartlink component or substitute" {
				add("Unsupported smartlink component: " + p.Name)
				continue
			}
			if p.Count() != 1 {
				add("Split smartlink components into individual purchases: " + p.Name)
				continue
			}
			members[host] = append(members[host], p)
		}
	}
	// Iterate in purchase order for stable report output.
	for _, p := range ch.Cyberware {
		id := implantKey(p.NetworkID)
		role := p.NetworkRole()
		if id == "" || duplicates[id] {
			continue
		}
		if role == "router" {
			summary = append(summary, fmt.Sprintf("Router %s: %d / 10 assigned ports", id, ports[id]))
			if ports[id] > 10 {
				add("Router " + id + " exceeds ten assigned ports")
			}
			for _, t := range ch.Cyberware {
				k := implantKey(t.NetworkID)
				if t.CatalogID == 4301 && links[[2]string{id, k}] && !links[[2]string{k, id}] {
					add("Router-to-router link requires a port at both ends: " + id + " → " + k)
				}
			}
		}
		if role != "smartlink processor" && role != "complete smartlink" {
			continue
		}
		start := len(issues)
		if _, _, valid := p.CyberGrade(); !valid {
			add("Invalid smartlink system grade: " + id)
		}
		complete := role == "complete smartlink"
		input, display, rig := complete, complete, complete
		for _, m := range members[id] {
			if _, _, valid := m.CyberGrade(); !valid {
				add("Invalid smartlink component grade: " + m.Name)
			}
			if implantGrade(m.Grade) != implantGrade(p.Grade) {
				add("Smartlink component grade differs from system " + id + ": " + m.Name)
			}
			switch m.CatalogID {
			case 4071, 4321, 4188, 4263, 4268:
				input = true
			case 4070, 4193:
				display = true
			case 4072, 4607, 4608:
				rig = true
			case 4066, 4067, 4073, 4074: // accessories, not core components
			}
		}
		external := p.ExternalSmartDisplay
		if external {
			owned := false
			for _, g := range ch.Gear {
				if g.Count() > 0 && ((g.CatalogID >= 683 && g.CatalogID <= 685) || (g.CatalogID >= 689 && g.CatalogID <= 691)) {
					owned = true
				}
			}
			if !owned {
				add("External smartlink display requires purchased smart goggles: " + id)
			} else {
				display = true
			}
		}
		if !input {
			add("Smartlink " + id + " missing induction pad or datajack")
		}
		if !display {
			add("Smartlink " + id + " missing eye display, image link or smart goggles")
		}
		if !rig {
			add("Smartlink " + id + " missing limited simsense rig or compatible simrig")
		}
		if len(issues) > start {
			summary = append(summary, "Smartlink "+id+": incomplete or invalid (review)")
		} else if external {
			summary = append(summary, "Smartlink "+id+": assembled with external display (−1 ranged TN; compatible weapon required)")
		} else {
			summary = append(summary, "Smartlink "+id+": assembled cybernetic system (−2 ranged TN; compatible weapon required)")
		}
	}
	return strings.Join(summary, "; "), issues
}
func (ch *Character) ImplantNetworkSummary() string { s, _ := ch.ImplantNetworkReport(); return s }

// Sensory hosts are not cyberlimbs; do not reject a headware accessory just
// because it is installed in a cybereye or cyberear.
func (ch *Character) isLimbNetworkDevice(p Possession) bool {
	key := implantKey(p.InstalledIn)
	if key == "" {
		return false
	}
	for _, h := range ch.Cyberware {
		if implantKey(h.InstallID) == key {
			if _, ok := h.ImplantCapacity(); ok {
				return true
			}
		}
	}
	return false
}
