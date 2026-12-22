"""Transcribe checked SR3 tables into a separate, reproducible catalog supplement.

Source pages: Rigger 3 Revised pp.160–163; Magic in the Shadows p.170.
Only the printed Third Edition tables supply the values below.
"""

import json
from pathlib import Path


entries = []


def boat(name, page, hand, speed, accel, body, armor, sig, auto, sensor,
         cargo, load, seating, fuel, economy, chassis, si, avail, cost,
         entry="—", features=""):
    fields = {
        "Handling": hand, "Speed/Accel": f"{speed}/{accel}",
        "Body/Armor": f"{body}/{armor}", "Sig/Autonav": f"{sig}/{auto}",
        "Pilot/Sensor": f"—/{sensor}", "Cargo/Load": f"{cargo}/{load}",
        "Seating": seating, "Entry Points": entry, "Fuel": fuel,
        "Economy": economy, "Chassis": chassis, "$Cost": str(cost),
        "Street Index": str(si), "Availability": avail,
        "Book.Page": f"r3r.{page}",
    }
    if features:
        fields["Other Features"] = features
    entries.append({"id": 100300 + len(entries), "name": name,
                    "kind": "vehicles", "group": "Vehicles",
                    "category": "Vehicles / Boats", "fields": fields,
                    "sources": ["r3r"],
                    "origin": f"Rigger 3 Revised p.{page}; checked against printed vehicle table"})


boat("Aztechnology Nightrunner (methane)", 160, "3", "75", "8", 3, 0, "4/4", 3, "0/0", 14, 250, "2", "M (250 b)", "1 km/bar", "Skiff", 1, "2/48hrs", 30000)
boat("Aztechnology Nightrunner (electric)", 160, "3", "45", "5", 3, 0, "5/5", 3, "0/0", 14, 250, "2", "E (400 PF)", "0.6 km/PF", "Skiff", 1, "3/72hrs", 45625)
boat("Surfstar Marine Seacop", 161, "3", "90", "7", 3, 1, "3/3", 2, "0/0", 10, 45, "1 + 2 bucket", "G (100 l)", "7 km/l", "Skiff", 2, "15/15days", 170000, features="Electronics port with Rating 4 radio (1.2 CF); external fixed firmpoint (1 CF ammo bin); spotlight")
boat("Colorado Craft Cigarette Hydrofoil", 161, "4 (5)", "75 (105)", "10 (15)", 3, 0, "3 (1)", 2, "0", 8, 240, "2", "G (100 l)", "3 km/l", "Speedboat", 1, "2/48hrs", 35000, features="Parenthesized handling, speed, acceleration and signature apply with hydrofoil engaged")
boat("Aztechnology Tiburón Patrol Boat", 161, "3", "90", "5", 5, 4, "3/3", 3, "7/0", 20, 505, "2 + 1 bucket", "D (500 l)", "2 km/l", "Cruiser", 2, "—", 650000, features="Two mini-turrets (1 CF ammo bin each); Improved Signature 1 (factored in)")
boat("Aztechnology Tiburón Patrol Boat (combat)", 161, "3", "90", "5", 5, 4, "3/3", 3, "7/0", 18, 475, "2 + 1 bucket", "D (500 l)", "2 km/l", "Cruiser", 3, "—", 2670000, features="Three micro-turrets (1 CF ammo bin each); one mini-turret (1 CF ammo bin); Improved Signature 3 (factored in)")
boat("Biohm & Voss River Commander", 161, "4", "75", "4", 5, 9, "1/1", 3, "1/0", 55, 800, "2 + 1 bucket", "D (500 l)", "2 km/l", "Cruiser", 2, "19/19days", 260000, features="Three micro-turrets (1 CF ammo bin each); mini-turret (1 CF ammo bin)")
boat("GMC Riverine", 162, "3", "90", "5", 5, 6, "2/2", 2, "1/0", 16, 175, "2 + 5 bucket", "D (200 l)", "2 km/l", "Cruiser", 1, "5/5days", 100000, entry="2 doors", features="Partial Basic Living Amenities; folding bench seats; ring mount")
boat("GMC Riverine (security)", 162, "3", "90", "5", 5, 6, "1/1", 2, "1/0", 51, 1355, "2 + 2 bucket", "D (200 l)", "2 km/l", "Cruiser", 3, "18/18days", 150000, entry="2 doors", features="Partial Basic Living Amenities; folding bench seats; micro-turret and mini-turret (1 CF ammo bin each)")
boat("GMC Riverine (police)", 162, "3", "90", "5", 5, 6, "2/2", 2, "1/0", 55, 1345, "2 + 2 bucket", "D (200 l)", "2 km/l", "Cruiser", 2, "13/13days", 125000, entry="2 doors", features="Partial Basic Living Amenities; folding bench seats; external fixed hardpoint (1 CF ammo bin); ring mount")
boat("Zemlya-Poltava Swordsman", 162, "4", "75", "5", 5, 0, "3/3", 2, "1/0", 30, 300, "2 + 3 bucket", "G (200 l)", "4 km/l", "Cruiser", 1, "2/48hrs", 29000, features="Folding bench seats")
boat("Zemlya-Poltava Swordsman (AME)", 162, "4", "30", "3", 5, 0, "5/5", 2, "1/0", 30, 300, "2 + 3 bucket", "EC (200 PF)", "1 km/PF", "Cruiser", 1, "3/72hrs", 58375, features="Folding bench seats; electric drive")
boat("Zemlya-Poltava Swordsman (P.O.)", 162, "4", "90", "6", 5, 0, "3/3", 2, "1/0", 30, 300, "2 + 3 bucket", "G (200 l)", "4 km/l", "Cruiser", 1, "2/48hrs", 37000, features="Folding bench seats; Poseidon motor")
boat("Suzuki Watersport (gasoline)", 162, "2", "45", "7", 2, 0, "3/3", 0, "1", 4, 38, "1", "G (20 l)", "7 km/l", "Scooter", 1, "2/24hrs", 10000)
boat("Suzuki Watersport (electric)", 162, "2", "30", "4", 2, 0, "5/5", 0, "1", 1, 37, "1", "E (180 PF)", "0.5 km/PF", "Scooter", 1, "2/24hrs", 11000)
boat("Harland & Wolff Classique", 163, "5", "45", "4", 8, 0, "2/2", 2, "1/0", "120 [210 PS]", 2500, "2", "D (500 l)", "2 km/l", "Yacht", 2, "15/15days", 207500, entry="2", features="10 high living amenities; 10-person life raft; cabin space for 12 passengers")
boat("Marine Technologies Dolphin II", 163, "3", "45", "4", 8, 0, "2/2", 4, "1/0", "9 [210 PS]", 1200, "1", "D (200 l)", "3 km/l", "Yacht", 2, "11/11days", 125000, entry="2", features="6 improved living amenities; 10-person life raft; partly covered bridge seats five")


def supply(name, price, availability, si, legal="Legal", unit="", rating=0,
           category="Magic gear / Security", note="", entry_id=None):
    fields = {"$Cost": str(price), "Availability": availability,
              "Street Index": str(si), "Book.Page": "mits.170"}
    if legal is not None:
        fields["Legal"] = legal
    if unit:
        fields["Unit"] = unit
    if rating:
        fields["Rating"] = str(rating)
    if note:
        fields["Notes"] = note
    entries.append({"id": entry_id if entry_id is not None else 100300 + len(entries), "name": name,
                    "kind": "magic_gear", "group": "Magic gear",
                    "category": "Magic gear / Sorcery supplies" if name.startswith("Ritual") else category,
                    "fields": fields, "sources": ["mits"],
                    "origin": "Magic in the Shadows p.170; checked against printed equipment table"})


for spell_type, multiplier in (("Combat", 1000), ("Detection", 100),
                               ("Healing", 500), ("Illusion", 100),
                               ("Manipulation", 1000)):
    for force in range(1, 11):
        supply(f"Ritual Sorcery Materials ({spell_type}, Force {force})",
               multiplier * force, "3/24hrs", 1,
               "8P–T" if spell_type == "Combat" else "Legal", "one ritual's materials", force)

supply("Biofiber Nutrient Solution (per m²)", 5, "6/1wk", 1, unit="m²")
supply("FAB Strain-I (50 m³ aerosol)", 5000, "6/1wk", 2, "9P–U", "50 m³ aerosol")
supply("FAB Strain-I (500 m³ aerosol)", 45000, "8/2wks", 2, "8P–U", "500 m³ aerosol")
for force in range(1, 11):
    supply(f"FAB Strain-II (aerosol, Force {force}, per m³)", 5 * force,
           f"{force}/2wks", 2, "8P–U", "m³", force)
    supply(f"FAB Strain-II (encased nutrient colony, Force {force}, per m³)",
           10 * force, f"{2 * force}/2wks", 2, "8P–U", "m³", force)
    supply(f"Guardian Vines (Force {force}, per m²)", 100 * force,
           f"{2 * force}/1mo", 5, "8P–Z", "m²", force)

for i, (drain, multiplier, time) in enumerate((("Light", 50, "24hrs"),
                                                ("Moderate", 100, "48hrs"),
                                                ("Serious", 500, "72hrs"),
                                                ("Deadly", 1000, "7days"))):
    for force in range(1, 11):
        supply(f"Spell Formula ({drain} Drain, Force {force})", multiplier * force,
               f"{force}/{time}", 2, None, "one spell formula", force,
               "Magic gear / Spell formulas",
               "Choose the specific spell; formula legality depends on spell type and Force (MITS p.170). Variable Drain uses Deadly.",
               entry_id=100500 + 10*i + force - 1)

output = Path(__file__).resolve().parents[1] / "go/srcapp/verified_r3r_mits_gear.json"
output.write_text(json.dumps({"books": [], "entries": entries}, indent=2, ensure_ascii=False) + "\n", encoding="utf-8")
print(f"Wrote {len(entries)} SR3 source-checked records to {output}")
