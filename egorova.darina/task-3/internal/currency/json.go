package currency

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// SaveToJSON кодирует список валют в JSON и записывает в файл по пути path.
// При необходимости создаёт директорию.
func SaveToJSON(path string, currencies []Currency) error {
	if dir := filepath.Dir(path); dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}

	data, err := json.MarshalIndent(currencies, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0o644)
}
