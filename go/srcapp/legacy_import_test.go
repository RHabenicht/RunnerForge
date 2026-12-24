package srcapp

import (
	"strings"
	"testing"
)

func TestLegacyPrioritySlotsAreReadFromSave(t *testing.T) {
	ch, err := ReadLegacy("testdata/archVehicleRigger.sr3")
	if err != nil {
		t.Fatal(err)
	}
	for category, rank := range map[string]string{"Resources": "A", "Skills": "B", "Attributes": "C", "Race": "D", "Magic": "E"} {
		if ch.Priority[category] != rank {
			t.Fatalf("%s priority = %q, want %s", category, ch.Priority[category], rank)
		}
	}
	if ch.BuildPoints != nil || len(ch.Vehicles) == 0 || ch.ResourceAllocation().Spent == 0 {
		t.Fatalf("priority import incomplete: %+v", ch)
	}
}

func TestLegacyPointBuildAndSavedPurchases(t *testing.T) {
	input := `[System]
Generator=Points
Finalize=False
[PointSys]
MaxPoints=140
MaxMoney=1000000
chkMagic=0
[Race]
RaceName=Elf
[General]
CharName=Example
[Attributes]
Body=3|0|0|0|3
Quickness=5|+1|0|0|6
Strength=4|0|0|0|4
Charisma=3|+2|0|0|5
Intelligence=7|0|0|0|7
Willpower=6|0|0|0|6
[Edges]
Edge0=Bonus_Attribute_Point(INT)~2~src.17
[Skills]
Skill0=Computer(INT)~[6]=6
Skill1=Gunnery(INT)/Remote~[5/7]=6
Skill2=English(LAN)~[4]=4
Skill3=__English(LAN)__(RW)~[2]=0
[Gear]
Gear0=Lined_Coat_~8|8|4|2|1|2/24hrs|700|.75|sr3.284|
Gear1=ActiveSoft_Gen._[4]_Stealth_~20|Active|4|48|6/4days|4800|1.25|sr3.296|
Gear2=[5]Great_Dragon_AT_Guided_Missile_~4|4|20D(AV)|-5/m|2D6|15|8/48hrs|1000|2|cc.28|
Gear3=[12.5]Gyrojet_Rockets_(Stand.)(10)_~5|8|(As_Weapon)|21.875|4/48hrs|80|2.5|cc.40|
[Cyberware]
Cyber0=Datajack(A)~0.16~2000~sr3.298~+1DJK
[Bioware]
Bio0=Cerebral_Booster[2]~0.80~110000~mm.072~c
[Vech]
Vech0=Land_Rover_Model_2046(Pickup)~24|3/3|100/7|4/0|2/1|-/0|18/700|2+2b|29000|2/48hrs|1||r3.166||SUV
Vech1=Rigger_Adaptation~23|2800|4/7days|2|Vehicle_Facility|40_hrs|1|10kg||r3.130||Special_Gear
Vech2=Sharpshooter_[2]~26|8000|6/14days|2||r3.99||Sharpshooter
`
	ch, err := ParseLegacy(input)
	if err != nil {
		t.Fatal(err)
	}
	if ch.BuildPoints == nil || ch.BuildPoints.Budget != 140 || ch.BuildPoints.Resources != 1000000 || ch.Attributes["Intelligence"] != 6 || ch.EffectiveAttribute("Intelligence") != 7 || ch.AttributeSpent() != 27 {
		t.Fatalf("build point attributes/edge: %+v", ch)
	}
	if len(ch.Skills) != 4 || ch.Skills[0].Name != "Computer" || ch.Skills[0].Link() != "Intelligence" || ch.Skills[1].Specialization != "Remote" || ch.Skills[1].SpecializationRating() != 7 || ch.Skills[3].Class() != "Literacy" || ch.SkillAllocation().Active != 12 {
		t.Fatalf("skill import: %+v, allocation %+v", ch.Skills, ch.SkillAllocation())
	}
	if len(ch.Gear) != 5 || len(ch.Vehicles) != 1 || len(ch.Bioware) != 1 || ch.Gear[2].Quantity != 5 || ch.Gear[3].UnitCost == nil || *ch.Gear[3].UnitCost != 1000 || ch.Vehicles[0].UnitCost == nil || *ch.Vehicles[0].UnitCost != 31800 {
		t.Fatalf("purchase import: gear %+v, vehicles %+v", ch.Gear, ch.Vehicles)
	}
	if got := ch.ResourceAllocation(); got.Spent != 163300 || len(got.Issues) != 0 {
		t.Fatalf("saved prices: %+v", got)
	}
	if review := strings.Join(ch.EquipmentAvailabilityReview(), "\n"); strings.Contains(review, "custom/legacy item: Lined Coat") || strings.Contains(review, "custom/legacy item: ActiveSoft") {
		t.Fatalf("known equipment misidentified: %s", review)
	}
}
