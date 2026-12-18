# RunnerForge SR3 catalog migration

The spreadsheet section contains 48 CSVs as of December 14, 2026: 41 Rigger 3 Revised audits, four Man & Machine audits, one Magic in the Shadows audit, one multi-book finding sheet, and one vehicle handoff delta. These are real, book-based tables. They are not yet a complete replacement catalog for every Shadowrun Third Edition book.

## Local source-backed entries

The two builders read 24 of those CSVs in `data/printed_r3r/` and emit JSON embedded by the app. They use the **printed** columns for numbers and prices; archived comparison values are never copied into new fields. Existing catalog IDs remain stable for character saves.

| File | New entries | Source |
| --- | ---: | --- |
| `go/srcapp/printed_r3r_vehicles.json` | 104 | 34 drones, 69 aircraft/hovercraft/watercraft, G12A passenger hovercraft |
| `go/srcapp/printed_r3r_gear.json` | 50 | 27 munitions, 13 vehicle weapons, 10 fixed-price accessories |

Several audit rows report archive discrepancies. The new records use the printed values, including the Medium Naval Gun SS/11MN, Ferret RPD-VI availability and Street Index, and MF Akihito supercarrier's ¥9,000,000,000 price. The formula-priced Transponder Library Chip and infrared smoke modifier are held for a price/formula UI. Names from columns labeled `archive_name` or `archived_name` still require cross-checking against the printed model titles. Missing descriptive and optional factory rules are not implied by the table fields.

The embedded catalog has **6,689** entries at this stage: 6,496 in the legacy DAT-derived catalog, 38 in its earlier supplement (24 still show DAT origins), the 154 new CSV-backed entries above, and one printed Cannon Companion skill (Chainsaw, p. 114). Six legacy skill rows are quarantined as custom-only or duplicate spellings: `AC:Mythos:Folklore`, `Artisan`, `Performance`, `Forgery`, `MA:Juijitsu` and `MA:Kick Boxing`. All 16 old `AK:` area presets are also excluded from the selector; an Area Knowledge skill is now entered with a chosen place. Printed names `Pole Arms/Staffs` and `Unarmed Combat` replace two importer labels without changing their catalog IDs. Existing character files can retain the old names and custom skills. The new tables therefore **do not yet supersede all DAT content**. Books besides Rigger 3 Revised, especially Shadowrun 3rd Edition core, Cannon Companion, Shadowrun Companion, Magic in the Shadows, Man & Machine, Matrix, SOTA 2063/2064, Target: Wastelands, Sprawl Survival Guide, Mr. Johnson's Little Black Book, Shadows of Latin America, Loose Alliances, Shadows of Europe, Shadows of North America, and Target: Awakened Lands still need complete catalog coverage and printed-source validation.

The current default skill catalog has **653** entries: 139 Active, 227 Knowledge and 287 Language. Every entry has a category and linked attribute, and duplicate names were checked. **383** still carry `sr3.XXX` placeholder citations, principally open-ended Knowledge and Language examples and Build/Repair rows. This check establishes application links and category counts; it does not certify each legacy skill name as a printed SR3 entry. GMs can create, import, export and use a replacement skill list independently of the bundled data (see `docs/SKILL_LISTS.md`).

Regenerate and compare without changing generated files:

```sh
python3 build_printed_r3r_vehicles.py --check
python3 build_printed_r3r_gear.py --check
```

No GitHub or SourceForge push is authorized until the requested gear verification is complete. This is a local development checkpoint, not an installer release.
