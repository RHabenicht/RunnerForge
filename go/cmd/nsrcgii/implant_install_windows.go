//go:build windows

package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

func loadImplantInstallation() {
	labels := map[int]string{10: "Selected cyberware (read-only)", 11: "Unique host ID (limb, cybereyes or cyberears)", 12: "Installed in host ID (accessories only)", 13: "Custom ECU per item (only if published value unknown)", 14: "Published capacity / equipment cost", 15: "Installation summary", 16: "Single cybereye? (yes / blank)", 17: "Free Essence? (yes / blank)"}
	for id := 10; id <= 17; id++ {
		show := uintptr(0)
		if label, ok := labels[id]; ok {
			set(contentsLabels[id], label)
			show = 5
		}
		procShow.Call(contentsLabels[id], show)
		procShow.Call(contentsFields[id], show)
	}
	for _, id := range []int{10, 14, 15} {
		send(contentsFields[id], 0x00CF, 1, 0)
	}
	var summary strings.Builder
	summary.WriteString("Add or edit purchases in Cyberware first. New cyberlimbs already have a host ID and position. Existing unassigned limbs and sensory hosts need IDs. Enter the host ID on each enhancement or accessory, then Apply. Select free Essence for whole eye/ear accessories; invalid allowances remain charged. For a single eye retain full pair base price and Essence in Cyberware.\r\n")
	summary.WriteString(app.char.PhysicalAugmentationSummary() + "\r\n")
	summary.WriteString(app.char.LimbArmorSummary() + "\r\n")
	summary.WriteString(app.char.ProtectiveAugmentationSummary() + "\r\n")
	summary.WriteString(app.char.ReflexAugmentationSummary() + "\r\n")
	for _, r := range app.char.ImplantCapacities() {
		fmt.Fprintf(&summary, "%s: %.2f / %.2f ECU; Integrity %d\r\n", r.ID, r.Used, r.Capacity, r.Integrity)
	}
	for _, limb := range app.char.PhysicalAugmentation().Limbs {
		fmt.Fprintf(&summary, "%s: %s; Strength %d, Quickness %d\r\n", limb.Position, limb.Name, limb.Strength, limb.Quickness)
	}
	for _, r := range app.char.SensoryCapacities() {
		fmt.Fprintf(&summary, "%s: %.2f / %.2f free Essence; %.2f total accessories\r\n", r.ID, r.Exempt, r.Allowance, r.Total)
	}
	if contentsIndex >= 0 && contentsIndex < len(app.char.Cyberware) {
		p := app.char.Cyberware[contentsIndex]
		set(contentsFields[10], p.Name)
		set(contentsFields[11], p.InstallID)
		set(contentsFields[12], p.InstalledIn)
		if p.SingleEye {
			set(contentsFields[16], "yes")
		}
		if p.EssenceFree {
			set(contentsFields[17], "yes")
		}
		if p.LimbPositionKind() != "" {
			set(contentsLabels[13], "Limb position (left "+p.LimbPositionKind()+" / right "+p.LimbPositionKind()+")")
			set(contentsFields[13], p.LimbPosition)
		} else if p.BodyPlating() {
			set(contentsLabels[13], "Torso armor facing (front / back; blank for limbs)")
			set(contentsFields[13], p.ArmorFacing)
		} else if p.CustomECU != nil {
			set(contentsFields[13], strconv.FormatFloat(*p.CustomECU, 'f', -1, 64))
		}
		if v, ok := p.ImplantCapacity(); ok {
			set(contentsFields[14], fmt.Sprintf("%.2f ECU per limb", v))
		} else if p.SensoryHost() {
			set(contentsFields[14], "Sensory host: see allowance summary")
		} else if v, ok := p.PublishedECU(); ok {
			set(contentsFields[14], fmt.Sprintf("%.2f ECU per item", v))
		} else {
			set(contentsFields[14], "Not verified")
		}
	}
	set(contentsFields[15], summary.String())
}
func applyImplantInstallation() error {
	if contentsIndex < 0 || contentsIndex >= len(app.char.Cyberware) {
		return fmt.Errorf("select an existing cyberware purchase")
	}
	p := app.char.Cyberware[contentsIndex]
	p.InstallID = strings.TrimSpace(get(contentsFields[11]))
	p.InstalledIn = strings.TrimSpace(get(contentsFields[12]))
	p.CustomECU = nil
	for _, field := range []int{16, 17} {
		v := strings.ToLower(strings.TrimSpace(get(contentsFields[field])))
		if v != "" && v != "yes" && v != "no" {
			return fmt.Errorf("enter yes, no or leave blank")
		}
	}
	p.SingleEye = strings.EqualFold(strings.TrimSpace(get(contentsFields[16])), "yes")
	p.EssenceFree = strings.EqualFold(strings.TrimSpace(get(contentsFields[17])), "yes")
	if p.SingleEye && (p.CatalogID != 4181 || p.InstallID == "" || p.Count() != 1) {
		return fmt.Errorf("single cybereye requires an identified eye replacement purchase")
	}
	if p.EssenceFree && p.InstalledIn == "" {
		return fmt.Errorf("free Essence requires a sensory host assignment")
	}
	if p.InstallID != "" {
		if _, ok := p.ImplantCapacity(); (!ok && !p.SensoryHost()) || p.Count() != 1 || p.InstalledIn != "" {
			return fmt.Errorf("host must be one supported replacement limb or sensory purchase")
		}
	}
	if p.LimbPositionKind() != "" {
		p.LimbPosition = strings.ToLower(strings.TrimSpace(get(contentsFields[13])))
		if p.LimbPosition != "" && !p.ValidLimbPosition(p.LimbPosition) {
			return fmt.Errorf("enter left %s or right %s", p.LimbPositionKind(), p.LimbPositionKind())
		}
	} else if p.BodyPlating() {
		p.ArmorFacing = strings.ToLower(strings.TrimSpace(get(contentsFields[13])))
		if p.ArmorFacing != "" && p.ArmorFacing != "front" && p.ArmorFacing != "back" {
			return fmt.Errorf("enter front, back or blank")
		}
	} else if t := strings.TrimSpace(get(contentsFields[13])); t != "" {
		if _, ok := p.PublishedECU(); ok {
			return fmt.Errorf("published ECU cannot be overridden")
		}
		v, e := strconv.ParseFloat(t, 64)
		if e != nil || math.IsNaN(v) || math.IsInf(v, 0) || v < 0 || v > 100 {
			return fmt.Errorf("enter a nonnegative ECU value up to 100")
		}
		p.CustomECU = &v
	}
	if err := app.char.ReplacePossession("Cyberware", contentsIndex, &p); err != nil {
		return err
	}
	app.dirty = true
	app.update()
	contentsRefresh()
	return nil
}
