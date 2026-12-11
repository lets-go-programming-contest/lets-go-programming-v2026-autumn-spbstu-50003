package currency

import (
	"encoding/xml"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"

	"golang.org/x/net/html/charset"
)

const floatBitSize = 64

// Rate — курс валюты: в XML строка с запятой ("92,5"), в JSON число.
type Rate float64

func (r *Rate) UnmarshalText(text []byte) error {
	raw := strings.ReplaceAll(strings.TrimSpace(string(text)), ",", ".")

	value, err := strconv.ParseFloat(raw, floatBitSize)
	if err != nil {
		return fmt.Errorf("parse value %q: %w", text, err)
	}

	*r = Rate(value)

	return nil
}

// Currency — единая структура для XML и JSON (два набора тегов).
type Currency struct {
	NumCode  int    `json:"num_code"  xml:"NumCode"`
	CharCode string `json:"char_code" xml:"CharCode"`
	Value    Rate   `json:"value"     xml:"Value"`
}

type valCurs struct {
	XMLName xml.Name   `xml:"ValCurs"`
	Valutes []Currency `xml:"Valute"`
}

func ReadXML(path string) ([]Currency, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open input file: %w", err)
	}

	decoder := xml.NewDecoder(file)
	decoder.CharsetReader = charset.NewReaderLabel

	var curs valCurs

	decodeErr := decoder.Decode(&curs)
	closeErr := file.Close()

	if decodeErr != nil {
		return nil, fmt.Errorf("decode xml: %w", decodeErr)
	}

	if closeErr != nil {
		return nil, fmt.Errorf("close input file: %w", closeErr)
	}

	for i := range curs.Valutes {
		curs.Valutes[i].CharCode = strings.TrimSpace(curs.Valutes[i].CharCode)
	}

	return curs.Valutes, nil
}

func SortByValueDesc(currencies []Currency) {
	sort.SliceStable(currencies, func(i, j int) bool {
		return currencies[i].Value > currencies[j].Value
	})
}
