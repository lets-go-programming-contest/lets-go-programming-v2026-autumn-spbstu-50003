package currency

import (
	"bytes"
	"cmp"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/text/encoding/charmap"
)

const (
	dirPerm  = 0o755
	filePerm = 0o600
)

type ValCurs struct {
	XMLName    xml.Name   `xml:"ValCurs"`
	Currencies []Currency `xml:"Valute"`
}

type Currency struct {
	NumCode  int     `json:"num_code"  xml:"NumCode"`
	CharCode string  `json:"char_code" xml:"CharCode"`
	Value    float64 `json:"value"     xml:"Value"`
}

func (c *Currency) UnmarshalXML(decoder *xml.Decoder, start xml.StartElement) error {
	var raw struct {
		NumCode  string `xml:"NumCode"`
		CharCode string `xml:"CharCode"`
		Value    string `xml:"Value"`
	}

	if err := decoder.DecodeElement(&raw, &start); err != nil {
		return fmt.Errorf("decode valute element: %w", err)
	}

	trimmedNum := strings.TrimSpace(raw.NumCode)
	if trimmedNum != "" {
		num, err := strconv.Atoi(trimmedNum)
		if err != nil {
			return fmt.Errorf("parse num code: %w", err)
		}

		c.NumCode = num
	}

	normalizedVal := strings.ReplaceAll(strings.TrimSpace(raw.Value), ",", ".")

	rate, err := strconv.ParseFloat(normalizedVal, 64)
	if err != nil {
		return fmt.Errorf("parse currency value: %w", err)
	}

	c.CharCode = strings.TrimSpace(raw.CharCode)
	c.Value = rate

	return nil
}

func ParseXML(path string) ([]Currency, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read xml file: %w", err)
	}

	decoder := xml.NewDecoder(bytes.NewReader(data))
	decoder.CharsetReader = func(charset string, reader io.Reader) (io.Reader, error) {
		if strings.EqualFold(charset, "windows-1251") {
			return charmap.Windows1251.NewDecoder().Reader(reader), nil
		}

		return reader, nil
	}

	var doc ValCurs
	if err := decoder.Decode(&doc); err != nil {
		return nil, fmt.Errorf("decode xml document: %w", err)
	}

	if doc.Currencies == nil {
		return []Currency{}, nil
	}

	return doc.Currencies, nil
}

func SortByValueDesc(items []Currency) {
	slices.SortFunc(items, func(first, second Currency) int {
		return cmp.Compare(second.Value, first.Value)
	})
}

func SaveJSON(path string, items []Currency) error {
	if err := os.MkdirAll(filepath.Dir(path), dirPerm); err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}

	encoded, err := json.MarshalIndent(items, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal currencies to json: %w", err)
	}

	if err := os.WriteFile(path, encoded, filePerm); err != nil {
		return fmt.Errorf("write json file: %w", err)
	}

	return nil
}
