package currency

import (
	"encoding/xml"
	"os"
	"sort"
	"strconv"
	"strings"
)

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
		return nil, err
	}

	var curs valCurs
	if err := xml.Unmarshal(data, &curs); err != nil {
		return nil, err
	}

	result := make([]Currency, 0, len(curs.Valutes))
	for _, v := range curs.Valutes {
		value, err := parseValue(v.Value)
		if err != nil {
			return nil, err
		}
		result = append(result, Currency{
			NumCode:  v.NumCode,
			CharCode: v.CharCode,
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

// parseValue превращает строку вида "43,8254" в float64.
func parseValue(s string) (float64, error) {
	return strconv.ParseFloat(strings.Replace(strings.TrimSpace(s), ",", ".", 1), 64)
}
