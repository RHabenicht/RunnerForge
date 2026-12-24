# RunnerForge 0.2.49 — Improved Physical Attribute regression

SR3, pp. 41, 169, 245. Book-only change; no other edition or house rules added.
The six source catalog records (IDs 4832–4837) had legacy R-prefixed tokens
ROD, RTR, RCK; the character calculator recognized stable IDs independently.
The converter now normalizes those exact rows to BOD, STR, QCK. All 109 active
adept catalog records were checked for the three malformed tokens; only the
six affected records required this correction.

The ordinary catalog row costs 0.5 Power Points per level. The above-limit
row costs 1 Power Point per level. During creation a character must buy the
ordinary levels up to the racial modified limit, then use the above-limit
row for any excess. Invalid combinations remain editable and receive a
validation issue rather than silently escalating the price of the ordinary
row. Previously saved blended-tier purchases may require splitting into
two records. Later career attribute advancement does not retroactively
reprice previously purchased levels.

The selected power and level determine the active attribute modifier, and
the calculated attribute feeds the existing natural/augmented attribute,
Reaction, Combat Pool and melee Strength paths. The native editor labels
the level, its calculated modifier and cost; purchased base attributes are
not overwritten. The setup screen shows the current attribute next to its point cost
when an adept increase is active. Character save/reload and legacy import
normalize active modifiers and keep original legacy raw data. Explicit
imported levels take precedence over stale costs; when no level is recorded,
a usable cost/level modifier is needed to infer the level. Conflicts with
explicit levels are reported.

Original archives supplied for this correction were both identical in source
contents to 0.2.48. The native offline installer work is retained.
