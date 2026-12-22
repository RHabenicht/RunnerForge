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
