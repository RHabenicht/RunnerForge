# Vehicle catalog audit — December 6, 2026

The legacy NSRCG `vehicles.dat` contained motorcycles and cars that RunnerForge
quarantined because their records cited the original `r3` source code, including
some vehicles also cited by `sr3`. A general approval of `r3` would also admit
hundreds of unchecked vehicle parts and models. The main SR3 book and the
user-supplied scanned *Rigger 3 Revised* were checked for this pass.

`go/data/verified_rigger3_revised_vehicles.json` records the 69 reviewed IDs,
names, original-field fingerprints, printed Revised pages, and field corrections. The importer converts only
those records to source `r3r`, keeps their existing IDs and any `sr3` references,
and leaves `r3` itself unapproved. The Revised pages checked were 158–160 and
163–172. The bike section has 11 models; all 11 now appear in the active catalog.

| Catalog area | Active before | Added | Active now | Still quarantined |
| --- | ---: | ---: | ---: | ---: |
| Bikes | 0 | 11 | 11 | 28, cited by other legacy sources |
| Cars | 12 | 58 | 70 | 70, cited by other legacy sources |
| All vehicles and vehicle equipment | 66 | 69 | 135 | 777 |

The revised scan corrected four legacy values in this group:

| Stable ID | Vehicle | Correction | Revised page |
| ---: | --- | --- | ---: |
| 5227 | LAV-98 Devil Rat | Model number was entered as LAV-93 | 163 |
| 5297 | DocWagon SRT Ambulance | Cost is ¥341,200 | 171 |
| 5306 | Leyland-Rover Trans(G Pickup) | Cargo/load is 50/1350 | 171 |
| 5315 | V-W Superkombi III(Pickup) | Cargo/load is 4/340 | 172 |

The 777 quarantined vehicle records include 472 citing original `r3` (435 only
`r3`, 37 also `sr3`). They are mostly drones, aircraft, watercraft, mounts,
electronics, remote-control equipment, and vehicle modifications. Those areas
are the next Revised checks; simply approving the source code would skip the
review and could retain superseded values. The remaining 305 vehicle records
cite other older or unverified sources. Outside the vehicle file, 1,234 generic
gear records remain quarantined, none citing `r3`; they need their own source
books or individual comparisons to the core book.

The scanned book's printed page is two less than its PDF page index for the
vehicle tables. The catalog uses the printed page for `r3r` references.
