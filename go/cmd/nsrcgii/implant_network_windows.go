//go:build windows

package main

import (
	"fmt"
	"strings"
)

func loadImplantNetwork() {
	labels := map[int]string{10: "Selected implant", 11: "Unique device ID (one purchase)", 12: "Router or smartlink system ID", 13: "Target device ID (router port or DNI)", 14: "Device role", 15: "Network summary / review", 16: "External smart goggles (yes/no; system only)", 17: "Paid DNI adaptation (yes/no)"}
	for id := 10; id <= 17; id++ {
		show := uintptr(0)
		if l, ok := labels[id]; ok {
			set(contentsLabels[id], l)
			show = 5
		}
		procShow.Call(contentsLabels[id], show)
		procShow.Call(contentsFields[id], show)
	}
	for _, id := range []int{10, 14, 15} {
		send(contentsFields[id], 0x00CF, 1, 0)
	}
	summary, issues := app.char.ImplantNetworkReport()
	set(contentsFields[15], "Buy implants first. Give devices unique IDs. Assign each router port to its router and target. For a smartlink component, enter its processor/system ID. Assign DNI to a device in its own limb. Select paid adaptation only if not already adapted.\r\n"+summary+"\r\n"+strings.Join(issues, "\r\n"))
	if contentsIndex < 0 || contentsIndex >= len(app.char.Cyberware) {
		return
	}
	p := app.char.Cyberware[contentsIndex]
	set(contentsFields[10], p.Name)
	set(contentsFields[11], p.NetworkID)
	set(contentsFields[12], p.NetworkHost)
	set(contentsFields[13], p.NetworkTarget)
	set(contentsFields[14], p.NetworkRole())
	if p.DNIAdapted {
		set(contentsFields[17], "yes")
	}
	if p.ExternalSmartDisplay {
		set(contentsFields[16], "yes")
	}
}
func applyImplantNetwork() error {
	if contentsIndex < 0 || contentsIndex >= len(app.char.Cyberware) {
		return fmt.Errorf("select an existing cyberware purchase")
	}
	p := app.char.Cyberware[contentsIndex]
	p.NetworkID = strings.TrimSpace(get(contentsFields[11]))
	p.NetworkHost = strings.TrimSpace(get(contentsFields[12]))
	p.NetworkTarget = strings.TrimSpace(get(contentsFields[13]))
	s := strings.ToLower(strings.TrimSpace(get(contentsFields[16])))
	if s != "" && s != "yes" && s != "no" {
		return fmt.Errorf("enter yes, no or blank")
	}
	p.ExternalSmartDisplay = s == "yes"
	a := strings.ToLower(strings.TrimSpace(get(contentsFields[17])))
	if a != "" && a != "yes" && a != "no" {
		return fmt.Errorf("enter yes or no for DNI adaptation")
	}
	p.DNIAdapted = a == "yes"
	if p.DNIAdapted && !p.CanPurchaseDNIAdaptation() {
		return fmt.Errorf("paid DNI adaptation requires one eligible device")
	}
	if p.Count() != 1 && (p.NetworkID != "" || p.NetworkHost != "" || p.NetworkTarget != "" || p.ExternalSmartDisplay) {
		return fmt.Errorf("split the purchase into single units before assigning devices")
	}
	if p.ExternalSmartDisplay && p.NetworkRole() != "smartlink processor" && p.NetworkRole() != "complete smartlink" {
		return fmt.Errorf("external display is a smartlink system setting")
	}
	for i, v := range app.char.Cyberware {
		if i != contentsIndex && p.NetworkID != "" && strings.EqualFold(strings.TrimSpace(v.NetworkID), p.NetworkID) {
			return fmt.Errorf("device ID already exists")
		}
	}
	if err := app.char.ReplacePossession("Cyberware", contentsIndex, &p); err != nil {
		return err
	}
	app.dirty = true
	app.update()
	contentsRefresh()
	return nil
}
