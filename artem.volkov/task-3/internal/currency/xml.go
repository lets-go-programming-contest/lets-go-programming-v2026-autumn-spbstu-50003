package currency

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"

	"golang.org/x/text/encoding/htmlindex"
)

var errMissingValue = errors.New("missing Value")

type currencyRates struct {
	XMLName xml.Name   `xml:"ValCurs"`
	Items   []Currency `xml:"Valute"`
}

func ReadXML(path string) ([]Currency, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read XML file %q: %w", path, err)
	}

	decoder := xml.NewDecoder(bytes.NewReader(data))
	decoder.CharsetReader = readXMLCharset

	var rates currencyRates
	if err := decoder.Decode(&rates); err != nil {
		return nil, fmt.Errorf("decode XML file %q: %w", path, err)
	}

	if len(rates.Items) == 0 {
		return []Currency{}, nil
	}

	for index := range rates.Items {
		item := &rates.Items[index]
		item.CharCode = strings.TrimSpace(item.CharCode)

		if item.Value == nil {
			return nil, fmt.Errorf("decode XML file %q: currency %q: %w", path, item.CharCode, errMissingValue)
		}
	}

	sort.Slice(rates.Items, func(i, j int) bool {
		return *rates.Items[i].Value > *rates.Items[j].Value
	})

	return rates.Items, nil
}

func readXMLCharset(label string, input io.Reader) (io.Reader, error) {
	encoding, err := htmlindex.Get(label)
	if err != nil {
		return nil, fmt.Errorf("lookup XML encoding %q: %w", label, err)
	}

	return encoding.NewDecoder().Reader(input), nil
}
