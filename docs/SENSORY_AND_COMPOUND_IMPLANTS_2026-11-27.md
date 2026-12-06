# Sensory and compound implants

Sources: *Shadowrun, Third Edition* printed pp. 61, 299–300, 303; *Man & Machine* printed pp. 35–37, 39–40, 44–45 and the cyberware summary tables. No rulebook is distributed. The catalog is not asserted to be completely verified.

## Sensory installations

- Buy the standard cybereye or cyberear replacement (catalog IDs 4181 and 4168), and give the single purchase row a host ID in Implant installation. Assign individual accessories to that ID. The two sensory host types are separate from limb ECU pools. Old saves without assignments retain their existing charges.
- A pair of eyes or ears offers .50 Essence of complete accessories at no extra Essence loss. The character explicitly selects accessory rows for the allowance; it is not a partial discount on an oversized item. Apply grade reductions first; the worked example on SR3 p.61 uses graded costs. An invalid or overfilled free allocation is flagged and all selected items on that host remain charged until corrected. Prices are charged even if Essence is free.
- The SR3 p.61 worked eye example has inconsistent retinal duplication and addition arithmetic compared with the p.300 table; it is not copied as a numerical regression fixture. The stated .50 allowance and whole-accessory approach are used instead.
- Single cybereye: mark the replacement row Single cybereye? (yes). Leave its stored base price and Essence at full-pair values. Actual base price becomes 60% and Essence .10 before grade adjustment. The allowance is .25. The verified low-light, thermographic and eyelight systems are priced at 75% of full-pair cost and Essence before grade rounding when assigned to that eye. Single-eye accessories (e.g. camera) retain their ordinary cost. Other ambiguous single-eye reductions are not inferred.
- The pair modification limit is 1.20 total accessory Essence, including selected free accessories, using the grade-adjusted costs; M&M p.44 does not expressly distinguish graded from ungraded cost in the maximum-limit sentence, so this implementation uses the same cost basis as the free allowance. No numerical maximum for a single eye is invented. The number of laser/opticam/weapon items is checked against one per eye; separate left/right placement for a pair is flagged for manual verification. Reduced single-eye vision performance remains a reference rule, not a combat simulation.
- Host IDs are case-insensitive and unique across all supported types. Invalid host/accessory grades or unsupported accessory types produce review messages. Independent cyberware installed in a limb can be a different grade. Sensory accessory grades must match the replacement's underlying grade.

## Limb charges and enhancement prices

A verified subset of accessories uses the M&M installed Essence table; e.g. spurs occupy space but do not add Essence, whereas a datajack costs .20 and an installed smartlink .25 before grade. Invalid capacity configurations retain standalone charges and are flagged. Unverified compound charges are not guessed. The catalog's Direct Neural Interface price was corrected from 2,500 to 4,500 nuyen (SR3 p.303, M&M p.39); a DNI adaptation charge and neural connectivity are separate, not automated here.

For the supported aggregate full-limb Strength and Quickness rows, the first three points have zero additional Essence; above three, .40 Strength / .30 Quickness per additional point before grade. Multiple rows of the same enhancement type or quantities greater than one for those aggregate rows are flagged; Integrity is purchased per point. A different enhancement type added to the same limb costs 110% of its ordinary price, according to M&M p.35. The saved list's purchase order determines the first enhancement type. This is current-configuration pricing, not a historical purchase ledger; later removal/reordering can recalculate the premium. Partial limb and torso-assisted pricing are not inferred. Base purchase values remain editable and are not overwritten.

## Verification scope

Regression tests cover independent eye and ear pools, whole-item free allocation, grade matching, single-eye pricing/Essence, restricted accessory counts, modification limit, JSON/HTML persistence, legacy Essence deltas when a host or accessory is edited, valid and overfilled limb installation charges and enhancement pricing/order. Native editor tests were extended; actual Windows execution still requires acceptance testing.

Still pending: fully modeled eye locations, implant dependencies and anatomical mount restrictions, complete compound catalog verification, partial limb and torso-assisted charges, cyberlimb Strength/Quickness/Body and armor, augmentation stacking, cultured bioware, native Windows and installer acceptance.
