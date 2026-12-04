package currency

import (
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"

	"golang.org/x/text/encoding/htmlindex"
)

type currencyRates struct {
	XMLName xml.Name   `xml:"ValCurs"`
	Items   []Currency `xml:"Valute"`
}

func ReadXML(path string) ([]Currency, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("read XML file %q: %w", path, err)
	}
	defer file.Close()

	decoder := xml.NewDecoder(file)
	decoder.CharsetReader = readXMLCharset

	rates := currencyRates{Items: []Currency{}}
	if err := decoder.Decode(&rates); err != nil {
		return nil, fmt.Errorf("decode XML file %q: %w", path, err)
	}

	for index := range rates.Items {
		item := &rates.Items[index]
		item.CharCode = strings.TrimSpace(item.CharCode)
		if item.Value == nil {
			return nil, fmt.Errorf("decode XML file %q: missing Value for currency %q", path, item.CharCode)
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
