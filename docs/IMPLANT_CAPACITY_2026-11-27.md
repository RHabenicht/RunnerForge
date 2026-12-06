# Cyberlimb equipment capacity — development checkpoint

Source: the library copy of *Man & Machine: Cyberware*, FASA/FanPro 7126, printed pp. 35–37, 40, 45 (PDF pages 37–39, 42, 47). The book is not distributed with RunnerForge. The implementation uses printed equipment capacity values, not a later-edition capacity system. Grades reduce the base capacity by 10%, 20%, and 25% for alpha, beta, and delta respectively; round to the nearest quarter ECU. Used items retain their underlying grade. Verified values are mapped to existing catalog IDs, rather than fuzzy name matching.

## Workflow

1. Purchase single replacement limbs and the required equipment in Cyberware. Each limb is a separate row with quantity one. Do not combine left and right limb capacity into one pool.
2. Open Implant installation, select the limb, assign a unique host ID, and apply. Select each accessory, enter the host ID and apply.
3. The report sums each verified accessory's ECU multiplied by quantity. Grade matching is enforced for known enhancement rows; independent installed equipment can have its own grade. Unknown equipment capacity is flagged rather than assumed free. An explicit custom value is accepted for unverified entries only, based on the book or GM ruling. Known ECU values cannot be overridden.
4. Review validation and exported reports; separate paired limb/enhancement records before configuring them. If a host is removed or renamed, reassign its accessories explicitly. Unresolved or duplicate hosts are not silently reassigned.

## Limits

This is capacity bookkeeping, not complete cyberware installation automation. It does not automatically recalculate Essence when converting a natural implant to an internal limb installation, change prices, enforce anatomical mounting restrictions, calculate armor/limb attribute effects, apply multiple-enhancement price premiums, track neural interface connections, or calculate cybereye accessory allowances. Existing prices and Essence charges are preserved, including imported overrides, until the user changes them. Unverified entries (including unusual/custom limb types) are not inferred. Capacity validation does not guarantee a legal character. Additional rules will be verified before implementing them.

Tests cover grade reduction and rounding, separate limb pools, quantity, known/custom ECU, overflow, duplicate and missing hosts, paired records, grade mismatch, JSON round trip, character sheet output, unchanged Essence, and native editor integration (compiled for Windows, not yet executed there).

**Superseding checkpoint:** [Sensory and compound implants](SENSORY_AND_COMPOUND_IMPLANTS_2026-11-27.md) adds location-specific Essence and selected price calculations; the limits and unchanged-Essence tests above describe the initial capacity checkpoint.
