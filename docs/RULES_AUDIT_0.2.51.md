# RunnerForge 0.2.51 — cyberlimb rule audit

## Official sources

Shadowrun, Third Edition, printed pp.301–303; Man & Machine: Cyberware,
printed pp.28, 32–45, 67 and 79. The user's saved copies were consulted.
No later-edition rules, community house rules, or sourcebook pages are
included in this distribution.

## Verified and corrected

| Rule | Book | Behavior |
|---|---|---|
| Base limb Strength | SR3 p.303; M&M p.33 | Human/elf 4, dwarf/ork 6, troll 8; official metavariants use parent race. |
| Base limb Quickness | M&M p.34 | 4, independent of character's purchased Quickness. |
| Strength limit | M&M p.33 | Lower of twice Body and Body +4; includes Body Attribute bonuses from paired limbs and torso, not damage-resistance-only implants. Base replacements exceeding the limit are flagged. |
| Quickness limit | M&M p.35 | Lower of twice natural Quickness and natural Quickness +4; compatible natural biological increases included, cybernetic muscle replacement excluded. |
| Four-limb averages | M&M pp.33–35 | Averaged melee Strength and Quickness round down; Reaction, Initiative and Combat Pool use averaged Quickness with applicable independent effects. Muscle replacement does not directly raise Reaction under SR3 p.301. |
| Pair Body and combat bonuses | SR3 p.303; M&M pp.33–34 | Arms +1 Body, legs +2 Body; both cumulative. Unarmed Power +1 per full replacement or two lower replacements, max +2. Hand/foot replacements alone contribute no Power. Lead-limb usage is situational, maximum +1 ordinary Power bonus. |
| Cybertorso | M&M p.28 | +1 Body; halves added Essence for enhancements beyond three points. No second discount on torso-assisted catalog rows. |
| Partial Strength | M&M p.33 | Maximum +3 points, no extra Essence; hands/feet 20,000 per point and lower limbs 35,000. Local Strength shown separately; not applied as full limb melee Strength. |
| Additional enhancement types | M&M p.35 | 10% premium on the second and subsequent Strength/Quickness/Integrity types for the same limb. |
| Synthetic modifications | SR3 pp.301–303 | 50% price premium on installed modifications, independent of grade and additional enhancement premium. The explicit 10% quick-release modification uses the corresponding published limb price. |
| Integrity | M&M p.39 | Maximum 3 points per limb. Valid local rating shown with capacity, not added to general Body. |
| Equipment capacity | M&M pp.35–37, 40, equipment tables | Independent ECU pools, 10%/20%/25% grade reductions rounded to quarter ECU. Corrected weapon-mount and quick-release capacities and added Cyberhand Safety. |
| Concealability | M&M pp.35–37, 40 | Base rating by limb type and +2/+4/+6 grade bonus; verified specific modifiers, default minus ECU where not otherwise specified. Active equipment, clothing and observation are contextual. |
| Plating | M&M pp.35–37 | Independent ballistic/impact, ablative 2/2 per point, max 10 of each type on a location, torso front/back separate. Five-zone average rounded down, excluding invalid locations. |
| Natural-tissue compatibility | M&M pp.32–33, 79 | 10% per full limb, 5% per partial limb; protective implant reductions follow replacement equivalents. |
| Kid Stealth | M&M pp.37–39 | Matching pair required; situational running, jumping and kicking bonuses displayed separately. |
| Special prostheses | M&M pp.39 | Hook hand and peg leg standard-grade restriction checked. |

## Purchase and import changes

New full/partial cyberlimb purchases are assigned the first free position
(left first) and a unique host ID; both remain editable. Torso and skull
purchases also receive a host ID. A pair is two separate records with
separate capacity pools. Paired enhancements split into two records and
automatically attach only when exactly one matching eligible pair exists;
otherwise explicitly assign them in Implant installation. New purchases
with occupied or unresolved anatomical slots require review before adding.

On loading a saved JSON or importing an .sr3 file, a recognized pair with
no competing anatomical replacement or conflicting host data is split
without losing saved purchase totals. A recognized pair enhancement can
be attached to an unambiguous matching pair. Original legacy text is
retained. Historic .sr3 prices and imported Essence are preserved; the
new current-calculation rules do not retroactively reprice those purchases.
The included NSRCG Street Samurai now has average Quickness 5, Reaction 10,
and unchanged historical ¥1,000,000 expenditure and Essence 0.09.

Unresolved accessories no longer cause a physically replaced limb to
be counted as natural. Valid base replacement attributes are retained
while invalid enhancements are excluded from provisional totals.

Catalog correction fields are repeatable in build_catalog.py. Stable
existing identifiers remain intact. Cyberhand Safety, verified in the
M&M table, is one new supplemental record; active catalog count 6,857.

## Remaining limits and interpretations

- M&M's Quickness/Strength maximums are checked for the selectable
  increments (1–6 currently represented in the catalog). Higher legal
  enhancement totals still require manual/GM review rather than extrapolation.
- No full-limb averaged attribute formula is supplied by the book for a
  hand/foot or lower limb combined with a natural remainder; that average
  remains provisional. No invented custom race Strength baseline.
- Body-based Strength caps treat the paired-limb and torso Body Attribute
  bonuses as structural; damage-resistance-only implants are excluded.
- Paired arm/leg armor is averaged across both sides including uncovered
  sides, then across the five zones; the book's example does not specify
  asymmetric side aggregation. Armor layering penalties, damage degradation,
  Stress Tests, clothing and lead-limb combat are not simulated.
- Bio Index reductions for partial tissue replacement are not assumed from
  the Essence-discount wording; review remains explicit. Unassigned or
  overlapping old limbs, unknown legacy items, advanced/unsupported
  prostheses and built-in devices with GM-defined cost or capacity remain
  subject to review.
- An older save's historical imported prices must not be multiplied again.
  Current native purchase estimates use the published base and installation
  factors. Adept power pricing and the 0.2.50 scaling change are untouched.

## Verification

Portable Go regression tests cover core examples, official parent race
Strength, maxima, separate pool and grading, new and imported pairs, saved
purchase totals, synthetic premium, Integrity, partial-limb pricing,
concealability, specialty legs, catalog corrections, save/reload, and existing
rules. Windows binaries and native test code are cross-compiled; the
installer payload is exercised on the build host. Interactive Windows
installation and native UI execution still require runtime testing on Windows.
