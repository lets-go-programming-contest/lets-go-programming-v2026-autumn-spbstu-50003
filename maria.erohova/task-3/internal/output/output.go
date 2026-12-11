package output

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/martkoll/task-3/internal/currency"
)

const (
	dirPerm    = 0o755
	filePerm   = 0o644
	jsonIndent = "    "
)

func SaveJSON(path string, currencies []currency.Currency) error {
	err := os.MkdirAll(filepath.Dir(path), dirPerm)
	if err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}

	data, err := json.MarshalIndent(currencies, "", jsonIndent)
	if err != nil {
		return fmt.Errorf("marshal json: %w", err)
	}

	err = os.WriteFile(path, data, filePerm)
	if err != nil {
		return fmt.Errorf("write output file: %w", err)
	}

	return nil
}
