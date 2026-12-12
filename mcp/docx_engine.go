package main

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type Block struct {
	Type        string     `json:"type"`
	Level       int        `json:"level,omitempty"`
	Text        string     `json:"text,omitempty"`
	Bold        bool       `json:"bold,omitempty"`
	Italic      bool       `json:"italic,omitempty"`
	SizeHalfPt  int        `json:"size_half_pt,omitempty"`
	Align       string     `json:"align,omitempty"`
	SpaceAfter  int        `json:"space_after,omitempty"`
	Rows        [][]string `json:"rows,omitempty"`
	ColWidths   []int      `json:"col_widths,omitempty"`
	Lines       []string   `json:"lines,omitempty"`
	Path        string     `json:"path,omitempty"`
	WidthInches float64    `json:"width_inches,omitempty"`
	Caption     string     `json:"caption,omitempty"`
}

type LintResult struct {
	OK         bool     `json:"ok"`
	Errors     []string `json:"errors"`
	Warnings   []string `json:"warnings,omitempty"`
	MediaCount int      `json:"media_count"`
	TextLength int      `json:"text_length"`
}

type BuildResult struct {
	OutputPath string      `json:"output_path"`
	SizeBytes  int64       `json:"size_bytes"`
	ImageCount int         `json:"image_count"`
	Lint       *LintResult `json:"lint"`
}

type imageRef struct {
	RID       string
	SrcPath   string
	MediaName string
}

func xmlEscape(s string) string {
	var b bytes.Buffer
	_ = xml.EscapeText(&b, []byte(s))
	return b.String()
}

func imageDimensionsEMU(path string, targetWidthInches float64) (int64, int64) {
	wPx, hPx := 1024, 576
	if f, err := os.Open(path); err == nil {
		defer f.Close()
		if cfg, _, err := image.DecodeConfig(f); err == nil && cfg.Width > 0 && cfg.Height > 0 {
			wPx = cfg.Width
			hPx = cfg.Height
		}
	}
	cx := int64(targetWidthInches * 914400.0)
	cy := int64(float64(cx) * (float64(hPx) / float64(wPx)))
	return cx, cy
}

func pText(text string, bold, italic bool, sizeHalfPt int, align string, spaceAfter int, font string) string {
	if sizeHalfPt <= 0 {
		sizeHalfPt = 24
	}
	if align == "" {
		align = "left"
	}
	if font == "" {
		font = "Times New Roman"
	}
	var rpr strings.Builder
	fmt.Fprintf(&rpr, `<w:rPr><w:rFonts w:ascii="%s" w:hAnsi="%s"/><w:sz w:val="%d"/><w:szCs w:val="%d"/>`, font, font, sizeHalfPt, sizeHalfPt)
	if bold {
		rpr.WriteString("<w:b/>")
	}
	if italic {
		rpr.WriteString("<w:i/>")
	}
	rpr.WriteString("</w:rPr>")

	ppr := fmt.Sprintf(`<w:pPr><w:jc w:val="%s"/><w:spacing w:after="%d" w:line="276" w:lineRule="auto"/></w:pPr>`, align, spaceAfter)
	return fmt.Sprintf(`<w:p>%s<w:r>%s<w:t xml:space="preserve">%s</w:t></w:r></w:p>`, ppr, rpr.String(), xmlEscape(text))
}

func pCodeBlock(lines []string) string {
	var b strings.Builder
	for _, line := range lines {
		b.WriteString(`<w:p><w:pPr><w:shd w:val="clear" w:color="auto" w:fill="F4F4F4"/>`)
		b.WriteString(`<w:spacing w:after="20" w:line="240" w:lineRule="auto"/></w:pPr>`)
		b.WriteString(`<w:r><w:rPr><w:rFonts w:ascii="Consolas" w:hAnsi="Consolas"/>`)
		b.WriteString(`<w:sz w:val="19"/><w:szCs w:val="19"/></w:rPr>`)
		fmt.Fprintf(&b, `<w:t xml:space="preserve">%s</w:t></w:r></w:p>`, xmlEscape(line))
	}
	b.WriteString(pText("", false, false, 12, "left", 60, "Times New Roman"))
	return b.String()
}

func pImage(rid string, docprID int, name string, cx, cy int64, caption string) string {
	var b strings.Builder
	b.WriteString(`<w:p><w:pPr><w:jc w:val="center"/><w:spacing w:before="100" w:after="60"/></w:pPr><w:r><w:drawing>`)
	b.WriteString(`<wp:inline distT="0" distB="0" distL="0" distR="0" xmlns:wp="http://schemas.openxmlformats.org/drawingml/2006/wordprocessingDrawing">`)
	fmt.Fprintf(&b, `<wp:extent cx="%d" cy="%d"/>`, cx, cy)
	fmt.Fprintf(&b, `<wp:docPr id="%d" name="%s"/>`, docprID, xmlEscape(name))
	b.WriteString(`<a:graphic xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main">`)
	b.WriteString(`<a:graphicData uri="http://schemas.openxmlformats.org/drawingml/2006/picture">`)
	b.WriteString(`<pic:pic xmlns:pic="http://schemas.openxmlformats.org/drawingml/2006/picture">`)
	fmt.Fprintf(&b, `<pic:nvPicPr><pic:cNvPr id="%d" name="%s"/><pic:cNvPicPr/></pic:nvPicPr>`, docprID, xmlEscape(name))
	fmt.Fprintf(&b, `<pic:blipFill><a:blip r:embed="%s" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"/><a:stretch><a:fillRect/></a:stretch></pic:blipFill>`, rid)
	fmt.Fprintf(&b, `<pic:spPr><a:xfrm><a:off x="0" y="0"/><a:ext cx="%d" cy="%d"/></a:xfrm><a:prstGeom prst="rect"><a:avLst/></a:prstGeom></pic:spPr>`, cx, cy)
	b.WriteString(`</pic:pic></a:graphicData></a:graphic></wp:inline></w:drawing></w:r></w:p>`)
	if caption != "" {
		b.WriteString(pText(caption, false, true, 20, "center", 160, "Times New Roman"))
	}
	return b.String()
}

func makeTable(rows [][]string, colWidths []int) string {
	if len(rows) == 0 {
		return ""
	}
	ncols := 0
	for _, r := range rows {
		if len(r) > ncols {
			ncols = len(r)
		}
	}
	if ncols == 0 {
		return ""
	}
	if len(colWidths) != ncols {
		colWidths = make([]int, ncols)
		w := 9000 / ncols
		for i := range colWidths {
			colWidths[i] = w
		}
	}
	totalW := 0
	for _, w := range colWidths {
		totalW += w
	}
	var b strings.Builder
	fmt.Fprintf(&b, `<w:tbl><w:tblPr><w:tblW w:w="%d" w:type="dxa"/><w:jc w:val="center"/><w:tblBorders>`, totalW)
	for _, side := range []string{"top", "left", "bottom", "right", "insideH", "insideV"} {
		fmt.Fprintf(&b, `<w:%s w:val="single" w:sz="6" w:space="0" w:color="333333"/>`, side)
	}
	b.WriteString(`</w:tblBorders></w:tblPr>`)
	for rIdx, row := range rows {
		b.WriteString("<w:tr>")
		for cIdx := 0; cIdx < ncols; cIdx++ {
			cell := ""
			if cIdx < len(row) {
				cell = row[cIdx]
			}
			shd := ""
			if rIdx == 0 {
				shd = `<w:shd w:val="clear" w:color="auto" w:fill="EEF2F7"/>`
			}
			isBold := rIdx == 0 || cIdx == 0
			fmt.Fprintf(&b, `<w:tc><w:tcPr><w:tcW w:w="%d" w:type="dxa"/>%s</w:tcPr>%s</w:tc>`,
				colWidths[cIdx], shd, pText(cell, isBold, false, 20, "center", 40, "Times New Roman"))
		}
		b.WriteString("</w:tr>")
	}
	b.WriteString("</w:tbl>")
	b.WriteString(pText("", false, false, 12, "left", 60, "Times New Roman"))
	return b.String()
}

func BuildDocx(outputPath, title, subtitle string, blocks []Block) (*BuildResult, error) {
	if err := os.MkdirAll(filepath.Dir(outputPath), 0o755); err != nil {
		return nil, err
	}

	var body strings.Builder
	if title != "" {
		body.WriteString(pText(title, true, false, 32, "center", 80, "Times New Roman"))
	}
	if subtitle != "" {
		body.WriteString(pText(subtitle, false, true, 24, "center", 200, "Times New Roman"))
	}

	var images []imageRef
	usedExts := make(map[string]bool)

	for _, blk := range blocks {
		btype := blk.Type
		if btype == "" {
			btype = "paragraph"
		}
		switch btype {
		case "heading":
			sz := 24
			if blk.Level == 1 {
				sz = 28
			} else if blk.Level == 2 {
				sz = 26
			}
			body.WriteString(pText(blk.Text, true, false, sz, "left", 80, "Times New Roman"))
		case "paragraph":
			sz := blk.SizeHalfPt
			if sz <= 0 {
				sz = 24
			}
			sa := blk.SpaceAfter
			if sa == 0 {
				sa = 80
			}
			body.WriteString(pText(blk.Text, blk.Bold, blk.Italic, sz, blk.Align, sa, "Times New Roman"))
		case "table":
			body.WriteString(makeTable(blk.Rows, blk.ColWidths))
		case "code":
			lines := blk.Lines
			if len(lines) == 0 && blk.Text != "" {
				lines = strings.Split(strings.ReplaceAll(blk.Text, "\r\n", "\n"), "\n")
			}
			body.WriteString(pCodeBlock(lines))
		case "image":
			if _, err := os.Stat(blk.Path); err != nil {
				return nil, fmt.Errorf("image not found: %s", blk.Path)
			}
			ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(blk.Path)), ".")
			if ext == "" {
				ext = "png"
			}
			if ext == "jpeg" {
				ext = "jpg"
			}
			usedExts[ext] = true
			idx := len(images) + 1
			rid := fmt.Sprintf("rId%d", idx)
			mediaName := fmt.Sprintf("image%d.%s", idx, ext)
			images = append(images, imageRef{RID: rid, SrcPath: blk.Path, MediaName: mediaName})
			wIn := blk.WidthInches
			if wIn <= 0 {
				wIn = 6.2
			}
			cx, cy := imageDimensionsEMU(blk.Path, wIn)
			body.WriteString(pImage(rid, idx, mediaName, cx, cy, blk.Caption))
		}
	}

	documentXML := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
		`<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main" ` +
		`xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships">` +
		`<w:body>` + body.String() +
		`<w:sectPr><w:pgSz w:w="11906" w:h="16838"/>` +
		`<w:pgMar w:top="1134" w:right="1134" w:bottom="1134" w:left="1134"/></w:sectPr>` +
		`</w:body></w:document>`

	var extDefaults strings.Builder
	extDefaults.WriteString(`<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>`)
	extDefaults.WriteString(`<Default Extension="xml" ContentType="application/xml"/>`)
	if usedExts["png"] {
		extDefaults.WriteString(`<Default Extension="png" ContentType="image/png"/>`)
	}
	if usedExts["jpg"] {
		extDefaults.WriteString(`<Default Extension="jpg" ContentType="image/jpeg"/>`)
	}

	contentTypes := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
		`<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">` +
		extDefaults.String() +
		`<Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/>` +
		`</Types>`

	rootRels := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
		`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
		`<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="word/document.xml"/>` +
		`</Relationships>`

	var relsEntries strings.Builder
	for _, img := range images {
		fmt.Fprintf(&relsEntries, `<Relationship Id="%s" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/image" Target="media/%s"/>`, img.RID, img.MediaName)
	}
	docRels := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
		`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
		relsEntries.String() + `</Relationships>`

	outFile, err := os.Create(outputPath)
	if err != nil {
		return nil, err
	}
	zw := zip.NewWriter(outFile)

	writeEntry := func(name, content string) error {
		w, err := zw.Create(name)
		if err != nil {
			return err
		}
		_, err = w.Write([]byte(content))
		return err
	}

	if err := writeEntry("[Content_Types].xml", contentTypes); err != nil {
		_ = zw.Close()
		_ = outFile.Close()
		return nil, err
	}
	if err := writeEntry("_rels/.rels", rootRels); err != nil {
		_ = zw.Close()
		_ = outFile.Close()
		return nil, err
	}
	if err := writeEntry("word/document.xml", documentXML); err != nil {
		_ = zw.Close()
		_ = outFile.Close()
		return nil, err
	}
	if err := writeEntry("word/_rels/document.xml.rels", docRels); err != nil {
		_ = zw.Close()
		_ = outFile.Close()
		return nil, err
	}
	for _, img := range images {
		src, err := os.Open(img.SrcPath)
		if err != nil {
			_ = zw.Close()
			_ = outFile.Close()
			return nil, err
		}
		w, err := zw.Create("word/media/" + img.MediaName)
		if err != nil {
			_ = src.Close()
			_ = zw.Close()
			_ = outFile.Close()
			return nil, err
		}
		if _, err := io.Copy(w, src); err != nil {
			_ = src.Close()
			_ = zw.Close()
			_ = outFile.Close()
			return nil, err
		}
		_ = src.Close()
	}

	if err := zw.Close(); err != nil {
		_ = outFile.Close()
		return nil, err
	}
	if err := outFile.Close(); err != nil {
		return nil, err
	}

	info, err := os.Stat(outputPath)
	if err != nil {
		return nil, err
	}
	return &BuildResult{
		OutputPath: outputPath,
		SizeBytes:  info.Size(),
		ImageCount: len(images),
		Lint:       LintDocx(outputPath),
	}, nil
}

func LintDocx(docxPath string) *LintResult {
	res := &LintResult{OK: false, Errors: []string{}}
	zr, err := zip.OpenReader(docxPath)
	if err != nil {
		res.Errors = append(res.Errors, fmt.Sprintf("Cannot open docx: %v", err))
		return res
	}
	defer zr.Close()

	var docBytes []byte
	for _, f := range zr.File {
		if strings.HasPrefix(f.Name, "word/media/") {
			res.MediaCount++
		}
		if f.Name == "word/document.xml" {
			rc, err := f.Open()
			if err != nil {
				res.Errors = append(res.Errors, fmt.Sprintf("Cannot read document.xml: %v", err))
				return res
			}
			docBytes, err = io.ReadAll(rc)
			_ = rc.Close()
			if err != nil {
				res.Errors = append(res.Errors, fmt.Sprintf("Cannot read document.xml: %v", err))
				return res
			}
		}
	}
	if docBytes == nil {
		res.Errors = append(res.Errors, "Missing word/document.xml")
		return res
	}

	dec := xml.NewDecoder(bytes.NewReader(docBytes))
	var textBuf strings.Builder
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			res.Errors = append(res.Errors, fmt.Sprintf("Invalid XML: %v", err))
			return res
		}
		if cd, ok := tok.(xml.CharData); ok {
			textBuf.Write(cd)
		}
	}

	text := textBuf.String()
	res.TextLength = len([]rune(text))
	if strings.Contains(text, ";") {
		res.Errors = append(res.Errors, "Found forbidden semicolon ';' in document text")
	}
	if strings.Contains(text, "•") {
		res.Errors = append(res.Errors, "Found forbidden bullet '•' in document text")
	}
	if strings.Contains(text, "—") {
		res.Errors = append(res.Errors, "Found forbidden em-dash '—' in document text")
	}
	lowerText := strings.ToLower(text)
	aiCliches := []string{
		"trong bối cảnh",
		"đóng vai trò then chốt",
		"không chỉ",
		"nhìn chung",
		"tóm lại",
		"cải thiện rõ rệt",
		"nổi bật nhất là",
		"xuất sắc nhất",
		"có thể thấy rằng",
	}
	for _, phrase := range aiCliches {
		if strings.Contains(lowerText, phrase) {
			res.Warnings = append(res.Warnings, fmt.Sprintf("AI-style phrase detected: %q", phrase))
		}
	}
	res.OK = len(res.Errors) == 0
	return res
}
