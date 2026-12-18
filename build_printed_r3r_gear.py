#!/usr/bin/env python3
"""Build missing Rigger 3 Revised gear from printed-value CSVs."""

import argparse
import csv
import json
from pathlib import Path

ROOT = Path(__file__).resolve().parent
SOURCE = ROOT / "data/printed_r3r/SR3_R3R_missing_munitions_2026-12-07.csv"
WEAPONS = ROOT / "data/printed_r3r/SR3_R3R_vehicle_weapon_field_audit_2026-12-07.csv"
TOYS = ROOT / "data/printed_r3r/SR3_R3R_other_toys_field_audit_2026-12-07.csv"
OUTPUT = ROOT / "go/srcapp/printed_r3r_gear.json"


def read_csv(path):
    with path.open(encoding="utf-8-sig", newline="") as f:
        return list(csv.DictReader(f))


def build():
    rows = read_csv(SOURCE)
    if len(rows) != 27 or any(row["named_catalog_check"] != "no named row found" for row in rows):
        raise ValueError("Expected 27 missing, distinct published munitions")
    entries = []
    names = set()
    for n, row in enumerate(rows, 100016):
        category = row["munition_category"]
        name = f'{category} — {row["printed_name"]}'
        if name in names or not row["printed_cost_nuyen"].isdigit():
            raise ValueError(f"Invalid or duplicated printed munition {name}")
        names.add(name)
        fields = {
            "$Cost": row["printed_cost_nuyen"],
            "Availability": row["printed_availability"],
            "Street Index": row["printed_street_index"],
            "Legal": row["printed_legality"],
            "Damage": row["printed_damage"],
            "Weight": row["printed_weight_kg"],
            "Book.Page": "r3r." + row["rigger_3_revised_printed_page"],
            "Notes": row["source_detail_and_import_note"],
        }
        if any(not value for value in fields.values()):
            raise ValueError(f"Missing printed munition field for {name}")
        entries.append({
            "id": n, "name": name, "kind": "gear", "group": "Munitions",
            "category": f"Vehicle Gear / Munitions / {category}",
            "fields": fields, "sources": ["r3r"],
            "origin": SOURCE.name,
        })

    weapons = read_csv(WEAPONS)
    if len(weapons) != 13:
        raise ValueError("Expected 13 missing, source-backed vehicle weapons")
    for row in weapons:
        fields = {
            "Ammo": row["printed_ammunition"], "Mode": row["printed_mode"],
            "Damage": row["printed_damage"], "Weight": row["printed_weight_kg"],
            "Availability": row["printed_availability"], "$Cost": row["printed_cost_nuyen"],
            "Street Index": row["printed_street_index"], "Legal": row["printed_legality"],
            "Book.Page": "r3r." + row["rigger_3_revised_printed_page"],
            "Published Table Name": row["printed_short_name"],
        }
        if (any(not value for value in fields.values()) or
                not row["printed_cost_nuyen"].isdigit() or
                row["archived_name"] in names):
            raise ValueError(f'Incomplete or duplicated vehicle weapon {row["archived_name"]}')
        names.add(row["archived_name"])
        entries.append({
            "id": int(row["archive_id"]), "name": row["archived_name"],
            "kind": "gear", "group": "Vehicle Weapon",
            "category": "Vehicle Gear / Vehicle weapons / Standard Weapons",
            "fields": fields, "sources": ["r3r"], "origin": WEAPONS.name,
        })

    toys = read_csv(TOYS)
    if len(toys) != 12:
        raise ValueError("Expected 12 printed accessory/variant audit rows")
    next_id = 100043
    for row in toys:
        # These are formula rules, not one fixed-price item. Pricing needs a
        # separate rating/MP input before they can be sold as shop products.
        if row["catalog_status"] == "formula_not_modeled" or not row["published_cost_nuyen"].split()[0].isdigit():
            continue
        name = row["printed_item_or_derived_variant"]
        if name in names:
            raise ValueError(f"Duplicate accessory: {name}")
        names.add(name)
        fixed_price = row["published_cost_nuyen"].split()[0]
        fields = {
            "Weight": row["published_weight_kg"].split()[0],
            "Availability": row["published_availability"].removesuffix(" derived"),
            "$Cost": fixed_price,
            "Street Index": row["published_street_index"],
            "Legal": row["published_legality"],
            "Book.Page": "r3r." + row["rigger_3_revised_printed_page"],
            "Notes": row["verification_note"],
        }
        if any(not value for value in fields.values()):
            raise ValueError(f"Incomplete accessory: {name}")
        item_id = int(row["archive_id"]) if row["archive_id"] else next_id
        if not row["archive_id"]:
            next_id += 1
        entries.append({
            "id": item_id, "name": name, "kind": "gear", "group": "Vehicle Accessory",
            "category": "Vehicle Gear / Accessories / Other",
            "fields": fields, "sources": ["r3r"], "origin": TOYS.name,
        })

    if len(entries) != 50 or len({x["id"] for x in entries}) != 50:
        raise ValueError("Expected 27 munitions, 13 weapons, and 10 fixed-price accessories")

    existing = json.loads((ROOT / "go/srcapp/catalog.json").read_text(encoding="utf-8"))
    supplement = json.loads((ROOT / "go/srcapp/equipment_supplement.json").read_text(encoding="utf-8"))
    vehicles = json.loads((ROOT / "go/srcapp/printed_r3r_vehicles.json").read_text(encoding="utf-8"))
    reserved = {e["id"] for collection in (existing, supplement, vehicles) for e in collection["entries"]}
    if any(e["id"] in reserved for e in entries):
        raise ValueError("A printed gear ID collides with an existing item")
    return {"books": [{"name": "Rigger 3 Revised", "code": "r3r", "allowed": True}], "entries": entries}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--check", action="store_true", help="Verify output matches the printed CSV")
    args = parser.parse_args()
    rendered = json.dumps(build(), ensure_ascii=False, indent=2) + "\n"
    if args.check:
        if not OUTPUT.exists() or OUTPUT.read_text(encoding="utf-8") != rendered:
            parser.error("printed gear JSON differs from the source CSVs")
    else:
        OUTPUT.write_text(rendered, encoding="utf-8")
    print("50 source-backed Rigger 3 Revised gear entries checked")


if __name__ == "__main__":
    main()
