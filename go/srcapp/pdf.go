package srcapp

import (
	"bytes"
	_ "embed"
	"fmt"
	"io"
	"strings"

	"github.com/go-pdf/fpdf"
)

//go:embed fonts/DejaVuSansCondensed.ttf
var pdfFont []byte

// ExportPDF writes the complete character record with an embedded Unicode font.
// It does not depend on Edge, a printer driver, or an internet connection.
func (ch *Character) ExportPDF(w io.Writer) error {
	pdf := fpdf.New("P", "mm", "Letter", "")
	pdf.SetMargins(17, 16, 17)
	pdf.SetAutoPageBreak(true, 16)
	pdf.AddUTF8FontFromBytes("DejaVu", "", pdfFont)
	pdf.SetTitle(ch.Name+" — RunnerForge", true)
	pdf.SetAuthor("RunnerForge", true)
	pdf.SetFooterFunc(func() {
		pdf.SetY(-12)
		pdf.SetFont("DejaVu", "", 8)
		pdf.SetTextColor(95, 95, 95)
		pdf.CellFormat(0, 5, fmt.Sprintf("RunnerForge  •  Page %d", pdf.PageNo()), "", 0, "C", false, 0, "")
	})
	pdf.AddPage()
	pdf.SetFont("DejaVu", "", 17)
	pdf.SetTextColor(28, 37, 54)
	pdf.MultiCell(0, 9, ch.Name, "", "L", false)
	pdf.SetFont("DejaVu", "", 10)
	pdf.MultiCell(0, 6, "Shadowrun Third Edition  •  "+ch.Race, "", "L", false)

	line := func(s string) {
		pdf.SetFont("DejaVu", "", 9)
		pdf.SetTextColor(35, 35, 35)
		pdf.MultiCell(0, 4.8, strings.ReplaceAll(s, "\t", "    "), "", "L", false)
	}
	section := func(s string) {
		if pdf.GetY() > 250 {
			pdf.AddPage()
		}
		pdf.Ln(3)
		pdf.SetFont("DejaVu", "", 12)
		pdf.SetTextColor(28, 37, 54)
		pdf.MultiCell(0, 7, s, "B", "L", false)
	}
	section("Character")
	if ch.RealName != "" {
		line("Real name: " + ch.RealName)
	}
	if ch.Tradition != "" {
		line("Tradition / aspect: " + ch.Tradition)
	}
	if traits := ch.RacialTraits(); traits != "" {
		line("Racial traits: " + traits)
	}
	if albino := ch.AlbinoDescription(); albino != "" {
		line(albino)
	}
	if s := ch.GhoulDescription(); s != "" {
		line(s)
	}
	if s := ch.ShapeshifterDescription(); s != "" {
		line(s)
		line(ch.ShapeFormSummary())
	}
	section("Attributes")
	for _, name := range attributeKeys {
		label := fmt.Sprintf("%s: %s", name, ch.AttributeRatingText(name))
		if ch.bonusAttributePoint(name) > 0 {
			label += "  (+1 Bonus Attribute Point Edge)"
		}
		line(label)
	}
	section("Derived values")
	for _, s := range []string{
		fmt.Sprintf("Reaction: %d     Initiative: %d + %dD6", ch.Reaction(), ch.Reaction(), ch.InitiativeDice()),
		fmt.Sprintf("Bio Index: %.2f     Essence Index: %.2f     Essence: %.2f", ch.BioIndex(), ch.EssenceIndex(), ch.Essence()),
		fmt.Sprintf("Magic: %d     Combat Pool: %d     Spell Pool: %d", ch.Magic(), ch.CombatPool(), ch.SpellPool()),
		fmt.Sprintf("Karma: %d     Karma Pool: %d", ch.Karma, ch.KarmaPool),
	} {
		line(s)
	}
	section("Character creation")
	if ch.BuildPoints != nil {
		total, _ := ch.buildPointTotal()
		line(fmt.Sprintf("Build Points: %d / %d; Magic: %s; Resources: %d", total, ch.BuildPoints.Budget, ch.BuildPoints.Magic, ch.BuildPoints.Resources))
	} else {
		for _, name := range priorityNames {
			line(name + ": " + ch.Priority[name])
		}
		line(fmt.Sprintf("Attributes: %d / %d points; Active skills: %d / %d points", ch.AttributeSpent(), ch.AttributeBudget(), ch.SkillSpent(), ch.SkillBudget()))
	}
	resources := ch.ResourceAllocation()
	allocation := ch.SkillAllocation()
	magic := ch.MagicAllocation()
	line(fmt.Sprintf("Resources: ¥%d spent / ¥%d budget (priced entries)", resources.Spent, ch.ResourceBudget()))
	line(fmt.Sprintf("Active skills: %d; Knowledge: %d / %d; Languages: %d / %d", allocation.Active, allocation.Knowledge, allocation.KnowledgeBudget, allocation.Language, allocation.LanguageBudget))
	line(fmt.Sprintf("Spell Points: %d / %d; Power Points: %.2f / %d", magic.SpellSpent, magic.SpellBudget, magic.PowerSpent, ch.Magic()))
	section("Skills")
	for _, skill := range ch.SortedSkills() {
		s := fmt.Sprintf("%s  •  %s  •  Rating %d  •  Linked: %s", skill.Name, skill.Class(), skill.Rating, ch.SkillLinkDisplay(skill))
		if spec := skill.SpecializationText(); spec != "" {
			s += "  •  " + spec
		}
		if skill.Class() == "Language" {
			s += fmt.Sprintf("  •  Read/write %d", skill.ReadWriteRating())
		}
		line(s)
	}
	for _, group := range PossessionGroups {
		items := ch.Possessions(group)
		if items == nil || len(*items) == 0 {
			continue
		}
		section(group)
		for index, item := range *items {
			s := item.Name
			if item.CustomShopType != "" {
				s += "  •  Custom " + item.CustomShopType + " shop import (authorized)"
			}
			if item.Rating != 0 {
				s += fmt.Sprintf("  •  Rating %d", item.Rating)
			}
			s += fmt.Sprintf("  •  Quantity %d", item.Count())
			if item.UnitCost != nil {
				price := item.ChargedUnitCost()
				if group == "Cyberware" {
					price = ch.CyberwareUnitCost(item)
				}
				if group == "Bioware" {
					price = ch.BiowareUnitCost(item)
				}
				s += fmt.Sprintf("  •  ¥%d each", price)
			}
			if item.Source != "" {
				s += "  •  " + item.Source
			}
			line(s)
			for _, detail := range []struct{ label, value string }{
				{"Grade", item.Grade}, {"Bioware quality", item.BioQualityDisplay()},
				{"Install ID", item.InstallID}, {"Installed in", item.InstalledIn},
				{"Limb position", item.LimbPosition}, {"Armor facing", item.ArmorFacing},
				{"Modifiers", item.Modifiers}, {"Notes", item.Notes}, {"Source details", item.Raw},
			} {
				if detail.value != "" {
					line("    " + detail.label + ": " + detail.value)
				}
			}
			pointCost := item.PointCost
			if group == "Adept powers" {
				if cost, known := ch.AdeptPowerCost(index, item.Rating); known {
					pointCost = &cost
				}
			}
			if pointCost != nil {
				line(fmt.Sprintf("    Point cost: %.2f", *pointCost))
			}
			if item.BioIndex != nil {
				line(fmt.Sprintf("    Bio Index: %.2f", item.ChargedBioIndex()))
			}
			if item.EssenceCost != 0 || item.InstalledIn != "" || item.SingleEye {
				value := item.ChargedEssence()
				if group == "Cyberware" {
					value = ch.CyberwareEssence(item)
				}
				line(fmt.Sprintf("    Essence cost: %.2f", value))
			}
			if item.SingleEye {
				line("    Single cybereye configuration")
			}
			if item.EssenceFree {
				line("    Selected for free Essence allowance (subject to validation)")
			}
		}
	}
	for _, extra := range []struct{ title, value string }{
		{"Physical augmentation", ch.PhysicalAugmentationSummary()},
		{"Protective augmentation", ch.ProtectiveAugmentationSummary()},
		{"Biological augmentation", ch.BiologicalAugmentationSummary()},
		{"Bioware burden", ch.BiowareBurdenSummary()},
		{"Implant network", ch.ImplantNetworkSummary()},
		{"Cyberdeck loadout", ch.DeckLoadoutSummary()},
		{"Initiative profiles", ch.InitiativeModesSummary()},
		{"Reflex augmentation", ch.ReflexAugmentationSummary()},
		{"Adept powers in play", ch.AdeptEffectsSummary()},
		{"Cyberlimb plating and concealability", ch.LimbArmorSummary()},
		{"Equipment legality review", ch.EquipmentLegalitySummary()},
	} {
		if extra.value != "" {
			section(extra.title)
			line(extra.value)
		}
	}
	if len(ch.Advancements) > 0 {
		section("Advancement record")
		for _, a := range ch.Advancements {
			line(fmt.Sprintf("%s: %s  •  %d → %d  •  %d karma", a.Kind, a.Name, a.From, a.To, a.Karma))
		}
	}
	section("Notes")
	line(ch.Notes)
	if len(ch.LegacyWarnings) > 0 {
		section("Import review")
		for _, s := range ch.LegacyWarnings {
			line("• " + s)
		}
	}
	if reviews := ch.EquipmentAvailabilityReview(); len(reviews) > 0 {
		section("Availability review (advisory)")
		for _, s := range reviews {
			line("• " + s)
		}
	}
	if issues := ch.Validate(); len(issues) > 0 {
		section("Validation review")
		for _, s := range issues {
			line("• " + s)
		}
	}
	return pdf.Output(w)
}

func (ch *Character) SavePDF(path string) error {
	var b bytes.Buffer
	if err := ch.ExportPDF(&b); err != nil {
		return err
	}
	return atomicWrite(path, b.Bytes())
}
