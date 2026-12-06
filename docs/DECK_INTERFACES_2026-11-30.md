# Custom deck connections and hardwiring

Rules: Matrix pp. 59–63, 67 and 170. Commissioned external deck quote only. The appendix shop-price table governs, not the separate parts-only self-construction formulas.

The original seven-field quote remains valid. Optional six fields extend it:

`hot/yes/no/yes/53/0/0/radio/3/600/yes/101/response,active`

After the original fields: additional wireless interface (none, cellular, radio, laser, microwave, satellite); device rating (positive for cellular/radio, zero for fixed-price interfaces); device base cost; maser yes/no; miscellaneous accessory base cost; hardwired component list (comma-separated, none or all). Wireless and maser are added to the existing wired connection, not replacements. Enter zero for unused rating and cost. Miscellaneous accessory price includes a 10% shop markup. Supply battery, satellite/microwave dish and other accessory prices as applicable; their actual availability and utility prerequisites are not automatically validated. The summary prompts a manual check. Signal amplifier, separate wireless interfaces beyond the one selected, SASS and individual accessory allocation are not automated.

Cellular and radio interfaces add 35 × device rating squared to device cost. Laser, microwave and satellite add 560 to device cost. Maser adds 3,000. The satellite shop-table formula differs from the parts-only construction formula; the shop table applies here. A rating of zero for fixed-price interfaces means the pricing formula does not require a rating, not a device rating of zero in play.

Hardwiring adds 10% of the selected installed component prices, capped at 50% of the full pre-discount quote. Supported keys: bod, sensor, evasion, masking, asist, hardening, response, iccm, reality, active, storage, io, wired, ras, maser, wireless. Absent and repeated keys and MPCP are rejected. The filter's separate biomonitor is not part of the filter hardwiring charge. Ports and aggregate accessories are not individually hardwireable in this editor. `all` means all eligible installed components, not literally every item. Apply the order discount after hardwiring. Round each aggregate accessory markup, hardwire surcharge and final discounted total upward to a half nuyen (explicit accounting convention). No automatic inventory debit. Existing JSON and seven-field quotes retain their prior totals.

Remaining: individual accessory inventory and port usage, wireless-only decks, simultaneous multiple wireless interfaces, custom casings, self-construction parts/times/tests and upgrade tracking, cranial and cyberlimb decks, multiple saved decks. Native Windows execution and SourceForge publishing remain separate.
