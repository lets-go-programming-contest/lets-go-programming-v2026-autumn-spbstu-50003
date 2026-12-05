package writer

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/winkttt/task-3/internal/rates"
)

const (
	dirMode    = 0o755
	jsonIndent = "  "
)

func SaveJSON(path string, currencies []rates.Currency) error {
	if err := os.MkdirAll(filepath.Dir(path), dirMode); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("failed to create output file: %w", err)
	}

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", jsonIndent)

	encodeErr := encoder.Encode(currencies)
	closeErr := file.Close()

	if encodeErr != nil {
		return fmt.Errorf("failed to encode output file: %w", encodeErr)
	}

	if closeErr != nil {
		return fmt.Errorf("failed to close output file: %w", closeErr)
	}

	return nil
}
