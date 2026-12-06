# Windows installer bug fix — December 5, 2026

- Bonus Attribute Point Edges now add one to their named attribute in calculations, the summary, and exported sheets. The base purchased rating and attribute-point expenditure remain separate. The Edge can be removed to reverse the bonus; duplicate purchases are reported for review.
- PDF export generates the character sheet directly with an embedded Unicode font. It no longer starts Microsoft Edge. The export includes attributes, skills, item groups, item details, character creation values, notes, and validation findings.

The Go suite and catalog tests run on Linux. Windows GUI and test executables are cross-compiled. Inspect the installed app on Windows 10/11 before release, especially the PDF page layout, save path, and the six Bonus Attribute Point choices. The setup executable is unsigned.

PDF generation uses `github.com/go-pdf/fpdf` v0.9.0 under its MIT license. The embedded DejaVu Sans Condensed font has its license in `go/srcapp/fonts/DejaVu-LICENSE.txt`.
