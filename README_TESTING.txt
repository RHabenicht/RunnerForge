RunnerForge — Windows 10/11 desktop acceptance

Preserved Windows development downloads are at
https://sourceforge.net/projects/runnerforge/files/.
Those backups predate the November 27 custom-race editor source update.
Extract the backup, then run RunnerForge-Setup-0.2.0.exe. Installation
is per user; an administrator account is not required.

Automated Windows Server 2022 checks cover native editor operations,
character round trips, PDF generation, startup/close, installation and
uninstallation. The following direct Windows 10/11 checks remain:

1. Install, launch from the Start menu, and inspect at 100%, 125% and 150%
   display scaling. Resize the main window and inspect both lower panels.
2. Create Priority and Build Point characters. Raise/lower the BP budget,
   choose a metavariant, and create/export/reload a custom race. In a build
   compiled from current source, select custom Race Priority A–E, confirm the
   creation method stays selected and a wrong Race Priority is flagged.
   Cancel a Priority edit and check it is discarded. Apply Build Points only
   and confirm Build Point creation is selected. Save/reopen both methods.
3. Open Edit / remove. Add and edit Active, Knowledge and Language skills;
   enter a creation specialization and check its base/specialized ratings.
4. Edit equipment prices and quantities. Add alpha cyberware and bioware,
   then compare spending, Essence, Bio Index and Magic with source values.
5. Save/reopen the character. Check notes, contacts, magic gear, sources,
   custom traits, magic choices and point allowances.
6. In the Character entry group, apply details and choose Begin career.
   Use karma to learn a skill, buy a specialization, and raise an attribute.
   Confirm the creation snapshot remains unchanged in the saved record.
7. Export HTML and PDF. Inspect all sections, Unicode names, long notes,
   page breaks and validation findings. PDF is generated internally and does
   not require Microsoft Edge. Buy a Bonus Attribute Point Edge, confirm the
   named attribute increases by one in summary, HTML, and PDF; save/reopen
   and remove the Edge to confirm the bonus reverses.
8. Import one of go/srcapp/testdata/arch*.sr3. The importer preserves original
   bytes; compare visible field mapping with the original character sheet.
9. Check unsaved-change prompts on replacement/exit and unapplied entry edits.
10. Uninstall, verify user saves remain, reinstall and reopen a saved character.

Do not equate passing these checks with complete SR3 rules coverage.
DEVELOPMENT_STATUS.txt records the remaining implementation and data audit.
TEST_REPORT.txt is a historical November 2026 baseline report, not the current
release acceptance record. Historical native automated evidence is in GitHub
Actions. DEVELOPMENT_STATUS.txt distinguishes current cross-compilation from
actual Windows execution.

Sensory/compound update: give an eye replacement a host ID, attach low-light
and thermographic accessories, mark selected whole accessories free, and check
allowances and graded price totals. Switch to a single eye and check .25 free
allowance, 60% host price and 75% supported paired accessory prices. Save and
reopen. Exceed the free allowance deliberately and confirm the selected
accessories are charged and validation warns. Test two enhancement types in
one full limb and confirm the second type is priced at +10%. Inspect the
installation editor and printed character sheet at all target DPI settings.

Physical augmentation: buy two full arms; enter unique IDs and left/right arm
positions. For natural Quickness 6, verify the unenhanced four-limb average is 5.
Add a Quickness enhancement to one arm and check the coordination modifier.
Check save/load, summary and sheet, and confirm natural advancement costs.
Enter overlapping positions and confirm a review finding appears.

Standard utility purchases: choose Cyberdeck loadout, select CMT Avatar,
enter 7/5/5/6/5 with blank stock hardware fields, data 20, and utilities
Sleaze|6|auto|active, Browse|6|auto|active, Armor|6|auto|stored on separate
lines. Apply with purchase setting no; check 144/700 active and 272/1400
stored Mp, Detection Factor 6, and an additional retail estimate of 300400
nuyen if none is owned. Reapply with yes; check four inventory entries and
300400 nuyen spending. Reapply again; no duplicate spending. Try an unknown
utility with auto and an unowned modified-size program with yes; confirm
neither invalid operation changes the saved loadout or inventory.

December 3 workspace redesign: extract the portable build and run RunnerForge.exe.
Check setup/catalog navigation, both creation methods (including Magic choices),
resizing at 100/125/150% scaling, selection, horizontal scrolling, summary read-only
behavior, save status, record editor buttons and existing save-file round trips.
In Cyberdeck loadout, open Construction options; check that the current options load,
that Cancel preserves the draft, and that Use options changes only the draft until Apply.
Verify no clipped controls at 1024x768 and typical larger desktop sizes. Very small
screens and custom DPI behavior need direct inspection.
