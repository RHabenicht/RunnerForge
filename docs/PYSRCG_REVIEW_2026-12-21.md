# PySRCG comparison — 2026-12-21

Reference: [apampuch/PySRCG](https://github.com/apampuch/PySRCG), master commit `f768c30` (MIT, Andrew Pampuch). This was a comparison source, not a replacement catalog. RunnerForge already credits PySRCG in its README.

## Source-backed additions

Twelve entries absent from RunnerForge's combined base and supplement catalogs were checked against the user's copies of *Shadowrun, Third Edition* and *Man and Machine*. They are stored separately in `go/srcapp/verified_sr3_core_mm_gear.json`; no PySRCG JSON was copied into the catalog. The table and purchase test check prices, page references, source codes, availability, and key statistics.

| Book page | Entries | Notes |
| --- | --- | --- |
| SR3 309 | Samuvani Criscraft Otter; Sendanko Marlin | Two boats, prices and complete base vehicle statistics. |
| SR3 310 | Hughes WK-2 Stallion | Rotorcraft and its cargo/seating details. |
| SR3 312 | Generic Surveillance Drone | Pilot, sensor, factory interface and adaptation recorded. |
| SR3 312 | External/internal fixed firmpoint and hardpoint mounts | Four mount costs, CF, load, RC and legality. Mounted weapon and vehicle assignment remain manual. |
| Man & Machine 15, 19, 21 | Optiscan Remote Adaptor; external ASIST Converter; External Transducer; Induction Adaptor | Four separately purchasable external adapters. |

PySRCG gives the Otter Handling **3**; SR3 p.309 prints **4**. PySRCG gives the Optiscan Remote Adaptor a price of **¥2,500**; Man & Machine p.15 prints **¥2,000**. It places the Generic Surveillance Drone on p.311; the printed entry is on p.312. The book values and page were used. PySRCG calls the mount "Pintile"; SR3 p.312 prints "Pintle". RunnerForge's existing Pintle Mount (ID 5938) had the wrong Availability and Street Index; those fields and its RC were corrected against SR3 p.312 while retaining the legacy ID.

## Useful design leads

- **Vehicle accessories:** PySRCG groups accessories under a selected vehicle and checks cargo space. RunnerForge has individual accessory purchases but lacks reliable host-vehicle assignment and capacity calculation. The PySRCG code itself marks mount handling as unfinished, so its calculations need independent SR3/Rigger 3 Revised verification.
- **Lifestyle detail:** PySRCG records residence, LTG, six advanced-lifestyle dimensions, and perks/hindrances. RunnerForge records a priced lifestyle and notes; a structured editor and Sprawl Survival Guide cost validation would improve it.
- **Contacts:** PySRCG records location, archetype, affiliation, LTG, description, and history separately. RunnerForge keeps name, rating, price, and free-form notes. Structured contact fields would make character sheets easier to use.
- **Save migration:** PySRCG has a version-upgrade dispatcher, but it is incomplete. RunnerForge should define its own explicit migrations before changing the JSON schema instead of adopting that code.

## Review limits

Name-only comparisons overstate gaps: RunnerForge's 6,000+ records often use suffixes, category prefixes, or Rigger 3 Revised names, while PySRCG has smaller and sometimes incorrect tables. Candidate items from PySRCG's other sections still require book-by-book checks. This review did not import its Edge/Flaw, spell, skill, wireless, or otaku records, or claim those sections are complete. The supplied PDFs, not PySRCG's data, establish the twelve catalog values above.
