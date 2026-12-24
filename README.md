# RunnerForge

> All projects here are works in progress. Downloads are test builds; features, data, and interfaces may change as development continues. Feedback and bug reports are welcome.

Standalone Shadowrun Third Edition character generator for Windows 10/11. Version 0.2.51 is a development build, with remaining rules work listed in DEVELOPMENT_STATUS.txt. The [version history](docs/VERSION_HISTORY.md) explains the revision count from the original 0.2.0 installer.

## Downloads

The 0.2.51 links become active only after the Windows installer and release workflow pass.

- [Installer ZIP](https://github.com/RHabenicht/RunnerForge/releases/download/runnerforge-0.2.51/RunnerForge-0.2.51-installer.zip) — extract it and run `RunnerForge-Setup-0.2.51.exe` to install RunnerForge with desktop and Start menu shortcuts.
- [Standalone ZIP](https://github.com/RHabenicht/RunnerForge/releases/download/runnerforge-0.2.51/RunnerForge-0.2.51-standalone.zip) — extract it and run `RunnerForge.exe` without installing.
- [Source code ZIP](https://github.com/RHabenicht/RunnerForge/releases/download/runnerforge-0.2.51/RunnerForge-0.2.51-source.zip) — current source and build scripts.

This revision audits cyberlimbs against the SR3 core book and Man & Machine. Limb purchases automatically establish independent anatomical positions and equipment capacity; exact, unambiguous legacy pairs are restored. Synthetic modification pricing, installation limits, partial-limb reporting, and catalog fields are corrected. The 0.2.50 scalable layout and 0.2.49 adept changes remain intact. See [cyberlimb rules and verification](docs/RULES_AUDIT_0.2.51.md).

## RunnerForge (New Shadowrun 3 Character Generator) – Community Update

RunnerForge is a standalone redevelopment of the classic NSRCG character creation and management utility for Shadowrun Third Edition, maintained by **NightLife (RHabenicht)**. It is an independent Go-based application, not a claim of ownership of the original Visual Basic program or its data.

### What's new in RunnerForge

- Native Windows application and per-user installer, with desktop and Start menu shortcuts and preservation of user-created saves on uninstall.
- Six-second Windows startup splash using the embedded violet RunnerForge banner, with NightLife, Spoon and original NSRCG credits.
- Neon violet serpent application icon on the executable, main window, taskbar, shortcuts and installer.
- Priority and adjustable Build Point creation, standard metatypes, 14 Companion metavariants, and an optional external NightLife pack containing all 16 rebuilt races (see [race-pack documentation](race-packs/README.md)).
- Custom race editor, reusable/importable/exportable race definitions, attribute modifiers, editable point costs and editable Priority A–E race costs.
- Starting ghoul transformation and seven shapeshifter species with separate physical forms, recorded GM decisions and advancement.
- Active, Knowledge and Language skill accounting; specializations, literacy, optional Knowledge points, Spell Points and Edge/Flaw accounting.
- Cyberware grade price and Essence calculations, Bio Index and starting Magic calculations.
- Individual cyberlimb capacity, grade-dependent space and installed equipment assignments, with capacity and grade validation.
- Individual full-limb Strength and Quickness, averaged melee Strength and Quickness, paired-limb Body bonuses and coordination penalties, with natural creation/advancement attributes preserved.
- Editable possessions, equipment quantities and prices, contacts and prepaid lifestyles; unresolved prices are flagged.
- Career snapshots, karma accounting and stepwise skill, specialization and attribute advancement with purchase history.
- Legacy character import with retained source records, JSON saves and HTML/PDF character-sheet exports.
- Catalog filtering, book-checked Third Edition additions and errata corrections, source documentation and automated regression tests.
- Optional Cannon Companion martial arts with maneuver purchases, detailed Sprawl Survival Guide lifestyle pricing, and limited book-checked firearm and gasoline vehicle design worksheets.

### Licensing & copyright notice

Original RunnerForge code, scripts, original documentation and independently authored modifications owned by NightLife (RHabenicht) are made available under the [MIT License](LICENSE). The grant covers only material for which the project maintainer holds the necessary rights. It does not relicense legacy NSRCG material, third-party code, catalog records derived from third-party materials, artwork, trademarks or Shadowrun publications. Existing third-party license and attribution requirements remain in force.

The original NSRCG was developed by **McMackie**, building on earlier work by **Paolo Marcucci**, with contributions from numerous community members. Their rights and credits are retained. Original executables, Visual Basic components, base DAT files and other legacy material are not granted an MIT license by this project.

Attempts to establish communication concerning the legacy project were made but did not result in contact or a grant of permission. This is a record of the attempt, not authorization to redistribute or relicense legacy files. Material without established redistribution rights must not be included in public release packages. A release-content audit is required before distribution.

Shadowrun and its associated intellectual property remain the property of their respective rights holders. RunnerForge is an unofficial community tool, not a replacement for the published rulebooks, and is not affiliated with or endorsed by the rights holders.

The project also has a [SourceForge page](https://sourceforge.net/projects/runnerforge/). The [SourceForge files page](https://sourceforge.net/projects/runnerforge/files/) preserves older downloads; use the current ZIPs linked above for this build.

## Implant network configuration

Use Edit character… → Implant network to assign individual router ports, connect a limb device through its DNI, and configure smartlink subsystems. See [implant network rules and limits](docs/IMPLANT_NETWORK_2026-11-27.md).

- Equipment legality review and permit fee estimates, verified corrections to selected implant classifications, and optional paid DNI adaptation. See [rules and limitations](docs/EQUIPMENT_LEGALITY_DNI_2026-11-27.md).

## Cyberdeck loadout

Use **Edit character… → Cyberdeck loadout** to configure the selected deck, eight core stock hardware presets, persona ratings, utility memory and Detection Factor. The loadout synchronizes with Matrix initiative; purchases remain in the existing inventory. See [loadout rules and limits](docs/CYBERDECK_LOADOUT_2026-11-27.md).

## Character creation

- Priority and revised Companion Build Points, with an adjustable point budget.
- Standard metatypes and 14 Companion metavariants at their published costs.
- Custom races with editable names, Build Point costs, optional Priority A–E costs, six attribute modifiers and descriptive traits. Race definitions can be imported, exported and stored with a character. The editor preserves the current creation method for Priority-capable races; choosing Build Points only selects Build Point creation. See [custom race Priority costs](docs/CUSTOM_RACE_PRIORITY.md).
- Active skill costs based on linked natural attributes; Knowledge and Language allowances; creation specializations and derived read/write ratings.
- Reusable GM skill lists: add skills in **Skill lists…**, import/export JSON or CSV, and choose bundled skills, bundled plus custom skills, or only the custom list. Lists are saved for future characters; character skills retain their linked attributes. See [skill lists](docs/SKILL_LISTS.md).
- Optional extra Knowledge points, Spell Point purchases/sales, and Edge/Flaw point accounting.
- Cyberware grade price/Essence calculations and bioware's effect on starting Magic.
- Equipment quantity and price accounting. Unknown prices remain unresolved rather than counting as free.
- Editable contact purchases and prepaid lifestyles count toward resources. Set a contact's price to zero for an explicitly free contact; a blank price requires review. Lifestyles use price per paid period and quantity, or quantity 1 for a lump-sum purchase. Prices and free-contact eligibility require source/GM review; no automatic allowance is applied.

Choose **Edit character…** to edit a skill or possession. The group selector also opens character notes, karma, tradition and extra-point settings. Select **Character**, apply any edits, and choose **Begin career** to preserve a creation snapshot and enable karma advancement. Skills, specializations and attributes can then be raised one step at a time. New skills cost one karma at rating 1; additional specializations use the SR3 advancement costs. Each purchase records its cost.

The **Skill lists…** button manages skills shared across characters. Add a name, category and linked attribute (required for Active skills). Import a GM list from JSON or CSV and export the current list for another GM. On Character setup, **Browse skills…** opens the catalog with the skill filter, carrying over a typed search and rating. Search filters as you type; select a result to inspect its source, stats and linked attribute. Enter a rating from 1 to 6 before adding the selected skill. The quick-add field still accepts exact names from the active list. A skill needed for just one character can also be entered under **Edit character… → Skills**. For Area Knowledge, choose **Area Knowledge…** on the catalog page and type the place, such as Greater New Orleans or Bourbon Street. The quick-add field also accepts `Area Knowledge: <place>`; Seattle areas are no longer preset choices.

Starting ghouls: choose Build Points, build the ordinary character, then open **Edit character… → Ghoul creation**. Enter the actual third-stage Willpower (6) test successes (two extra dice, no Karma). The editor offers the explicit GM-approved two-point attribute alternative. Purchases remain stored before transformation; final attributes, racial limits, Essence, Magic and skill costs use the applicable rules. Starting cyberware is assumed installed after transformation and costs double Essence. Choices lock when beginning a career. Career-acquired infection, geasa and combat/condition effects are not automated.

Shapeshifters: open **Edit character… → Shapeshifter creation**, choose a species and buy its animal physical attributes separately. Main-window attributes are human-form purchases. Select the active form and movement there; both forms are saved and exported. Skill costs use human form. Resources are fixed at ¥5,000; cyberware and free starting contacts are disallowed. After career start, **Raise attribute** advances the active form only. Seals require an explicit GM interpretation of the conflicting printed tables. See [source decisions and implementation limits](docs/SPECIAL_CHARACTERS_2026-11-13.md).

Albinism: check **Albino (Companion)** on Character setup and select one required Flaw. The character receives +1 Willpower and +1 racial-modified Willpower limit; the sheet records the mild sunlight allergy and chosen Flaw. The required Flaw grants no Build Points. The choice is saved with the character, independently of race and shapeshifter form. Legacy `.sr3` imports preserve the Albino checkbox and ask you to select the required Flaw.

## Cyberlimb installation

Add the individual replacement limbs and accessories under **Cyberware**. Open **Edit character… → Implant installation**, give each supported single limb a unique host ID (for example `Left arm`), then select an accessory and enter that ID in **Installed in host ID**. Published ECU values are calculated automatically for verified catalog entries. Use a custom ECU only for entries whose values are not implemented, based on the applicable book or GM ruling. For arms and legs, enter the left/right anatomical position in the installation editor. A capacity and physical-augmentation report appears in the character summary and exported sheets. See [physical augmentation scope](docs/LIMB_ATTRIBUTES_2026-11-27.md). Paired entries must be separated before capacity is assigned. Verified installed accessories use their published installed Essence costs; additional full-limb enhancement types incur a 10% price surcharge. Unsupported entries retain their base charges and are flagged. See [implementation scope](docs/IMPLANT_CAPACITY_2026-11-27.md).

For cybereyes and cyberears, assign the replacement a host ID and assign each accessory to it. Use **Single cybereye?** for a single eye, retaining the ungraded full-pair price and Essence in the purchase editor. Mark individual accessory rows **Free Essence?** to select complete accessories within the host allowance. Unassigned accessories retain their ordinary charges. The summary and exported sheets show the allowance and validation. See [sensory and compound implant rules](docs/SENSORY_AND_COMPOUND_IMPLANTS_2026-11-27.md).

Starting equipment checks now flag known Availability above 8 and device ratings above 6, and report unknown or relative Availability for manual review. Selected anatomical and implant dependencies and torso-assisted enhancements are validated; see [implementation scope](docs/EQUIPMENT_ELIGIBILITY_2026-11-27.md).

## Files and Windows installation

JSON character files retain custom definitions and legacy import bytes. HTML and PDF sheets include all stored possession groups, notes, sources, karma and validation findings. PDF export generates the character sheet locally without Microsoft Edge. Character data stays on the computer.

Legacy contacts and lifestyles are available in **Edit character…** and on exported sheets. Imported lifestyles retain their saved total as one purchase, avoiding a second multiplication by prepaid months. Missing or invalid saved prices remain unresolved. Original records remain attached to each imported entry.

Development source is hosted on [SourceForge](https://sourceforge.net/p/runnerforge/code/), with preserved Windows downloads under [Files](https://sourceforge.net/projects/runnerforge/files/). Those backups predate the November 27 custom-race editor source update. The installer adds RunnerForge to the Start menu and creates a desktop shortcut by default. It finishes without opening the app automatically. User-created files are preserved by uninstall.

Historical CI tests used Windows Server 2022 to exercise native controls, PDF output, installer launch and uninstallation. Direct Windows 10/11 acceptance testing remains outstanding.

## Catalog and limits

The current development catalog loads 6,856 active entries, including the latest book-checked vehicles, magic supplies, spell-formula price templates, martial styles, and official errata entries. See the [integration scope](docs/BOOK_ONLY_INTEGRATION_2026-12-21.md) and [vehicle audit](docs/VEHICLE_CATALOG_AUDIT_2026-12-06.md) for source checks and remaining gaps. Source filtering alone does not establish that each record was verified against its book.

On the Catalog page, choose **Enter custom weapon…** or **Enter custom vehicle…** to record an item made in the shop. Enter its name, shop price, statistics and modifications manually, then check **Authorize custom weapon/vehicle shop import** before applying. The entry appears in Gear or Vehicles with its authorization and manual details on the character sheet. It does not change the published catalog.

Choose **Design firearm (CC)…** or **Design vehicle (R3R)…** for a printed Cannon Companion firearm frame or Rigger 3 Revised gasoline chassis. These worksheets quote supported book options and save the full design with the character after the same authorization checkbox. Choose **Book frames and options…** inside the designer for the supported names and limits. The existing manual-entry buttons remain available for other book designs.

Custom racial traits and many catalog modifiers are reference text. Remaining compound implant combinations, complete limb enhancement effects, augmentation stacking, advanced magic, otaku and full legacy-field fidelity still need implementation or verification. The application does not yet provide complete SR3 legality checking.

## Development

Build with Go using the version in go/go.mod. Python 3 is required for catalog tools. Inno Setup 6 builds the installer on Windows. From the source root, run `powershell -NoProfile -ExecutionPolicy Bypass -File installer/Build-RunnerForge.ps1` to test, build, compile the installer and write SHA-256 checksums locally without GitHub Actions. Use `-IsolatedInstallTest` only in a disposable Windows VM or fresh test account. This script is not yet verified on Windows.

When changing the icon or manifest, run `python tools/build_manifest_resource.py` to regenerate the checked-in Windows resource before building. `python tools/verify_manifest.py go/RunnerForge.exe` checks both embedded resources.

```sh
python -m unittest discover -s . -p 'test_*.py'
cd go
go test ./...
go vet ./...
go build -ldflags="-H windowsgui" -o RunnerForge.exe ./cmd/nsrcgii
```

From the repository root, recheck the existing catalog and quarantine while preserving IDs:

```sh
python build_catalog.py --catalog go/srcapp/catalog.json
```

Rules implemented in this checkpoint use SR3 pp. 54–59 and 244–245, revised Shadowrun Companion pp. 13–16 and 38–43, and Man & Machine pp. 44–45 and 78. See DEVELOPMENT_STATUS.txt for validation coverage and remaining work.

## Acknowledgments

Thanks to the maintainers of these projects for their work on Shadowrun Third Edition character tools.

- **finsterdexter/sr3data** provided a reference for understanding the original NSRCG data formats and catalog structure. [sr3data repository](https://github.com/finsterdexter/sr3data)
- **apampuch/PySRCG** provided an implementation reference for SR3 character creation and character data modeling. Calculations require verification against the primary sourcebooks. [PySRCG repository](https://github.com/apampuch/PySRCG)

The November 5, 2026 project audit recorded PySRCG as MIT-licensed and found no declared repository license for sr3data. The audit and integration notes document how these references informed development.

### Cyberlimb plating and natural-tissue purchases

Use **Edit character… → Implant installation** to assign armor to an identified host. On torso armor entries, choose front or back. Character sheets show local undamaged plating, averaged armor and supported synthetic concealability. Known natural-tissue implants receive replacement-dependent purchase discounts; supported cyberware receives the corresponding Essence adjustment. See [scope, rules and unresolved cases](docs/LIMB_ARMOR_NATURAL_TISSUE_2026-11-27.md).

### Protective and reflex augmentation

Protective implant bonuses and physical reflex augmentation now appear in the character summary and exported sheets. The program checks selected incompatible implants and adjusts bone-lacing, dermal and orthoskin protection for identified replacements. Natural attributes remain separate. See [implementation scope and rules references](docs/PROTECTIVE_REFLEX_AUGMENTATION_2026-11-27.md). Conflicting known systems produce validation findings; unidentified legacy modifiers remain provisional.

### Bioware quality and partial-limb enhancements

In **Edit character… → Bioware**, set Quality to Catalog (default), Basic,
Cultured or Used as applicable. Prices and Bio Index are entered before the
quality adjustment. Intrinsically cultured catalog entries are already
priced. Used implants and cultured starting implants require GM review.
The sheet reports Essence Index and validation flags excessive bioware.
Partial limb Strength upgrades of 1–3 points use the full-limb base price
with the appropriate host discount; their situational effects are not
included in whole-limb averages. See [implementation notes](docs/BIOWARE_QUALITY_PARTIAL_LIMBS_2026-11-27.md).

### Biological attributes and activation

Permanent muscle augmentation, muscle toner, suprathyroid gland and cerebral
booster benefits contribute to natural career attribute and linked-skill costs.
Purchased base ratings remain separate. For an installed adrenal pump, use
**Edit character… → Bioware** and set its active field to yes or no during career
mode. The character summary and exported sheets show permanent and temporary
biological effects, bioware burden, and advisory recurring lifestyle adjustments.
See [biological attribute rules and limitations](docs/BIOLOGICAL_ATTRIBUTES_2026-11-27.md).

### Initiative profiles

Open **Edit character… → Initiative profiles** to set a wired reflex activation level (requires the appropriate trigger) and optionally enter Matrix interface and deck statistics. Separate undamaged rigged, Matrix and astral projection profiles appear in the summary and exported sheets when applicable. The Matrix profile is manually configured; deck design and purchase validation are separate outstanding work. See [initiative profile rules and limitations](docs/INITIATIVE_PROFILES_2026-11-27.md).

### Standard cyberdeck utility sizing and purchase records

The Cyberdeck loadout editor accepts `auto` in the utility Mp field for verified core programs. The optional Record missing standard purchases setting records matching stock deck and utility entries at verified standard retail prices through the existing inventory accounting. See [utility sizing and purchases](docs/DECK_UTILITY_PURCHASES_2026-11-30.md) for scope and manual-price cases.

Custom external cyberdeck shop quotations are available from the Cyberdeck loadout editor. See [construction quote documentation](docs/CUSTOM_DECK_QUOTES_2026-11-30.md).

### Extended custom deck quotations

Additional wireless and maser connections, accessory costs and commissioned hardwiring are available in the quote editor. See [Deck interfaces and hardwiring](docs/DECK_INTERFACES_2026-11-30.md) for the backward-compatible extended input format and limitations.

### Native workspace redesign (December 3, 2026)

The desktop workspace separates **Character setup** and **Browse catalog**. On the catalog page, selecting an entry displays its stored stats and source above the character overview; the overview remains available while shopping. Use **Edit character…** for the detailed record editor. In Cyberdeck loadout, **Construction options…** opens a labeled configuration form; use **Apply** in the record editor to validate and save the draft. Existing character files and rules remain compatible. See [workspace design and acceptance limitations](docs/NATIVE_WORKSPACE_REDESIGN_2026-12-03.md).

## Modern native workspace

The December 3 visual update adds a dark header, flat rounded action buttons, white workspace cards, a character overview, and two-line Catalog entries. Native visual styles are embedded in the Windows x64 executable. See [design and acceptance checklist](docs/MODERN_NATIVE_THEME_2026-12-03.md). No character data or rule changes were introduced.
