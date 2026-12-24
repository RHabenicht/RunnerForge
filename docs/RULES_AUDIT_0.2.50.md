# RunnerForge 0.2.50 — display scaling and resized windows

Interface-only revision. All 0.2.49 character calculations, adept changes,
augmentation, save formats and catalog data are unchanged.

The existing Windows application uses Windows-managed DPI scaling. At high
scales the application has fewer logical pixels; the previous layout used
fixed minimum dimensions and positioned some controls below the visible area.
This revision keeps text and native controls at normal logical size:

- The main workspace uses compact vertical spacing for shorter client areas.
- Both Priority and Build Point creation and the catalog fit a minimum
  960 x 540 logical content canvas; the frame can be smaller.
- Native horizontal and vertical scrollbars expose overflow, including on
  smaller resolutions, portrait monitors and high scaling settings. Wheel
  scrolling works over controls which do not use the wheel themselves; Tab
  navigation reveals newly focused controls.
- The character entries, custom race, and deck construction options windows
  open within the owner monitor's available work area, and can be resized
  or maximized. Their overflow also scrolls.
- Ordinary monitor-specific maximization is retained; there is no forced
  enlarged window or reduction of the Windows scaling setting.
- Overlapping attribute cost and Browse Skills controls are separated.

Portable tests exercise actual main layout rectangles (including Albino,
Priority/BP, GM approval and skill purchases) for bounds and overlap. Viewport
tests model seven display geometries (including portrait) at 100%, 125%,
150%, 175%, 200%, 225%, 250%, 300%, 350%, 400%, 450% and 500% scaling, and
test scroll reachability and restoring larger windows. A Windows-only
regression tests real controls, scroll ranges, focus reveal, page switching,
maximization, and the three editors.

Linux-build verification: portable application tests, Windows executable and
native-test compilation, Windows vet, resource and installer-payload checks.
Native Windows display scaling and interactive installation still require
runtime testing on Windows; modeled display scales are not a claim of
physical testing at every setting.
