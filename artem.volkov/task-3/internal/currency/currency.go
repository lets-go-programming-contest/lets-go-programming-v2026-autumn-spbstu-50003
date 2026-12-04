package currency

import (
	"encoding/xml"
	"fmt"
	"strconv"
	"strings"
)

type Currency struct {
	NumCode  int        `json:"num_code"  xml:"NumCode"`
	CharCode string     `json:"char_code" xml:"CharCode"`
	Value    *rateValue `json:"value"     xml:"Value"`
}

type rateValue float64

func (v *rateValue) UnmarshalXML(decoder *xml.Decoder, start xml.StartElement) error {
	var raw string
	if err := decoder.DecodeElement(&raw, &start); err != nil {
		return fmt.Errorf("decode %s: %w", start.Name.Local, err)
	}

	value, err := strconv.ParseFloat(strings.ReplaceAll(strings.TrimSpace(raw), ",", "."), 64)
	if err != nil {
		return fmt.Errorf("parse %s: %w", start.Name.Local, err)
	}

	*v = rateValue(value)

	return nil
}
