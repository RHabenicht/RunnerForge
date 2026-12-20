package srcapp

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

func TestSkillCostsAndFreePools(t *testing.T) {
	ch := NewCharacter()
	ch.Attributes["Body"] = 3
	ch.Attributes["Intelligence"] = 4
	ch.Attributes["Quickness"] = 5
	ch.Skills = []Rated{{Name: "Athletics", Rating: 6}, {Name: "Electronics", Rating: 3, Specialization: "Maglocks"}, {Name: "Corporate politics", Rating: 4, Category: "Knowledge"}, {Name: "English", Rating: 4, Category: "Language"}, {Name: "Japanese", Rating: 4, Category: "Language"}}
	a := ch.SkillAllocation()
	if a.Active != 13 || a.Knowledge != 4 || a.Language != 8 || a.KnowledgeBudget != 20 || a.LanguageBudget != 6 || len(a.Issues) != 0 {
		t.Fatalf("allocation: %+v", a)
	}
	if ch.Skills[1].SpecializationRating() != 5 || ch.Skills[3].ReadWriteRating() != 2 {
		t.Fatal("specialization or literacy")
	}
	ch.Skills = append(ch.Skills, Rated{Name: "Physics", Category: "Knowledge", Rating: 6}, Rated{Name: "Chemistry", Category: "Knowledge", Rating: 6})
	if len(ch.SkillAllocation().Issues) == 0 {
		t.Fatal("language overflow did not consume knowledge allowance")
	}
	ch.Skills = []Rated{{Name: "Car", Rating: 6}}
	if ch.SkillSpent() != 8 {
		t.Fatalf("Reaction-linked skill cost %d", ch.SkillSpent())
	}
}

func TestIndividualSkillCostMatchesAllocationAndBuildPoints(t *testing.T) {
	ch := NewCharacter()
	ch.Attributes["Body"] = 2
	ch.Attributes["Quickness"] = 3
	ch.Attributes["Intelligence"] = 4
	ch.Attributes["Willpower"] = 5
	ch.Skills = []Rated{
		{Name: "Pistols", Rating: 4},
		{Name: "Car", Rating: 6},
		{Name: "Electronics", Rating: 3, Specialization: "Maglocks"},
		{Name: "Custom physical skill", Rating: 3, Category: "Active", LinkedAttribute: "Body"},
		{Name: "Local knowledge", Rating: 5, Category: "Knowledge"},
	}
	for i, want := range []int{5, 9, 4, 4, 6} {
		if got, ok := ch.SkillPointCost(ch.Skills[i]); !ok || got != want {
			t.Errorf("%s cost = %d, valid %v; want %d", ch.Skills[i].Name, got, ok, want)
		}
	}
	if got, ok := ch.SkillPointCost(Rated{Name: "Unlisted skill", Rating: 3, Category: "Active"}); ok || got != 0 {
		t.Fatal("unlinked custom skill showed a cost")
	}
	allocation := ch.SkillAllocation()
	if allocation.Active != 22 || allocation.Knowledge != 6 {
		t.Fatalf("individual costs differ from pools: %+v", allocation)
	}
	ch.BuildPoints = &BuildPointAllocation{Budget: 120, Resources: 5000, Magic: "Mundane"}
	before := ch.BuildPointSpent()
	ch.Attributes["Body"]++ // +2 attribute BP, -1 on the Body-linked skill.
	if after := ch.BuildPointSpent(); after != before+1 {
		t.Fatalf("live BP total changed by %d, want 1", after-before)
	}
}

func TestEveryCatalogSkillShowsItsLinkedAttribute(t *testing.T) {
	cat, err := LoadCatalogue()
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range cat.Entries {
		if item.Kind != "skills" {
			continue
		}
		skill := Rated{Name: item.Name, Category: item.Category, Rating: 1}
		if skill.Link() == "" {
			t.Errorf("catalog skill %q has no linked attribute", item.Name)
		}
	}

	ch := NewCharacter()
	ch.Attributes["Body"] = 3
	ch.Attributes["Willpower"] = 5
	ch.Attributes["Quickness"] = 4
	ch.Attributes["Intelligence"] = 6
	ch.Skills = []Rated{
		{Name: "Sorcery", Category: "Active", Rating: 4},
		{Name: "Pistols", Category: "Active", Rating: 3},
		{Name: "English", Category: "Language", Rating: 4},
		{Name: "History", Category: "Knowledge", Rating: 2},
		{Name: "Custom skill", Category: "Active", Rating: 1, LinkedAttribute: "Body"},
	}
	for i, want := range []string{"Willpower 5", "Quickness 4", "Intelligence 6", "Intelligence 6", "Body 3"} {
		if got := ch.SkillLinkDisplay(ch.Skills[i]); got != want {
			t.Errorf("%s linked stat = %q; want %q", ch.Skills[i].Name, got, want)
		}
	}
	if got := ch.SkillLinkDisplay(Rated{Name: "Unlisted skill", Category: "Active"}); got != "Set linked attribute" {
		t.Errorf("unknown custom skill displayed as %q", got)
	}
	var html bytes.Buffer
	if err := ch.ExportHTML(&html); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Linked attribute", "Willpower 5", "Quickness 4", "Intelligence 6"} {
		if !strings.Contains(html.String(), want) {
			t.Errorf("HTML sheet missing %q", want)
		}
	}
}

func TestBundledSkillCategoriesAndLinks(t *testing.T) {
	cat, err := LoadCatalogue()
	if err != nil {
		t.Fatal(err)
	}
	counts := map[string]int{}
	seen := map[string]bool{}
	for _, item := range cat.Entries {
		if item.Kind != "skills" {
			continue
		}
		counts[item.SkillClass()]++
		key := strings.ToLower(item.Name)
		if seen[key] {
			t.Errorf("duplicate bundled skill: %s", item.Name)
		}
		seen[key] = true
		if item.SkillClass() == "Active" && linkedAttributeName(item.Category) == "" {
			t.Errorf("invalid active skill link: %s (%s)", item.Name, item.Category)
		}
	}
	for category, want := range map[string]int{"Active": 139, "Knowledge": 227, "Language": 287} {
		if counts[category] != want {
			t.Errorf("%s skills = %d, want %d", category, counts[category], want)
		}
	}
}

func TestUnsupportedLegacySkillsAreCustomOnly(t *testing.T) {
	cat, err := LoadCatalogue()
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"AC:Mythos:Folklore", "Artisan", "Performance", "Forgery", "MA:Juijitsu", "MA:Kick Boxing"} {
		for _, item := range cat.Search(name, "skills", 50) {
			if item.Name == name {
				t.Fatalf("unsupported legacy skill in default catalog: %+v", item)
			}
		}
	}
	chainsaw := cat.Search("Chainsaw", "skills", 10)
	if len(chainsaw) != 1 || chainsaw[0].Name != "Chainsaw" || chainsaw[0].Category != "STR" || chainsaw[0].Fields["page_reference"] != "cc.114" {
		t.Fatalf("Cannon Companion skill missing: %+v", chainsaw)
	}
	for _, oldName := range []string{"Pole Arms:Staffs", "Unarmed Combat-SR3"} {
		if got := (Rated{Name: oldName}).Link(); got != "Strength" {
			t.Errorf("legacy saved skill %s link = %s", oldName, got)
		}
	}
	for _, old := range []struct{ name, class, link string }{
		{"AC:Mythos:Folklore", "Knowledge", "Intelligence"},
		{"Artisan", "Active", "Intelligence"},
		{"Performance", "Active", "Charisma"},
		{"Forgery", "Active", "Intelligence"},
		{"MA:Juijitsu", "Active", "Strength"},
		{"MA:Kick Boxing", "Active", "Strength"},
	} {
		skill := Rated{Name: old.name}
		if skill.Class() != old.class || skill.Link() != old.link {
			t.Errorf("legacy skill %s changed: %s/%s", old.name, skill.Class(), skill.Link())
		}
	}
	ch := NewCharacter()
	ch.Skills = []Rated{{Name: "AC:Mythos:Folklore", Category: "KNO", Rating: 2}}
	path := filepath.Join(t.TempDir(), "custom-mythos.json")
	if err := SaveJSON(path, ch); err != nil {
		t.Fatal(err)
	}
	saved, err := LoadJSON(path)
	if err != nil || len(saved.Skills) != 1 || saved.Skills[0].Name != "AC:Mythos:Folklore" || saved.Skills[0].Link() != "Intelligence" {
		t.Fatalf("saved custom skill changed: %+v; %v", saved, err)
	}
}

func TestSelectedInventoryAndCompleteExport(t *testing.T) {
	ch := NewCharacter()
	base := 3.5
	ch.LegacyEssence = &base
	cost := 100
	ch.Cyberware = []Possession{{Name: "First", EssenceCost: 1, UnitCost: &cost}, {Name: "Second", EssenceCost: .5, UnitCost: &cost}}
	if err := ch.ReplacePossession("Cyberware", 0, nil); err != nil {
		t.Fatal(err)
	}
	if ch.Cyberware[0].Name != "Second" || ch.Essence() != 4.5 {
		t.Fatal("wrong item removed or essence not restored")
	}
	ch.MagicGear = []Possession{{Name: "Focus test", Notes: "Focus notes <script>", Source: "Test source", UnitCost: &cost, Quantity: 3}}
	ch.Contacts = []Possession{{Name: "Contact test", Notes: "Contact details"}}
	ch.Karma = 17
	ch.Notes = "Character notes"
	ch.RealName = "Real identity"
	if ch.ResourceAllocation().Spent != 400 {
		t.Fatal("quantity not included in spending")
	}
	var out bytes.Buffer
	if err := ch.ExportHTML(&out); err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"Focus test", "Focus notes &lt;script&gt;", "Contact details", "Character notes", "Real identity", "Karma", "17"} {
		if !strings.Contains(out.String(), s) {
			t.Errorf("missing %q", s)
		}
	}
}

func TestMagicAndAugmentationBudgets(t *testing.T) {
	ch := NewCharacter()
	ch.BuildPoints = &BuildPointAllocation{Budget: 120, Resources: 90000, Magic: "Full Magician"}
	ch.SpellPointsPurchased = 2
	ch.SpellPointsSold = 5
	if ch.MagicAllocation().SpellBudget != 22 || ch.ResourceAllocation().Spent != 50000 {
		t.Fatal("spell purchase/sale accounting")
	}
	index := 1.0
	cost := 10000
	ch.Cyberware = []Possession{{Name: "Test", EssenceCost: .25, UnitCost: &cost, Grade: "Alpha"}}
	ch.Bioware = []Possession{{Name: "Test bio", BioIndex: &index, UnitCost: &cost}}
	if ch.Essence() != 5.8 || ch.Magic() != 5 || ch.ResourceAllocation().Spent != 80000 {
		t.Fatalf("augmentation calculation: Essence %v Magic %d resources %d", ch.Essence(), ch.Magic(), ch.ResourceAllocation().Spent)
	}
	edge, flaw := 2.0, -1.0
	ch.EdgesFlaws = []Possession{{Name: "E", PointCost: &edge}, {Name: "F", PointCost: &flaw}}
	total, _ := ch.buildPointTotal()
	// 12 attributes +30 magic +10 resources +1 net Edge/Flaw -1 sold spell points.
	if total != 52 {
		t.Fatalf("BP total %d", total)
	}
	ch.Bioware[0].BioIndex = nil
	if len(ch.AugmentationIssues()) == 0 {
		t.Fatal("missing bio index was silently accepted")
	}
}

func TestAdvancementKeepsSpecializationIndependent(t *testing.T) {
	ch := NewCharacter()
	ch.Career = true
	ch.Karma = 30
	ch.Attributes["Quickness"] = 4
	ch.Skills = []Rated{{Name: "Pistols", Rating: 3, Specialization: "Beretta"}}
	if err := ch.AdvanceSkill(0, false); err != nil {
		t.Fatal(err)
	}
	if ch.Karma != 24 || ch.Skills[0].Rating != 4 || ch.Skills[0].SpecializationRating() != 5 {
		t.Fatal("base advancement changed specialization or wrong cost")
	}
	if err := ch.AdvanceSkill(0, true); err != nil {
		t.Fatal(err)
	}
	if ch.Karma != 18 || ch.Skills[0].SpecializationRating() != 6 {
		t.Fatal("specialization cost")
	}
	ch.Attributes["Strength"] = 6
	if err := ch.AdvanceAttribute("Strength"); err == nil {
		t.Fatal("spent more karma than available")
	}
	ch.Karma = 21
	if err := ch.AdvanceAttribute("Strength"); err != nil {
		t.Fatal(err)
	}
	if ch.Karma != 0 || ch.Attributes["Strength"] != 7 {
		t.Fatal("attribute advancement above racial modified limit")
	}
}

func TestCareerSnapshotIsStable(t *testing.T) {
	ch := NewCharacter()
	ch.Karma = 20
	if err := ch.BeginCareer(); err != nil {
		t.Fatal(err)
	}
	snapshot := string(ch.CreationSnapshot)
	if err := ch.AdvanceAttribute("Body"); err != nil {
		t.Fatal(err)
	}
	if string(ch.CreationSnapshot) != snapshot {
		t.Fatal("advancement rewrote creation record")
	}
	if err := ch.BeginCareer(); err != nil {
		t.Fatal(err)
	}
	if string(ch.CreationSnapshot) != snapshot {
		t.Fatal("second begin career rewrote creation record")
	}
	path := filepath.Join(t.TempDir(), "career.json")
	if err := SaveJSON(path, ch); err != nil {
		t.Fatal(err)
	}
	saved, err := LoadJSON(path)
	if err != nil || !saved.Career || len(saved.Advancements) != 1 || string(saved.CreationSnapshot) == "" {
		t.Fatalf("career round trip: %v", err)
	}
}

func TestLearningMultipleSpecializations(t *testing.T) {
	ch := NewCharacter()
	ch.Career = true
	ch.Karma = 10
	ch.Attributes["Quickness"] = 6
	ch.Skills = []Rated{{Name: "Stealth", Rating: 5}}
	if err := ch.LearnOrAdvanceSpecialization(0, "Sneaking"); err != nil {
		t.Fatal(err)
	}
	if err := ch.LearnOrAdvanceSpecialization(0, "Awareness"); err != nil {
		t.Fatal(err)
	}
	if ch.Karma != 4 || ch.Skills[0].Rating != 5 || len(ch.Skills[0].AdditionalSpecializations) != 2 {
		t.Fatal("new specializations changed base or had incorrect costs")
	}
	if err := ch.LearnOrAdvanceSpecialization(0, "Sneaking"); err == nil {
		t.Fatal("accepted advancement without enough karma")
	}
}
