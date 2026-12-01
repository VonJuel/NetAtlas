package report

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode"

	"netatlas/internal/storage"
)

var columns = []struct {
	label string
	width int
}{
	{"№", 520}, {"IP адрес", 1900}, {"Имя устройства", 3000},
	{"Категория", 2500}, {"Метод", 1800},
	{"Первый отклик", 2700}, {"Последний отклик", 2700},
}

// BuildDOCX creates an inventory snapshot without changing the database.
func BuildDOCX(devices []storage.Device, organization string, generated time.Time) ([]byte, error) {
	var output bytes.Buffer
	archive := zip.NewWriter(&output)
	parts := []struct{ name, body string }{
		{"[Content_Types].xml", contentTypes},
		{"_rels/.rels", rootRelationships},
		{"docProps/core.xml", coreProperties(generated)},
		{"docProps/app.xml", appProperties},
		{"word/_rels/document.xml.rels", documentRelationships},
		{"word/styles.xml", styles},
		{"word/document.xml", document(devices, organization, generated)},
	}
	for _, part := range parts {
		file, err := archive.Create(part.name)
		if err != nil {
			return nil, err
		}
		if _, err = file.Write([]byte(part.body)); err != nil {
			return nil, err
		}
	}
	if err := archive.Close(); err != nil {
		return nil, err
	}
	return output.Bytes(), nil
}

func document(devices []storage.Device, organization string, generated time.Time) string {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?><w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body>`)
	writeParagraph(&b, "Title", "Инвентаризация сетевых устройств")
	writeParagraph(&b, "Normal", "По состоянию на "+generated.Format("02.01.2006 15:04 MST"))
	if org := clean(organization, 100); org != "" {
		writeParagraph(&b, "Normal", "Организация  "+org)
	}
	writeParagraph(&b, "Normal", "Документ сформирован по данным NetAtlas. В таблицу включены устройства, обнаруженные хотя бы один раз. Время последнего отклика не подтверждает доступность устройства в момент формирования документа.")
	writeParagraph(&b, "Heading1", "Сводка")
	named := 0
	for _, d := range devices {
		if strings.TrimSpace(d.Hostname) != "" {
			named++
		}
	}
	writeParagraph(&b, "Normal", fmt.Sprintf("Устройств в реестре: %d. С определённым именем: %d.", len(devices), named))
	writeParagraph(&b, "Heading1", "Реестр устройств")
	if len(devices) == 0 {
		writeParagraph(&b, "Normal", "На момент формирования документа обнаруженных устройств нет.")
	} else {
		writeTable(&b, devices, generated.Location())
	}
	writeParagraph(&b, "Heading1", "Состав данных")
	writeParagraph(&b, "Normal", "Имя устройства получено через обратное DNS разрешение, если оно доступно. Категория может быть не определена. MAC адрес, производитель, модель, операционная система и версия прошивки текущим этапом сканирования не собираются.")
	b.WriteString(`<w:sectPr><w:pgSz w:w="16838" w:h="11906" w:orient="landscape"/><w:pgMar w:top="850" w:right="850" w:bottom="850" w:left="850" w:header="425" w:footer="425"/></w:sectPr></w:body></w:document>`)
	return b.String()
}

func writeParagraph(b *strings.Builder, style, value string) {
	b.WriteString(`<w:p><w:pPr><w:pStyle w:val="` + style + `"/></w:pPr>`)
	writeRun(b, value, false, false)
	b.WriteString(`</w:p>`)
}

func writeTable(b *strings.Builder, devices []storage.Device, location *time.Location) {
	b.WriteString(`<w:tbl><w:tblPr><w:tblW w:w="15120" w:type="dxa"/><w:tblLayout w:type="fixed"/><w:tblBorders><w:top w:val="single" w:sz="4" w:color="CBD5DF"/><w:left w:val="single" w:sz="4" w:color="CBD5DF"/><w:bottom w:val="single" w:sz="4" w:color="CBD5DF"/><w:right w:val="single" w:sz="4" w:color="CBD5DF"/><w:insideH w:val="single" w:sz="4" w:color="E1E7ED"/><w:insideV w:val="single" w:sz="4" w:color="E1E7ED"/></w:tblBorders><w:tblCellMar><w:top w:w="90" w:type="dxa"/><w:left w:w="90" w:type="dxa"/><w:bottom w:w="90" w:type="dxa"/><w:right w:w="90" w:type="dxa"/></w:tblCellMar></w:tblPr><w:tblGrid>`)
	for _, column := range columns {
		b.WriteString(`<w:gridCol w:w="` + strconv.Itoa(column.width) + `"/>`)
	}
	b.WriteString(`</w:tblGrid><w:tr><w:trPr><w:tblHeader w:val="true"/></w:trPr>`)
	for _, column := range columns {
		writeCell(b, column.width, column.label, true, false)
	}
	b.WriteString(`</w:tr>`)
	for i, d := range devices {
		b.WriteString(`<w:tr><w:trPr><w:cantSplit/></w:trPr>`)
		values := []string{strconv.Itoa(i + 1), known(d.IP), known(d.Hostname), deviceType(d.Type), methods(d.Methods), formatTime(d.FirstSeen, location), formatTime(d.LastSeen, location)}
		for j, value := range values {
			writeCell(b, columns[j].width, value, false, i%2 == 1)
		}
		b.WriteString(`</w:tr>`)
	}
	b.WriteString(`</w:tbl>`)
}

func writeCell(b *strings.Builder, width int, value string, header, alternate bool) {
	b.WriteString(`<w:tc><w:tcPr><w:tcW w:w="` + strconv.Itoa(width) + `" w:type="dxa"/>`)
	if header {
		b.WriteString(`<w:shd w:fill="E8EEF4"/>`)
	} else if alternate {
		b.WriteString(`<w:shd w:fill="F7F9FB"/>`)
	}
	b.WriteString(`</w:tcPr><w:p><w:pPr><w:spacing w:before="0" w:after="0"/></w:pPr>`)
	writeRun(b, clean(value, 120), header, true)
	b.WriteString(`</w:p></w:tc>`)
}

func writeRun(b *strings.Builder, value string, bold, small bool) {
	b.WriteString(`<w:r>`)
	if bold || small {
		b.WriteString(`<w:rPr>`)
		if bold {
			b.WriteString(`<w:b/>`)
		}
		if small {
			b.WriteString(`<w:sz w:val="18"/>`)
		}
		b.WriteString(`</w:rPr>`)
	}
	b.WriteString(`<w:t xml:space="preserve">`)
	_ = xml.EscapeText(b, []byte(clean(value, 500)))
	b.WriteString(`</w:t></w:r>`)
}

func known(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return "Не определено"
	}
	return value
}

func deviceType(value string) string {
	if value == "" || value == "Unknown Device" {
		return "Не определено"
	}
	return value
}

func methods(value string) string {
	if value == "" {
		return "Не определено"
	}
	return strings.ToUpper(strings.ReplaceAll(value, ",", ", "))
}

func formatTime(value string, location *time.Location) string {
	parsed, err := time.Parse(time.RFC3339Nano, value)
	if err != nil {
		return "Не определено"
	}
	return parsed.In(location).Format("02.01.2006 15:04")
}

func clean(value string, maxRunes int) string {
	var b strings.Builder
	count := 0
	for _, r := range value {
		if count >= maxRunes {
			break
		}
		if unicode.IsControl(r) {
			r = ' '
		}
		b.WriteRune(r)
		count++
	}
	return strings.TrimSpace(b.String())
}

func coreProperties(generated time.Time) string {
	return `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><cp:coreProperties xmlns:cp="http://schemas.openxmlformats.org/package/2006/metadata/core-properties" xmlns:dc="http://purl.org/dc/elements/1.1/" xmlns:dcterms="http://purl.org/dc/terms/" xmlns:dcmitype="http://purl.org/dc/dcmitype/" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"><dc:title>Инвентаризация сетевых устройств</dc:title><dc:creator>NetAtlas</dc:creator><dcterms:created xsi:type="dcterms:W3CDTF">` + generated.UTC().Format(time.RFC3339) + `</dcterms:created></cp:coreProperties>`
}

const contentTypes = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/><Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/><Override PartName="/word/styles.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.styles+xml"/><Override PartName="/docProps/core.xml" ContentType="application/vnd.openxmlformats-package.core-properties+xml"/><Override PartName="/docProps/app.xml" ContentType="application/vnd.openxmlformats-officedocument.extended-properties+xml"/></Types>`
const rootRelationships = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="word/document.xml"/><Relationship Id="rId2" Type="http://schemas.openxmlformats.org/package/2006/relationships/metadata/core-properties" Target="docProps/core.xml"/><Relationship Id="rId3" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/extended-properties" Target="docProps/app.xml"/></Relationships>`
const documentRelationships = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/styles" Target="styles.xml"/></Relationships>`
const appProperties = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><Properties xmlns="http://schemas.openxmlformats.org/officeDocument/2006/extended-properties" xmlns:vt="http://schemas.openxmlformats.org/officeDocument/2006/docPropsVTypes"><Application>NetAtlas</Application></Properties>`
const styles = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><w:styles xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:docDefaults><w:rPrDefault><w:rPr><w:rFonts w:ascii="Arial" w:hAnsi="Arial" w:eastAsia="Arial"/><w:sz w:val="20"/><w:color w:val="1E2935"/></w:rPr></w:rPrDefault></w:docDefaults><w:style w:type="paragraph" w:default="1" w:styleId="Normal"><w:name w:val="Normal"/><w:pPr><w:spacing w:after="130" w:line="270" w:lineRule="auto"/></w:pPr></w:style><w:style w:type="paragraph" w:styleId="Title"><w:name w:val="Title"/><w:basedOn w:val="Normal"/><w:pPr><w:spacing w:after="180"/></w:pPr><w:rPr><w:b/><w:sz w:val="34"/><w:color w:val="172432"/></w:rPr></w:style><w:style w:type="paragraph" w:styleId="Heading1"><w:name w:val="heading 1"/><w:basedOn w:val="Normal"/><w:pPr><w:keepNext/><w:spacing w:before="210" w:after="110"/></w:pPr><w:rPr><w:b/><w:sz w:val="24"/><w:color w:val="243B53"/></w:rPr></w:style></w:styles>`
