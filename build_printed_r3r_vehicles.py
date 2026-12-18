#!/usr/bin/env python3
"""Build the source-backed vehicle supplement from the user's R3 Revised CSVs.

Only printed values from the CSVs enter the new records. The archived values
in the comparison sheets are used to identify discrepancies, never as input.
"""

import argparse
import csv
import json
from collections import defaultdict
from pathlib import Path


ROOT = Path(__file__).resolve().parent
SHEETS = ROOT / "data" / "printed_r3r"
OUTPUT = ROOT / "go" / "srcapp" / "printed_r3r_vehicles.json"
DRONES = {
    "acquisition": "SR3_R3R_drone_acquisition_audit_2026-12-08.csv",
    "performance": "SR3_R3R_drone_performance_audit_2026-12-12.csv",
    "additional": "SR3_R3R_drone_missing_table_fields_2026-12-12.csv",
    "features": "SR3_R3R_drone_factory_features_audit_2026-12-12.csv",
}
PERFORMANCE = {"Handling", "Speed/Accel", "Body/Armor", "Sig/Autonav", "Pilot/Sensor", "Cargo/Load"}
ADDITIONAL = {"Fuel", "Economy", "S/B", "L/T", "Chassis"}
OTHER_VEHICLES = {
    "fixed_wing": ("Vehicles / Aircraft / Fixed Wing", 15),
    "hovercraft": ("Vehicles / Hovercraft", 8),
    "rotorcraft": ("Vehicles / Aircraft / Rotorcraft", 18),
    "ships_subs": ("Vehicles / Watercraft / Ships and Submarines", 14),
    "vector_special": ("Vehicles / Aircraft / Vector and Special", 14),
}
OTHER_PERFORMANCE = PERFORMANCE | {"Seating", "Availability", "Street Index"}
OTHER_ADDITIONAL = ADDITIONAL | {"Entry"}


def read_csv(filename):
    with (SHEETS / filename).open(encoding="utf-8-sig", newline="") as f:
        return list(csv.DictReader(f))


def add_once(items, key, record, label):
    if key in items:
        raise ValueError(f"Duplicate {label} for {key}")
    items[key] = record


def drone_entries():
    acquisitions = {}
    for row in read_csv(DRONES["acquisition"]):
        add_once(acquisitions, row["archive_id"], row, "acquisition")
    if len(acquisitions) != 34:
        raise ValueError(f"Expected 34 printed drone acquisition rows; got {len(acquisitions)}")

    values = defaultdict(dict)
    for sheet, field_name, expected in (
        ("performance", "field", PERFORMANCE),
        ("additional", "source_field", ADDITIONAL),
    ):
        seen = defaultdict(set)
        for row in read_csv(DRONES[sheet]):
            key, field = row["archive_id"], row[field_name]
            if field not in expected or field in seen[key] or not row["printed_value"]:
                raise ValueError(f"Invalid {sheet} field for drone {key}: {field}")
            seen[key].add(field)
            values[key][field] = row["printed_value"]
            if (key not in acquisitions or
                    row["archive_name"] != acquisitions[key]["archive_name"] or
                    row["r3_revised_printed_page"] != acquisitions[key]["r3_revised_printed_page"]):
                raise ValueError(f"{sheet} identity/page mismatch for drone {key}")
        if set(seen) != set(acquisitions) or any(fields != expected for fields in seen.values()):
            raise ValueError(f"{sheet} does not cover every printed drone field")

    features = {}
    for row in read_csv(DRONES["features"]):
        key = row["archive_id"]
        if (key not in acquisitions or
                row["archive_name"] != acquisitions[key]["archive_name"] or
                row["r3_revised_printed_page"] != acquisitions[key]["r3_revised_printed_page"] or
                not row["printed_factory_features"]):
            raise ValueError(f"Factory feature identity/page mismatch for drone {key}")
        add_once(features, key, row["printed_factory_features"], "factory features")
    if set(features) != set(acquisitions):
        raise ValueError("Factory feature sheet does not cover every drone")

    result = []
    for key in sorted(acquisitions, key=int):
        row = acquisitions[key]
        for field in ("printed_cost_nuyen", "printed_availability", "printed_street_index"):
            if not row[field]:
                raise ValueError(f"Drone {key} has no printed {field}")
        if not row["printed_cost_nuyen"].isdigit():
            raise ValueError(f"Drone {key} has a nonnumeric printed cost")
        fields = {
            **values[key],
            "$Cost": row["printed_cost_nuyen"],
            "Availability": row["printed_availability"],
            "Street Index": row["printed_street_index"],
            "Book.Page": f'r3r.{row["r3_revised_printed_page"]}',
            "Other Features": features[key],
        }
        result.append({
            "id": int(key),
            "name": row["archive_name"],
            "kind": "vehicles",
            "group": "Vehicles",
            "category": "Vehicles / Drones",
            "fields": fields,
            "sources": ["r3r"],
            "origin": "Printed Rigger 3 Revised drone CSVs (acquisition, performance, missing fields, factory features)",
        })
    return result


def other_vehicle_entries():
    prices = {}
    for row in read_csv("SR3_R3R_other_vehicle_price_page_audit_2026-12-07.csv"):
        # The blank ID is the separate passenger hovercraft model below.
        if row["archive_id"]:
            add_once(prices, row["archive_id"], row, "printed vehicle price")
    if len(prices) != 69:
        raise ValueError("Expected 69 priced aircraft, hovercraft and watercraft")

    result = []
    for family, (category, expected_count) in OTHER_VEHICLES.items():
        prefix = f"SR3_R3R_{family}_"
        base = {}
        for row in read_csv(prefix + "table_audit_2026-12-12.csv"):
            key, field = row["archive_id"], row["field"]
            if field not in OTHER_PERFORMANCE or field in base.get(key, {}).get("fields", {}):
                raise ValueError(f"Duplicate or unexpected printed field {field} for {key}")
            if key not in base:
                base[key] = {"name": row["archive_name"], "page": row["printed_page"], "fields": {}}
            if row["archive_name"] != base[key]["name"] or row["printed_page"] != base[key]["page"] or not row["printed_value"]:
                raise ValueError(f"Printed {family} model/page/field mismatch for {key}")
            base[key]["fields"][field] = row["printed_value"]
        if len(base) != expected_count or any(set(record["fields"]) != OTHER_PERFORMANCE for record in base.values()):
            raise ValueError(f"Printed {family} table does not cover every model and field")

        for row in read_csv(prefix + "unmodeled_fields_2026-12-12.csv"):
            key, field = row["archive_id"], row["source_field"]
            if (key not in base or field not in OTHER_ADDITIONAL or field in base[key]["fields"] or
                    row["archive_name"] != base[key]["name"] or row["printed_page"] != base[key]["page"] or
                    not row["printed_value"]):
                raise ValueError(f"Printed {family} additional field mismatch for {key}: {field}")
            base[key]["fields"][field] = row["printed_value"]
        if any(set(record["fields"]) != OTHER_PERFORMANCE | OTHER_ADDITIONAL for record in base.values()):
            raise ValueError(f"Printed {family} additional fields are incomplete")

        feature_key = "printed_other_features" if family in {"fixed_wing", "hovercraft"} else "printed_feature_summary"
        feature_rows = read_csv(prefix + "factory_features_2026-12-12.csv")
        if len(feature_rows) != expected_count:
            raise ValueError(f"Printed {family} feature rows are incomplete")
        seen_features = set()
        for row in feature_rows:
            key = row["archive_id"]
            if (key not in base or key in seen_features or
                    row["archive_name"] != base[key]["name"] or row["printed_page"] != base[key]["page"]):
                raise ValueError(f"Printed {family} features mismatch for {key}")
            seen_features.add(key)
            if row[feature_key]:
                base[key]["fields"]["Other Features"] = row[feature_key]

        for key in sorted(base, key=int):
            source = base[key]
            price = prices.get(key)
            if (price is None or price["vehicle_name"] != source["name"] or
                    price["rigger_3_revised_printed_page"] != source["page"] or
                    not price["printed_cost_nuyen"].isdigit()):
                raise ValueError(f"Printed {family} price mismatch for {key}")
            fields = source["fields"]
            fields["$Cost"] = price["printed_cost_nuyen"]
            fields["Book.Page"] = "r3r." + source["page"]
            result.append({
                "id": int(key), "name": source["name"], "kind": "vehicles",
                "group": "Vehicles", "category": category, "fields": fields,
                "sources": ["r3r"],
                "origin": f"Printed Rigger 3 Revised {family} CSVs (table, missing fields, factory features, prices)",
            })
    if {x["id"] for x in result} != {int(x) for x in prices}:
        raise ValueError("Some priced vehicles are absent from the printed vehicle tables")
    return result


def hovercraft_entry():
    rows = read_csv("SR3_R3R_hovercraft_missing_variant_2026-12-12.csv")
    if len(rows) != 1 or rows[0]["name"] != "Chrysler-Nissan G12A (passenger)":
        raise ValueError("Expected the one independently transcribed G12A passenger model")
    row = rows[0]
    fields = {
        "Handling": row["Handling"],
        "Speed/Accel": f'{row["Speed"]}/{row["Acceleration"]}',
        "Body/Armor": f'{row["Body"]}/{row["Armor"]}',
        "Sig/Autonav": f'{row["Signature"]}/{row["Autonav"]}',
        "Pilot/Sensor": f'{row["Pilot"]}/{row["Sensor"]}',
        "Cargo/Load": f'{row["Cargo"]}/{row["Load"]}',
        "Seating": row["Seating"],
        "Entry": row["Entry"],
        "Fuel": row["Fuel"],
        "Economy": row["Economy"],
        "S/B": row["S/B"],
        "L/T": row["L/T"],
        "Chassis": row["Chassis"],
        "Street Index": row["Street Index"],
        "Availability": row["Availability"],
        "$Cost": row["Cost"],
        "Book.Page": f'r3r.{row["printed_page"]}',
    }
    if any(not value for value in fields.values()) or not row["Cost"].isdigit():
        raise ValueError("G12A passenger vehicle is missing a printed field")
    return {
        "id": 100015, "name": row["name"], "kind": "vehicles",
        "group": "Vehicles", "category": "Vehicles / Hovercraft",
        "fields": fields, "sources": ["r3r"],
        "origin": "SR3_R3R_hovercraft_missing_variant_2026-12-12.csv",
    }


def build():
    entries = drone_entries() + other_vehicle_entries() + [hovercraft_entry()]
    live = json.loads((ROOT / "go/srcapp/catalog.json").read_text(encoding="utf-8"))
    curated = json.loads((ROOT / "go/srcapp/equipment_supplement.json").read_text(encoding="utf-8"))
    occupied = {x["id"] for x in live["entries"] + curated["entries"]}
    if occupied.intersection(x["id"] for x in entries):
        raise ValueError("A printed CSV vehicle would overwrite an existing catalog entry")
    return {"books": [{"name": "Rigger 3 Revised", "code": "r3r", "allowed": True}], "entries": entries}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--check", action="store_true", help="Check that generated JSON matches the CSV sheets")
    args = parser.parse_args()
    rendered = json.dumps(build(), ensure_ascii=False, indent=2) + "\n"
    if args.check:
        if not OUTPUT.exists() or OUTPUT.read_text(encoding="utf-8") != rendered:
            parser.error("printed vehicle JSON differs from the user-authored CSV sheets")
    else:
        OUTPUT.write_text(rendered, encoding="utf-8")
    print("104 source-backed Rigger 3 Revised vehicles checked")


if __name__ == "__main__":
    main()
