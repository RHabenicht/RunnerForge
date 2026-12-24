# RunnerForge version history

The first versioned Inno Setup source in the repository is commit `1dc7289`
(November 11, 2026). Its `AppVersion` and installer filename both say **0.2.0**.
The December 3 work-chat transfer also calls the active development version
0.2.0. Subsequent test builds and four GitHub release tags kept that number,
adding dates or descriptive suffixes instead of recording source revisions.

**0.2.43** was the first corrected version label. The 43 is a count of
verifiable, distinct application/installer source checkpoints after that first
0.2.0 installer, including test and data changes. Packaging-only reruns and
README-only changes are excluded. Previous releases remain under their original
names; versions 0.2.1 through 0.2.42 were not separately published as such.

| Evidence after 0.2.0 | Count | Included checkpoints |
| --- | ---: | --- |
| Repository changes through November 22 | 11 | `5259a62`, `26c564e`, `979cc3f`, `84fce9f`, `f343592`, `2d38a8e`, `54e4dc2`, `0295ff3`, `95460ac`, `dbdfe5a`, `943ad2c` |
| Distinct archived source snapshots from the earlier work chat | 20 | Listed below; 21 archived source ZIPs contained 20 distinct Go source/data states |
| December 3 modern native source ZIP | 1 | `RunnerForge-modern-native-source.zip` from the work-chat transfer |
| Repository integration of that work | 1 | `31405b0` (also changed Bonus Attribute Point and PDF export) |
| Later repository application, installer, and test changes | 10 | `aeb9c63`, `b5b5942`, `bca5ba5`, `0776df2`, `ecb9540`, `639b389`, `f878a3e`, `516e297`, `658375f`, and the book-checked PySRCG review update |
| **Historical total through 0.2.43** | **43** | **First corrected version 0.2.43** |

**0.2.44** is the next source revision: printed SR3 gear and errata additions,
optional martial arts, detailed lifestyle pricing, and limited firearm and
vehicle design worksheets. The last number now advances by one per verifiable
source revision rather than recounting older unnumbered builds.

**0.2.45** corrects NSRCG `.sr3` imports: Priority and Build Point creation,
Bonus Attribute Point Edges, skill links and specializations, saved equipment
prices and stack counts, bioware, and vehicles with attached modifications.
Repeated availability notices are condensed; unresolved catalog matches and
real validation issues remain visible. The owner's 140 BP Elf Rigger save
reconstructs to 140 BP and ¥1,000,000 in purchases without changing the
original `.sr3` bytes. This is a development build and has not been published.

**0.2.46** changes the import completion dialog to report validation findings
and availability advisories separately. The previous "0 review notes" message
counted only parser warnings and hid the remaining character reviews.

**0.2.47** applies the SR3 Improved Physical Attribute adept powers to natural
Body, Quickness, and Strength, including levels above the racial modified
limit. Power Point costs now follow the printed half-point/one-point tiers,
and the character sheet, skill links, derived values, saves, and power editor
recalculate from the selected levels. Other adept powers need individual
rules implementation and are not implied to be automated by this change.

The 20 distinct source snapshots are preserved in
`RunnerForge-Development-History.zip` in the user's earlier work archive:

1. `RunnerForge-cyberlimb-capacity-source.zip`
2. `RunnerForge-sensory-implants-source.zip`
3. `RunnerForge-physical-augmentation-source.zip`
4. `RunnerForge-limb-armor-natural-tissue-source.zip`
5. `RunnerForge-protective-reflex-source.zip`
6. `RunnerForge-bioware-quality-source.zip`
7. `RunnerForge-biological-attributes-source.zip`
8. `RunnerForge-initiative-profiles-source.zip`
9. `RunnerForge-equipment-eligibility-source.zip`
10. `RunnerForge-implant-network-source.zip`
11. `RunnerForge-c4cb174-source.zip`
12. `RunnerForge-current-source.zip`
13. `RunnerForge-utility-review-source.zip`
14. `RunnerForge-cyberdeck-loadout-source.zip`
15. `RunnerForge-equipment-legality-dni-source.zip`
16. `RunnerForge-deck-interfaces-source.zip`
17. `RunnerForge-utility-purchases-source.zip`
18. `RunnerForge-custom-deck-quotes-source.zip`
19. `RunnerForge-workspace-redesign-source.zip`
20. `RunnerForge-catalog-spelling-source.zip`

`RunnerForge-0.2.0-updated-source.zip` has the same Go source/data state as
`RunnerForge-deck-interfaces-source.zip`, so it is not counted twice. The
snapshots and commit list are a reproducible lower bound from surviving source
history; a local build with no surviving source checkpoint cannot be assigned
an invented revision. The 0.2.43 label records all verifiable changes in the
available chats, archive, and repository.

For each subsequent application, data, installer, or test source revision,
increment the last number in `VERSION` before building. The Windows title,
manifest, installer name, and three download ZIP names must use that number.
`python tools/check_version.py` checks the text values; Windows CI checks the
compiled executable and installer.

**0.2.48** audits the character calculation and import paths, corrects the
display of Muscle Replacement and other augmentation, verifies adept-level
costs and effects, and imports the legacy Magic section. See
[RULES_AUDIT_0.2.48.md](RULES_AUDIT_0.2.48.md).

**0.2.49** corrects the six Improved Physical Attribute catalog modifier
tokens, separates ordinary (0.5 PP/level) and above-limit (1 PP/level)
purchases, validates the creation tier, and normalizes active modifiers on
import, edit and reload. Both supplied 0.2.48 source ZIPs matched the
original source files exactly, so no unverified alternate patch was merged.

**0.2.50** corrects maximized and resized Windows layouts at increased display
scaling: compact short-screen workspace, monitor-aware editor sizes, scrollable
minimum content canvases, and keyboard focus reveal. No character rules or
catalog data changes relative to 0.2.49.

**0.2.51** audits cyberlimb rules against SR3 pp.301–303 and Man & Machine
pp.28, 32–45, 79. Corrects purchase, migration, attribute, cost, equipment
capacity, enhancement validation, and catalog behavior. See
[RULES_AUDIT_0.2.51.md](RULES_AUDIT_0.2.51.md).
