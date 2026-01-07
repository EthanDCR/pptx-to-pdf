package main

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"github.com/jung-kurt/gofpdf"
	"io"
	"os"
	"strings"
)

type SlideXML struct {
	XMLName xml.Name `xml:"sld"`
	Shapes  []Shape  `xml:"cSld>spTree>sp"`
}

type Shape struct {
	TextParagraphs []Paragraph `xml:"txBody>p"`
}

type Paragraph struct {
	TextRuns []string `xml:"r>t"`
}

func (*App) ConvertPptxToPdf(filedata []uint8) (err error) {
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.SetFont("Arial", "", 12)

	// 2. Open the PPTX (it's a ZIP)
	// We convert the []uint8 into a "Reader" so the zip package can read it
	zipReader, err := zip.NewReader(bytes.NewReader(filedata), int64(len(filedata)))
	if err != nil {
		return err
	}

	// 3. Look through all files in the ZIP for the slides
	for _, zipFile := range zipReader.File {
		// We only care about files like "ppt/slides/slide1.xml"
		if strings.HasPrefix(zipFile.Name, "ppt/slides/slide") && strings.HasSuffix(zipFile.Name, ".xml") {

			// Open the specific XML file
			rc, _ := zipFile.Open()
			xmlBytes, _ := io.ReadAll(rc)
			rc.Close()

			// 4. PARSE: Pour XML into our Structs
			var slideData SlideXML
			xml.Unmarshal(xmlBytes, &slideData)

			// 5. WRITE TO PDF: Add a new page for every slide we find
			pdf.AddPage()

			// Loop through the shapes we found in the XML
			for _, shape := range slideData.Shapes {
				for _, para := range shape.TextParagraphs {
					// Join the strings in the paragraph
					var lineText string
					for _, run := range para.TextRuns {
						lineText += run
					}

					if lineText != "" {
						pdf.Write(8, lineText) // 8 is the line height
						pdf.Ln(10)             // Move to next line
					}
				}
			}
		}
	}

	os.MkdirAll("./outputs", 0755)
	return pdf.OutputFileAndClose("./outputs/test-file-2.pdf")
}
