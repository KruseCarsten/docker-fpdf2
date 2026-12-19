package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"codeberg.org/go-pdf/fpdf"
)

func main() {
	inputFile := flag.String("in", "ppc_settings.json", "Pfad zur Eingabe-JSON-Datei")
	outputFile := flag.String("out", "", "Pfad zur Ausgabe-PDF-Datei (Standard: <input>.pdf)")
	title := flag.String("title", "Configuration Report", "Titel des PDF-Dokuments")
	flag.Parse()

	// Erlaubt auch den direkten Aufruf ohne Flag: json2pdf meine_datei.json
	if flag.NArg() > 0 {
		*inputFile = flag.Arg(0)
	}

	// Standard-Ausgabename ableiten, falls -out nicht angegeben wurde
	if *outputFile == "" {
		ext := filepath.Ext(*inputFile)
		base := strings.TrimSuffix(*inputFile, ext)
		*outputFile = base + ".pdf"
	}

	// JSON-Datei einlesen
	rawBytes, err := os.ReadFile(*inputFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Fehler beim Lesen der Datei '%s': %v\n", *inputFile, err)
		os.Exit(1)
	}

	var data any
	if err := json.Unmarshal(rawBytes, &data); err != nil {
		fmt.Fprintf(os.Stderr, "Ungültiges JSON in '%s': %v\n", *inputFile, err)
		os.Exit(1)
	}

	// PDF initialisieren
	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.SetMargins(15, 20, 15)
	pdf.SetAutoPageBreak(true, 20)

	// Kopf- und Fußzeile
	pdf.SetHeaderFunc(func() {
		pdf.SetFont("Helvetica", "B", 14)
		pdf.SetTextColor(30, 41, 59)
		pdf.CellFormat(0, 8, *title, "", 1, "L", false, 0, "")

		pdf.SetFont("Helvetica", "", 9)
		pdf.SetTextColor(100, 116, 139)
		meta := fmt.Sprintf("Quelle: %s  |  Erstellt: %s", filepath.Base(*inputFile), time.Now().Format("02.01.2006 15:04"))
		pdf.CellFormat(0, 5, meta, "B", 1, "L", false, 0, "")
		pdf.Ln(5)
	})

	pdf.SetFooterFunc(func() {
		pdf.SetY(-15)
		pdf.SetFont("Helvetica", "I", 8)
		pdf.SetTextColor(148, 163, 184)
		pdf.CellFormat(0, 10, fmt.Sprintf("Seite %d", pdf.PageNo()), "", 0, "R", false, 0, "")
	})

	pdf.AddPage()

	// JSON-Inhalt rekursiv rendern
	renderNode(pdf, data, 0)

	// PDF speichern
	if err := pdf.OutputFileAndClose(*outputFile); err != nil {
		fmt.Fprintf(os.Stderr, "Fehler beim Schreiben der PDF '%s': %v\n", *outputFile, err)
		os.Exit(1)
	}

	fmt.Printf("PDF erfolgreich erstellt: %s\n", *outputFile)
}

func renderNode(pdf *fpdf.Fpdf, node any, indent int) {
	leftMargin := 15.0 + float64(indent*5)
	pdf.SetX(leftMargin)

	switch v := node.(type) {
	case map[string]any:
		// Keys sortieren für konsistente Ausgabe
		keys := make([]string, 0, len(v))
		for k := range v {
			keys = append(keys, k)
		}
		sort.Strings(keys)

		for _, k := range keys {
			val := v[k]
			pdf.SetX(leftMargin)

			switch child := val.(type) {
			case map[string]any:
				pdf.Ln(2)
				pdf.SetFont("Helvetica", "B", 11)
				pdf.SetTextColor(15, 23, 42)
				pdf.CellFormat(0, 7, k, "", 1, "L", false, 0, "")
				renderNode(pdf, child, indent+1)

			case []any:
				pdf.Ln(2)
				pdf.SetFont("Helvetica", "B", 11)
				pdf.SetTextColor(15, 23, 42)
				pdf.CellFormat(0, 7, fmt.Sprintf("%s (%d Einträge)", k, len(child)), "", 1, "L", false, 0, "")
				renderNode(pdf, child, indent+1)

			default:
				pdf.SetFont("Helvetica", "B", 10)
				pdf.SetTextColor(51, 65, 85)
				pdf.CellFormat(65, 6, k+":", "", 0, "L", false, 0, "")

				pdf.SetFont("Helvetica", "", 10)
				pdf.SetTextColor(15, 23, 42)
				pdf.MultiCell(0, 6, fmt.Sprintf("%v", child), "", "L", false)
			}
		}

	case []any:
		for i, item := range v {
			pdf.SetX(leftMargin)
			pdf.SetFont("Helvetica", "I", 9)
			pdf.SetTextColor(100, 116, 139)
			pdf.CellFormat(0, 5, fmt.Sprintf("[%d]", i+1), "", 1, "L", false, 0, "")
			renderNode(pdf, item, indent+1)
		}

	default:
		pdf.SetFont("Helvetica", "", 10)
		pdf.SetTextColor(15, 23, 42)
		pdf.MultiCell(0, 6, fmt.Sprintf("%v", v), "", "L", false)
	}
}
