# RunnerForge 0.2.48 — SR3 rules audit

Date: 2026-12-22. Development build; not published.

## Confirmed corrections

The following were checked against the user's saved Third Edition sourcebooks.
NSRCG sample characters are regression fixtures, not authority for rules.

| Area | Rule and implementation |
|---|---|
| Muscle Replacement | SR3 pp.301–302: rating 1–4, +rating Quickness and Strength, ¥20,000 and 1 Essence per rating at basic grade, no Reaction bonus. Correct the actual displayed physical ratings, retain natural/purchased ratings separately, standard grade and Alpha cost tests, and fix imported/manual name recognition and misleading rating fields. No purchased attribute points are consumed. |
| Combat Pool | SR3 pp.43–44: round down (Quickness + Intelligence + Willpower)/2, including augmentation. Combat Sense adds its level. |
| Improved Physical Attribute | SR3 pp.41,169,245: natural adept increases affect physical ratings and derived values; .5 per level through racial modified limit, 1 per level beyond it. Base purchased ratings remain separate. Human-form shapeshifter cost uses the human limit. |
| Improved Reflexes | SR3 p.169: costs 2/3/5, +2 Reaction and +1 Initiative die per level. M&M p.79: if only reflex-boosting bioware and magic are combined, the higher bonus applies, not their sum. Cyberware incompatible with Improved Reflexes remains flagged. |
| Combat Sense | SR3 p.169: levels 1–3 add 1–3 Combat Pool dice; surprise-test use is one quarter, one half, or full pool respectively. |
| Mystic Armor | SR3 p.170: +1 Impact per level, including astral armor; listed separately from carried equipment and implant armor. |
| Improved Ability | SR3 p.169, SOTA:2064 pp.65–66: level costs follow the relevant skill category; select the actual base skill in Notes. Additional dice are shown separately from skill rating; when defaulting to the improved skill only half the bonus dice are available. Cap is base skill or Magic, whichever is lower. Expanded category membership still requires GM review for custom skills. |
| Other adept powers | SR3 pp.168–170, MITS pp.149–151, SOTA:2064 pp.64–68: compute levelled Power Point costs using the purchased level, and flag levels beyond Magic. Enhanced Perception also limited by Intelligence. Show Body Control, Magic Resistance, Pain Resistance, Rapid Healing and Enhanced Perception dice/effects. Correct Iron Gut to .25/level, Empathic Healing to 1, Melanin Control to .25; Iron Lungs .25/level. Flag incompatible pain editor/damage compensators (M&M p.79). Fixed catalog tiers show their actual level. Duplicate Kinesics 1 hidden from player selection; old ID retained. Attribute Boost is situational, not a permanent stat increase. |
| Spell Pool | SR3 p.44: Intelligence, Willpower and Magic divided by 3, rounded down; use current Willpower and withhold normal spell pool when Magic is zero. |
| Legacy imports | The original .sr3 records are preserved. Import saved powers, spell Forces, tradition, purchased Spell Points and magical gear with stored prices; identify Priority adepts rather than defaulting to aspected magician. Reconstruct the bundled adept's five powers and six spent Power Points, and the mercenary's augmented Quickness 7 / Strength 11 / Reaction 5. Creation Magic is recalculated from Essence and Bio Index rather than being frozen by the imported value. Career Magic remains explicitly imported pending full permanent-loss/initiation handling. |
| Overview and exports | Current Body, Quickness, Strength, Intelligence, Charisma, and Willpower ratings appear in the overview, HTML and PDF, identifying natural ratings separately where current differs. |

## Broader review and regression sweep

Existing implemented character-creation, catalog, import, export and career
modules were reviewed alongside prior book-verification notes and exercised
by the full automated suite. The following distinguishes actual checks from
remaining rule coverage.

- **Priority/BP/races:** core priority budgets and Companion pp.13–14
  point-based attribute and skill spending/caps, custom races, ghoul and
  shapeshifter variants, Edges/Flaws and starting resource accounting.
  Existing racial/creation tests retained.
- **Skills and advancement:** SR3 pp.57–59,82,244–245 links, skill-point
  doubling, specialization limits, natural-attribute advancement costs and
  Karma multiplier table. Existing custom skills, lists, Area Knowledge and
  martial arts regression tests retained. Career specialization and
  advancement rules have existing unit tests.
- **Equipment and augmentation:** gear price, availability, custom-authorized
  purchases, cyberware grades, Bio Index, surgical host/limb capacity,
  protective and sensory modifiers checked by existing regression suite.
  M&M pp.77–79 confirms natural bioware and conflicting enhancements.
- **Matrix and vehicles:** SR3 pp.43–44 and Matrix pp.17–21 mode-pool and
  Response Increase rules, existing loadout, memory, construction and
  utility-purchase tests, VCR mode profiles and deck rating validation.
  Natural adept Quickness is included in applicable natural-Reaction
  profiles. Existing official-only Rigger 3 Revised vehicle and Cannon
  Companion design worksheets and custom import authorizations were
  regression-tested.
- **Sources and catalog:** no fan or SR2 game data added. The prior
  6,856-entry catalog remains, with targeted corrections. Existing printed
  vehicle, errata, and equipment-source validation tests retained. The
  initial extraction of each individual catalog row has not been verified
  against all books in this revision.
- **Files:** 17 bundled .sr3 archetypes imported for comparisons;
  save/reopen, resource adjustment, HTML and PDF paths exercised by
  automated tests. Import differences are not automatically reconciled
  by inventing equipment or attributing final totals to unsupported effects.

## Remaining work — not a complete rules sign-off

- Finish line-by-line source verification of all 6,856 catalog entries
  and every relevant official Third Edition supplement. Historical
  source annotations are not proof of verification.
- Resolve every situational power, spell, edge/flaw and equipment effect
  not currently automated, including full magical-path/initiation rules,
  permanent career Magic/Essence loss and surgery, geasa, and conditional
  combat effects. Current pools are undamaged baseline profiles; worn
  armor/encumbrance, sustained spells, temporary Attribute Boost and
  combat damage need dedicated state before applying their modifiers.
- Validate all categories of Improved Ability against specific skills,
  including GM-defined skill lists, and complete selected partial-limb
  and legacy implant-mount reconstruction. Legacy records without exact
  matches continue to receive review findings.
- Complete all remaining vehicle chassis and design options, cyberdeck
  construction options, and optional lifestyle/magic/bio/surgery rules
  identified in DEVELOPMENT_STATUS.txt and previous audit notes.
- Windows GUI execution and installer acceptance require Windows.
  This is a source and standalone test build, not an installer release.

## Build verification

- Linux: 158 top-level automated tests (plus subtests), all passing.
- Go vet on Linux and Windows amd64: passing.
- Windows amd64 native UI test binary compiled; native execution not performed.
- Windows amd64 GUI executable cross-compiled; exact manifest and all seven
  embedded icon sizes verified in the PE resources.
- User-supplied 140 BP Elf Speed Rigger import: 140 BP, ¥1,000,000
  purchased, Essence 1.68, Reaction 12, Combat Pool 13. Four validation
  findings remain (Knowledge/Language allowance, cultured bioware, two
  smartlink system assignment issues) and five availability advisories;
  these are not silently suppressed.
