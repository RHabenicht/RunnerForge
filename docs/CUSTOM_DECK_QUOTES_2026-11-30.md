# Custom external cyberdeck shop quotations

Rules: Matrix pp. 57, 66–67, 170 (PDF pages 58, 67–68, 171). The appendix repeats the missing software multiplier table. This is commissioned assembly pricing, not self-construction, cranial/cyberlimb construction, or an upgrade invoice.

In Edit / remove → Cyberdeck loadout, enter custom hardware and persona values and the optional quote field as seven slash-separated values:

`hot/yes/no/yes/53/0/0`

These mean hardware ASIST type, ICCM biofeedback filter, reality filter, RAS override, cable/spooler cost in nuyen, additional purchased FUP ports, negotiated order discount percent. Blank means no quotation. Flags must be yes or no. Cold-only hardware with Response Increase is rejected in this commissioned-build subset. Hot hardware can run cold. The optional reality filter is hardware availability, not automatic activation. Zero cable cost represents supplied/free cable; the wired interface itself is still charged. Only the extra paid ports are charged. Discounts are explicit (0–25%).

Hardware multipliers and software rating sums are multiplied by MPCP squared; software also uses the printed MPCP multiplier tier. ICCM adds a separate 1,000-nuyen biomonitor. Memory, I/O, RAS override, wired connection and paid ports are itemized separately. The custom I/O speed must be divisible by 10 and at most MPCP × 100. Amounts retain half-nuyen precision; negotiated discounts are rounded up to the next half nuyen, then the inventory estimate is rounded up to a whole nuyen.

The published SuzyQ example gives 459,988 nuyen, but uses a hardware multiplier of 2 for Response Increase 2. The component table says Response Increase × 2, so the corrected hardware is 128 nuyen more and the quote is 460,116. The reality-filter addition is 56,832, matching the printed example. Regression tests pin both values.

Quotes appear in summary and exported sheets. They do not modify inventory. Custom deck purchases still require a separately recorded possession with the agreed price; automatic standard purchases work as before and never treat quoted hardware as a stock preset. The inventory estimate includes the quote when no matching deck name is recorded. Switching to a cold-only hardware profile forces cold operation; an absent reality filter cannot be activated through initiative settings.

Remaining: custom terminal variants, wireless and maser interfaces, hardwiring, miscellaneous components, SASS, self-construction times/parts/tests, upgrade invoices, multiple saved decks, and custom utility options. Native Windows acceptance and SourceForge publishing are separate from this checkpoint.
