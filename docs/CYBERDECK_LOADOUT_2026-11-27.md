# Cyberdeck specifications and utility loadout

**Historical checkpoint:** See [November 30 utility sizing and purchase update](DECK_UTILITY_PURCHASES_2026-11-30.md) for automatic standard utility sizing and opt-in inventory recording introduced after this document.

Rules: Shadowrun Third Edition pp. 206–207, 220–223; Matrix pp. 20–21, 26, 66–67.

The native editor group **Cyberdeck loadout** stores one selected physical deck specification with its persona ratings and utilities. Enter its owned equipment name, then MPCP/Bod/Evasion/Masking/Sensor. For the eight SR3 core stock models, leave memory and hardening/Response fields blank to fill their published hardware values. Enter both hardware fields for a custom or upgraded deck. Persona distribution remains the user's choice. Add the purchased deck and utilities through the existing inventory separately; this editor neither buys nor reprices items. A missing matching owned deck name produces a review warning.

For example, with a CMT Avatar, enter `7/5/5/6/5`, leave hardware fields blank, enter `20` other stored Mp, and enter each utility on its own line:

```
Sleaze|6|108|active
Browse|6|36|active
Armor|6|108|stored
```

The application checks each persona rating against MPCP, the combined persona budget of three times MPCP, required positive Bod and Sensor, Response Increase against min(3, floor(MPCP/4)), individual utility ratings, duplicate active names and both memory capacities. Every listed utility occupies storage, including those active. Other data is also included in storage. Only active utilities occupy active memory. Detection Factor is the rounded-up average of Masking and active Sleaze; stored Sleaze does not contribute. Use the exact utility name `Sleaze` for this calculation. This represents the undamaged deck with no situational modifiers.

Applying a loadout updates the Matrix initiative profile's MPCP and Response Increase. Existing ASIST and connection settings remain intact; a new profile defaults to cold/manual until configured. Changing the ratings in Initiative profiles requires changing or clearing the deck loadout first. Clear a loadout by applying a blank deck name; the independent initiative profile remains available. Older saves without a loadout continue to function. Character summary and HTML output include the deck loadout; the HTML-based PDF export receives the same data.

Explicit Mp values are required, permitting modified/compressed programs without assuming a standard size. The application does not yet derive Mp from program multipliers, check utility purchase identity, calculate full custom shop or DIY costs, automate hardware construction, manage multiple individual deck profiles, or apply ASIST hardware eligibility, Matrix damage, optional program rules or cybercombat state. The numeric application entry limits protect calculations and are not game-rule maxima. Pricing was deferred because the full software multiplier table on Matrix p.66 could not be visually verified in this session. No rules table values were invented. Natural-tissue Bio Index interpretation and magical stacking remain unresolved from the previous checkpoint.
