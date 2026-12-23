package currency

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"

	"golang.org/x/text/encoding/charmap"
)

const windows1251 = "windows-1251"

// ErrUnsupportedCharset возвращается, если XML объявил неожиданную кодировку.
var ErrUnsupportedCharset = errors.New("unsupported charset")

// valCurs соответствует корневому элементу <ValCurs> в XML ЦБ РФ.
type valCurs struct {
	Valutes []valute `xml:"Valute"`
}

// valute соответствует элементу <Valute>.
type valute struct {
	NumCode  int    `xml:"NumCode"`
	CharCode string `xml:"CharCode"`
	Value    string `xml:"Value"` // число с запятой, например "43,8254"
}

// LoadFromXML читает файл по пути path и возвращает валюты,
// отсортированные по убыванию значения.
func LoadFromXML(path string) ([]Currency, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read input file: %w", err)
	}

	currencies, err := parseXML(data)
	if err != nil {
		return nil, fmt.Errorf("parse xml: %w", err)
	}

	return currencies, nil
}

// parseXML декодирует XML с учётом объявленной кодировки и сортирует валюты.
func parseXML(data []byte) ([]Currency, error) {
	decoder := xml.NewDecoder(bytes.NewReader(data))
	decoder.CharsetReader = charsetReader

	var curs valCurs
	if err := decoder.Decode(&curs); err != nil {
		return nil, fmt.Errorf("decode xml: %w", err)
	}

	result := make([]Currency, 0, len(curs.Valutes))

	for _, entry := range curs.Valutes {
		value, err := parseValue(entry.Value)
		if err != nil {
			return nil, fmt.Errorf("parse value: %w", err)
		}

		result = append(result, Currency{
			NumCode:  entry.NumCode,
			CharCode: entry.CharCode,
			Value:    value,
		})
	}

	sort.Slice(result, func(i, j int) bool {
		if result[i].Value == result[j].Value {
			return result[i].NumCode < result[j].NumCode
		}

		return result[i].Value > result[j].Value
	})

	return result, nil
}

// charsetReader возвращает ридер, конвертирующий байты из windows-1251 в UTF-8.
func charsetReader(charset string, input io.Reader) (io.Reader, error) {
	if charset == windows1251 {
		return charmap.Windows1251.NewDecoder().Reader(input), nil
	}

	return nil, fmt.Errorf("charsetReader: %w", ErrUnsupportedCharset)
}

// parseValue превращает строку вида "43,8254" в float64.
func parseValue(raw string) (float64, error) {
	normalized := strings.Replace(strings.TrimSpace(raw), ",", ".", 1)

	value, err := strconv.ParseFloat(normalized, 64)
	if err != nil {
		return 0, fmt.Errorf("parse float %q: %w", normalized, err)
	}

	return value, nil
}
