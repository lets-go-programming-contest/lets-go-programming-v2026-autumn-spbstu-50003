package currency

// Currency — структура, которая сохраняется в JSON.
type Currency struct {
	NumCode  int     `json:"num_code"`
	CharCode string  `json:"char_code"`
	Value    float64 `json:"value"`
}
