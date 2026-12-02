package converter

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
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

func (v *Valute) UnmarshalXML(d *xml.Decoder, start xml.StartElement) error {
	var raw struct {
		NumCode  string `xml:"NumCode"`
		CharCode string `xml:"CharCode"`
		Value    string `xml:"Value"`
	}

	if err := d.DecodeElement(&raw, &start); err != nil {
		return err
	}

	cleanNum := strings.TrimSpace(raw.NumCode)
	if cleanNum != "" {
		num, err := strconv.Atoi(cleanNum)
		if err != nil {
			return err
		}
		v.NumCode = num
	}

	v.CharCode = strings.TrimSpace(raw.CharCode)

	valStr := strings.ReplaceAll(strings.TrimSpace(raw.Value), ",", ".")
	val, err := strconv.ParseFloat(valStr, 64)
	if err != nil {
		return err
	}
	v.Value = val

	return nil
}

func Process(inputPath, outputPath string) error {
	xmlBytes, err := os.ReadFile(inputPath)
	if err != nil {
		return err
	}

	decoder := xml.NewDecoder(bytes.NewReader(xmlBytes))
	decoder.CharsetReader = charset.NewReaderLabel

	var parsed ValCurs
	if err := decoder.Decode(&parsed); err != nil {
		return err
	}

	sort.Slice(parsed.Valutes, func(i, j int) bool {
		return parsed.Valutes[i].Value > parsed.Valutes[j].Value
	})

	dir := filepath.Dir(outputPath)
	if err := os.MkdirAll(dir, dirPerm); err != nil {
		return err
	}

	output, err := json.MarshalIndent(parsed.Valutes, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(outputPath, output, filePerm)
}
