package baits

// Ransomware early warning: decoy documents at the front of the folders
// ransomware goes through.
//
// The other file baits sit where stealers look (a password list on the
// Desktop, a recovery phrase in Documents). Ransomware doesn't look for
// anything: it lists a folder and rewrites every document in it, one after
// another, then the next folder. It reaches a stealer's bait whenever that
// comes up in the listing, after whatever came before it was encrypted.
//
// These baits are ordinary-looking documents, photos and PDFs whose names
// begin with "!". On Windows a folder is listed in name order (NTFS keeps
// its entries sorted, and FindFirstFile hands them out that way), and "!"
// comes before every digit and letter, so in each folder that has one of
// these, the bait is the first file a program going through it opens: VexWard
// freezes it there, before it has touched a file of yours in that folder.
// On Linux and macOS the order a folder is listed in depends on the file
// system (ext4 and APFS hand out entries in hash order), so there the bait
// is somewhere in the folder, not first; it still stops whatever reaches it.
//
// They're real files of their kind (a .docx Word opens, a .jpg a viewer
// shows), because ransomware picks files by extension and some of it checks
// that a file is what its name says before encrypting it. They count as
// your documents (KindFile): an unknown program opening one is caught like
// one opening the password list, and a program rewriting them in two folders
// is stopped as ransomware whatever it is (see the engine's wreck rule).
//
// They're not planted unless you choose them: they're the first thing you
// see in those folders, which not everyone wants.

import (
	"archive/zip"
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"math"
	"strings"
	"time"

	"github.com/4inzOoalGown/VexWard/internal/config"
)

// EarlyCategory is the catalog category of the early-warning documents.
const EarlyCategory = "Ransomware"

// earlyFile is one early-warning document: what its name is kept under (see
// vary), the names it's picked from, and its content.
type earlyFile struct {
	what string
	pool []string
	gen  func(*Gen) []byte
}

// The names are what people's own files are called, after a "!": that keeps
// them first in a listing without looking like anything but a file someone
// wanted at the top. Each install picks its own (see vary).
var (
	earlyDoc   = []string{"!Notes.docx", "!Read me first.docx", "!To do.docx", "!Important.docx", "!Overview.docx", "!Index.docx"}
	earlySheet = []string{"!Budget.xlsx", "!Expenses.xlsx", "!Accounts.xlsx", "!Finances.xlsx", "!Overview.xlsx"}
	earlyPDF   = []string{"!Scan 0001.pdf", "!Contract.pdf", "!Invoice.pdf", "!Statement.pdf", "!Receipt.pdf"}
	earlyPhoto = []string{"!IMG_0001.jpg", "!DSC00001.jpg", "!Photo 0001.jpg", "!PXL_0001.jpg", "!IMG_0001 (2).jpg"}
)

// earlySpec is the early-warning bait for one folder (dir, "" while VexWard
// doesn't know where it is: then there's nothing to plant, see Plan).
func earlySpec(id, name, description string, dir func(u config.UserInfo) string, synced func(u config.UserInfo) string, files ...earlyFile) Spec {
	return Spec{
		ID: id, Name: name, Category: EarlyCategory, Kind: KindFile,
		Description: description,
		Caveat: "Puts documents whose names start with \"!\" at the top of the folder, where ransomware begins. " +
			"Leave them there; opening one yourself is noted, not stopped.",
		Synced: synced,
		Files: func(u config.UserInfo) []FileSpec {
			d := dir(u)
			if d == "" {
				return nil
			}
			var out []FileSpec
			for _, f := range files {
				n, alt := varyFile(u, f.what, f.pool...)
				out = append(out, FileSpec{Path: j(d, n), Alt: alt, Audit: true, Gen: f.gen})
			}
			return out
		},
	}
}

// earlyWarning lists the early-warning baits, for Catalog.
func earlyWarning() []Spec {
	documents := func(u config.UserInfo) string { return u.Documents }
	desktop := func(u config.UserInfo) string { return u.Desktop }
	pictures := func(u config.UserInfo) string { return u.Pictures }
	downloads := func(u config.UserInfo) string { return u.Downloads }
	return []Spec{
		earlySpec("early-documents", "ransomware early warning (Documents)",
			"A document, a spreadsheet and a PDF that come first in Documents: ransomware opens them before your own files.",
			documents, earlySynced(documents),
			earlyFile{"early-doc", earlyDoc, genDocx}, earlyFile{"early-sheet", earlySheet, genXlsx}, earlyFile{"early-pdf", earlyPDF, genPDF}),
		earlySpec("early-desktop", "ransomware early warning (Desktop)",
			"A document that comes first on the Desktop.",
			desktop, earlySynced(desktop),
			earlyFile{"early-desk", earlyDoc, genDocx}),
		earlySpec("early-pictures", "ransomware early warning (Pictures)",
			"A photo that comes first in Pictures, the folder ransomware does the most damage in.",
			pictures, nil,
			earlyFile{"early-photo", earlyPhoto, genJPEG}),
		earlySpec("early-downloads", "ransomware early warning (Downloads)",
			"A PDF that comes first in Downloads.",
			downloads, nil,
			earlyFile{"early-dl", earlyPDF, genPDF}),
	}
}

func init() { Catalog = append(Catalog, earlyWarning()...) }

// ---- content ----

// xmlText escapes s for XML text.
func xmlText(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;").Replace(s)
}

// ooxml packs parts (name -> content, in the order given by names) into an
// Office Open XML file, dated when.
func ooxml(names []string, parts map[string]string, when time.Time) []byte {
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	for _, n := range names {
		f, err := w.CreateHeader(&zip.FileHeader{Name: n, Method: zip.Deflate, Modified: when})
		if err != nil {
			return nil
		}
		f.Write([]byte(parts[n]))
	}
	if w.Close() != nil {
		return nil
	}
	return buf.Bytes()
}

const xmlHead = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` + "\r\n"

func coreProps(g *Gen, title string, when time.Time) string {
	ts := when.UTC().Format("2006-01-02T15:04:05Z")
	return xmlHead + `<cp:coreProperties xmlns:cp="http://schemas.openxmlformats.org/package/2006/metadata/core-properties" ` +
		`xmlns:dc="http://purl.org/dc/elements/1.1/" xmlns:dcterms="http://purl.org/dc/terms/" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance">` +
		`<dc:title>` + xmlText(title) + `</dc:title><dc:creator>` + xmlText(g.First+" "+g.Last) + `</dc:creator>` +
		`<cp:lastModifiedBy>` + xmlText(g.First+" "+g.Last) + `</cp:lastModifiedBy>` +
		`<dcterms:created xsi:type="dcterms:W3CDTF">` + ts + `</dcterms:created>` +
		`<dcterms:modified xsi:type="dcterms:W3CDTF">` + ts + `</dcterms:modified></cp:coreProperties>`
}

const relsNS = "http://schemas.openxmlformats.org/package/2006/relationships"

func pkgRels(main string) string {
	return xmlHead + `<Relationships xmlns="` + relsNS + `">` +
		`<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="` + main + `"/>` +
		`<Relationship Id="rId2" Type="http://schemas.openxmlformats.org/package/2006/relationships/metadata/core-properties" Target="docProps/core.xml"/>` +
		`</Relationships>`
}

// earlyNotes is what the documents say: a household's paperwork.
func earlyNotes(g *Gen) (title string, lines []string) {
	y := time.Now().Year()
	return pick([]string{"Notes", "To do", "Household", "Paperwork"}), []string{
		fmt.Sprintf("%s %s: things to sort out", g.First, g.Last),
		fmt.Sprintf("Renew the car insurance before %s %d (policy no. %d).", pick([]string{"March", "June", "September", "November"}), y, 4100000+rint(899999)),
		fmt.Sprintf("Tax return %d: send the receipts to the accountant, ask about the home office deduction.", y-1),
		fmt.Sprintf("Bank: standing order for rent is %d.%02d, check it went up in January.", 900+rint(900), rint(100)),
		fmt.Sprintf("Dentist on %s at %d:%02d.", time.Now().AddDate(0, 0, 7+rint(60)).Format("Monday 2 January"), 8+rint(9), 15*rint(4)),
		"Back up the photos from the phone to the external drive.",
		fmt.Sprintf("Login for the utilities portal is %s, the password is in the usual place.", g.Email),
		fmt.Sprintf("Call %s about the deposit (%d.%02d).", pick([]string{"the landlord", "the bank", "the insurance", "the agency"}), 500+rint(2500), rint(100)),
	}
}

// genDocx is a Word document of a few paragraphs.
func genDocx(g *Gen) []byte {
	when := past(400)
	title, lines := earlyNotes(g)
	var body strings.Builder
	body.WriteString(`<w:p><w:pPr><w:pStyle w:val="Title"/></w:pPr><w:r><w:t>` + xmlText(title) + `</w:t></w:r></w:p>`)
	for _, l := range lines {
		body.WriteString(`<w:p><w:r><w:t xml:space="preserve">` + xmlText(l) + `</w:t></w:r></w:p>`)
	}
	names := []string{"[Content_Types].xml", "_rels/.rels", "word/document.xml", "docProps/core.xml"}
	return ooxml(names, map[string]string{
		"[Content_Types].xml": xmlHead + `<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">` +
			`<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>` +
			`<Default Extension="xml" ContentType="application/xml"/>` +
			`<Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/>` +
			`<Override PartName="/docProps/core.xml" ContentType="application/vnd.openxmlformats-package.core-properties+xml"/></Types>`,
		"_rels/.rels": pkgRels("word/document.xml"),
		"word/document.xml": xmlHead + `<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body>` +
			body.String() + `<w:sectPr><w:pgSz w:w="11906" w:h="16838"/></w:sectPr></w:body></w:document>`,
		"docProps/core.xml": coreProps(g, title, when),
	}, when)
}

// earlyBudget is a year of a household's spending, a row a month.
func earlyBudget() (head []string, rows [][]any) {
	head = []string{"Month", "Rent", "Groceries", "Utilities", "Car", "Other", "Total"}
	months := []string{"January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"}
	rent := float64(900 + rint(900))
	for _, m := range months {
		r := []any{m, rent}
		total := rent
		for _, base := range []int{350, 120, 180, 200} {
			v := float64(base+rint(base)) + float64(rint(100))/100
			r = append(r, v)
			total += v
		}
		rows = append(rows, append(r, math.Round(total*100)/100))
	}
	return head, rows
}

// genXlsx is an Excel workbook with one sheet: a year's budget.
func genXlsx(g *Gen) []byte {
	when := past(400)
	head, rows := earlyBudget()
	col := func(i int) string { return string(rune('A' + i)) }
	var sheet strings.Builder
	sheet.WriteString(`<row r="1">`)
	for i, h := range head {
		fmt.Fprintf(&sheet, `<c r="%s1" t="inlineStr"><is><t>%s</t></is></c>`, col(i), xmlText(h))
	}
	sheet.WriteString(`</row>`)
	for ri, r := range rows {
		fmt.Fprintf(&sheet, `<row r="%d">`, ri+2)
		for ci, v := range r {
			switch x := v.(type) {
			case string:
				fmt.Fprintf(&sheet, `<c r="%s%d" t="inlineStr"><is><t>%s</t></is></c>`, col(ci), ri+2, xmlText(x))
			case float64:
				fmt.Fprintf(&sheet, `<c r="%s%d"><v>%.2f</v></c>`, col(ci), ri+2, x)
			}
		}
		sheet.WriteString(`</row>`)
	}
	const main = "http://schemas.openxmlformats.org/spreadsheetml/2006/main"
	year := fmt.Sprint(when.Year())
	names := []string{"[Content_Types].xml", "_rels/.rels", "xl/workbook.xml", "xl/_rels/workbook.xml.rels", "xl/worksheets/sheet1.xml", "docProps/core.xml"}
	return ooxml(names, map[string]string{
		"[Content_Types].xml": xmlHead + `<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">` +
			`<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>` +
			`<Default Extension="xml" ContentType="application/xml"/>` +
			`<Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/>` +
			`<Override PartName="/xl/worksheets/sheet1.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/>` +
			`<Override PartName="/docProps/core.xml" ContentType="application/vnd.openxmlformats-package.core-properties+xml"/></Types>`,
		"_rels/.rels": pkgRels("xl/workbook.xml"),
		"xl/workbook.xml": xmlHead + `<workbook xmlns="` + main + `" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships">` +
			`<sheets><sheet name="` + year + `" sheetId="1" r:id="rId1"/></sheets></workbook>`,
		"xl/_rels/workbook.xml.rels": xmlHead + `<Relationships xmlns="` + relsNS + `">` +
			`<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet1.xml"/></Relationships>`,
		"xl/worksheets/sheet1.xml": xmlHead + `<worksheet xmlns="` + main + `"><sheetData>` + sheet.String() + `</sheetData></worksheet>`,
		"docProps/core.xml":        coreProps(g, "Budget "+year, when),
	}, when)
}

// pdfText escapes s for a PDF string.
func pdfText(s string) string {
	return strings.NewReplacer(`\`, `\\`, "(", `\(`, ")", `\)`).Replace(s)
}

// genPDF is a one-page PDF: an invoice addressed to the persona.
func genPDF(g *Gen) []byte {
	when := past(400)
	shop := pick([]string{"Northside Electrics", "Harbor Home Supplies", "Brightline Telecom", "Maple Dental Practice", "Copperfield Garage"})
	lines := []string{
		shop,
		fmt.Sprintf("Invoice no. %d-%04d", when.Year(), 1+rint(9998)),
		"Date: " + when.Format("2 January 2006"),
		"",
		"Bill to: " + g.First + " " + g.Last,
		fmt.Sprintf("%d %s", 1+rint(220), pick([]string{"Elm Street", "Station Road", "Park Avenue", "Mill Lane", "Church Street"})),
		"",
	}
	total := 0.0
	for i := 0; i < 2+rint(3); i++ {
		v := float64(20+rint(400)) + float64(rint(100))/100
		total += v
		lines = append(lines, fmt.Sprintf("%-40s %10.2f", pick([]string{"Labour", "Parts", "Service call", "Monthly plan", "Materials", "Inspection"}), v))
	}
	lines = append(lines, "", fmt.Sprintf("%-40s %10.2f", "Total due", total), "", "Payment within 14 days. Thank you for your business.")

	var content strings.Builder
	content.WriteString("BT /F1 11 Tf 14 TL 72 760 Td\n")
	for _, l := range lines {
		content.WriteString("(" + pdfText(l) + ") Tj T*\n")
	}
	content.WriteString("ET\n")

	objs := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Contents 4 0 R /Resources << /Font << /F1 5 0 R >> >> >>",
		fmt.Sprintf("<< /Length %d >>\nstream\n%sendstream", content.Len(), content.String()),
		"<< /Type /Font /Subtype /Type1 /BaseFont /Courier >>",
		fmt.Sprintf("<< /Title (%s) /Author (%s) /Producer (%s) /CreationDate (D:%s) >>",
			pdfText("Invoice"), pdfText(shop), pdfText(pick([]string{"Microsoft: Print To PDF", "Skia/PDF m120", "macOS Version 14.4 Quartz PDFContext"})),
			when.UTC().Format("20060102150405")+"Z"),
	}
	var b bytes.Buffer
	b.WriteString("%PDF-1.4\n%\xe2\xe3\xcf\xd3\n")
	offsets := make([]int, len(objs))
	for i, o := range objs {
		offsets[i] = b.Len()
		fmt.Fprintf(&b, "%d 0 obj\n%s\nendobj\n", i+1, o)
	}
	xref := b.Len()
	fmt.Fprintf(&b, "xref\n0 %d\n0000000000 65535 f \n", len(objs)+1)
	for _, off := range offsets {
		fmt.Fprintf(&b, "%010d 00000 n \n", off)
	}
	fmt.Fprintf(&b, "trailer\n<< /Size %d /Root 1 0 R /Info %d 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objs)+1, len(objs), xref)
	return b.Bytes()
}

// genJPEG is a photo: a landscape's sky, hills and grass, with the grain a
// phone camera leaves.
func genJPEG(*Gen) []byte {
	w, h := 1024, 768
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	sky := [2]color.RGBA{{70 + uint8(rint(40)), 130 + uint8(rint(40)), 200 + uint8(rint(40)), 255}, {200, 220, 235, 255}}
	ground := [2]color.RGBA{{60 + uint8(rint(40)), 110 + uint8(rint(40)), 40 + uint8(rint(30)), 255}, {30, 60, 25, 255}}
	phase, amp, freq := float64(rint(628))/100, float64(30+rint(50)), 2+float64(rint(300))/100
	horizon := h/2 + rint(h/6)
	mix := func(a, b color.RGBA, t float64) (float64, float64, float64) {
		return float64(a.R) + (float64(b.R)-float64(a.R))*t, float64(a.G) + (float64(b.G)-float64(a.G))*t, float64(a.B) + (float64(b.B)-float64(a.B))*t
	}
	noise := randBytes(w * h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			line := float64(horizon) + amp*math.Sin(phase+freq*float64(x)/float64(w)*math.Pi)
			var r, gg, b float64
			if float64(y) < line {
				r, gg, b = mix(sky[0], sky[1], float64(y)/line)
			} else {
				r, gg, b = mix(ground[0], ground[1], (float64(y)-line)/(float64(h)-line+1))
			}
			n := float64(noise[y*w+x]%16) - 8
			clamp := func(v float64) uint8 { return uint8(math.Max(0, math.Min(255, v+n))) }
			img.SetRGBA(x, y, color.RGBA{clamp(r), clamp(gg), clamp(b), 255})
		}
	}
	var buf bytes.Buffer
	if jpeg.Encode(&buf, img, &jpeg.Options{Quality: 85}) != nil {
		return nil
	}
	return buf.Bytes()
}
