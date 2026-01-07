package main

import (
	"encoding/xml"
	"fmt"
	"github.com/jung-kurt/gofpdf"
	"os"
)

type Paragraph struct {
	TextRuns []string `xml:"r>t"`
}

func (*App) ConvertPptxToPdf(filedata []uint8) (err error) {

	err = os.MkdirAll("./outputs", 0755)
	if err != nil {
		fmt.Printf("error creating / finding outputs directory")
		return err
	}

	fmt.Printf("file bytes: \n %v", filedata)

	fileName := "test-file-1"
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.AddPage()
	pdf.SetFont("Arial", "B", 16)
	pdf.MoveTo(10, 10)
	pdf.Write(10, "some text here, height: 10")
	fullPath := fmt.Sprintf("./outputs/%s", fileName)
	pdf.OutputFileAndClose(fullPath)
	return nil
}
