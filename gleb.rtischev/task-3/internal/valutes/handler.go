package valutes

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"golang.org/x/net/html/charset"
)

var (
	ErrBadEncoding = errors.New("unsupported XML encoding")
	ErrExtraData   = errors.New("unexpected data found after document end")
	ErrInvalidRate = errors.New("invalid rate value")
)

const dirPermissions = 0o755

type Valute struct {
	NumCode  int     `json:"num_code"  xml:"NumCode"`
	CharCode string  `json:"char_code" xml:"CharCode"`
	Value    float64 `json:"value"     xml:"-"`
	RawValue string  `json:"-"         xml:"Value"`
}

type xmlDocument struct {
	XMLName xml.Name `xml:"ValCurs"`
	Items   []Valute `xml:"Valute"`
}

func ProcessXML(path string) ([]Valute, error) {
	fileData, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	decoder := xml.NewDecoder(bytes.NewReader(fileData))
	decoder.CharsetReader = charset.NewReaderLabel

	var doc xmlDocument

	if err := decoder.Decode(&doc); err != nil {
		return nil, fmt.Errorf("failed to decode XML: %w", err)
	}

	if err := ensureNoExtraData(decoder); err != nil {
		return nil, err
	}

	items := make([]Valute, 0, len(doc.Items))

	for idx, item := range doc.Items {
		item.CharCode = strings.TrimSpace(item.CharCode)

		normalized := strings.ReplaceAll(strings.TrimSpace(item.RawValue), ",", ".")

		val, err := strconv.ParseFloat(normalized, 64)
		if err != nil {
			return nil, fmt.Errorf("error at element %d: %w %q: %w", idx+1, ErrInvalidRate, item.RawValue, err)
		}

		if math.IsNaN(val) || math.IsInf(val, 0) {
			return nil, fmt.Errorf("error at element %d: %w %q", idx+1, ErrInvalidRate, item.RawValue)
		}

		item.Value = val
		items = append(items, item)
	}

	sort.SliceStable(items, func(i, j int) bool {
		return items[i].Value > items[j].Value
	})

	return items, nil
}

func ensureNoExtraData(dec *xml.Decoder) error {
	for {
		token, err := dec.Token()
		if errors.Is(err, io.EOF) {
			return nil
		}

		if err != nil {
			return fmt.Errorf("token parsing error: %w", err)
		}

		switch t := token.(type) {
		case xml.Comment, xml.ProcInst:
			continue
		case xml.CharData:
			if len(bytes.TrimSpace(t)) == 0 {
				continue
			}
		}

		return ErrExtraData
	}
}

func SaveJSON(path string, records []Valute) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, dirPermissions); err != nil {
		return fmt.Errorf("failed to create directory %s: %w", dir, err)
	}

	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}

	defer func() {
		_ = file.Close()
	}()

	enc := json.NewEncoder(file)
	enc.SetIndent("", "  ")

	if err := enc.Encode(records); err != nil {
		return fmt.Errorf("JSON encoding error: %w", err)
	}

	return nil
}
