package converter

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"golang.org/x/net/html/charset"
)

const (
	dirPerm  = 0o755
	filePerm = 0o600
)

type ValCurs struct {
	XMLName xml.Name `xml:"ValCurs"`
	Valutes []Valute `xml:"Valute"`
}

type Valute struct {
	NumCode  int     `json:"num_code"`
	CharCode string  `json:"char_code"`
	Value    float64 `json:"value"`
}

func (v *Valute) UnmarshalXML(decoder *xml.Decoder, start xml.StartElement) error {
	var raw struct {
		NumCode  string `xml:"NumCode"`
		CharCode string `xml:"CharCode"`
		Value    string `xml:"Value"`
	}

	if err := decoder.DecodeElement(&raw, &start); err != nil {
		return fmt.Errorf("decode valute element: %w", err)
	}

	cleanNum := strings.TrimSpace(raw.NumCode)
	if cleanNum != "" {
		numCode, err := strconv.Atoi(cleanNum)
		if err != nil {
			return fmt.Errorf("parse num code: %w", err)
		}

		v.NumCode = numCode
	}

	v.CharCode = strings.TrimSpace(raw.CharCode)

	valStr := strings.ReplaceAll(strings.TrimSpace(raw.Value), ",", ".")

	valFloat, err := strconv.ParseFloat(valStr, 64)
	if err != nil {
		return fmt.Errorf("parse valute value: %w", err)
	}

	v.Value = valFloat

	return nil
}

func Process(inputPath, outputPath string) error {
	xmlBytes, err := os.ReadFile(inputPath)
	if err != nil {
		return fmt.Errorf("read input xml: %w", err)
	}

	decoder := xml.NewDecoder(bytes.NewReader(xmlBytes))
	decoder.CharsetReader = charset.NewReaderLabel

	var parsed ValCurs
	if err := decoder.Decode(&parsed); err != nil {
		return fmt.Errorf("decode xml: %w", err)
	}

	if parsed.Valutes == nil {
		parsed.Valutes = make([]Valute, 0)
	}

	sort.Slice(parsed.Valutes, func(i, j int) bool {
		return parsed.Valutes[i].Value > parsed.Valutes[j].Value
	})

	dir := filepath.Dir(outputPath)
	if err := os.MkdirAll(dir, dirPerm); err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}

	output, err := json.MarshalIndent(parsed.Valutes, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal json: %w", err)
	}

	if err := os.WriteFile(outputPath, output, filePerm); err != nil {
		return fmt.Errorf("write output file: %w", err)
	}

	return nil
}
