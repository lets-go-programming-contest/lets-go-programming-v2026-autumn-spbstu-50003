package main

import (
	"errors"
	"fmt"
)

const (
	lowestTemp  = 15
	highestTemp = 30
	invalidTemp = -1
)

var errUnknownOperator = errors.New("unknown operator")

type TempController struct {
	minTemp int
	maxTemp int
}

func NewTempController(minLimit, maxLimit int) *TempController {
	return &TempController{
		minTemp: minLimit,
		maxTemp: maxLimit,
	}
}

func (tc *TempController) ApplyCondition(sign string, val int) error {
	switch sign {
	case ">=":
		if val > tc.minTemp {
			tc.minTemp = val
		}
	case "<=":
		if val < tc.maxTemp {
			tc.maxTemp = val
		}
	default:
		return fmt.Errorf("%w: %s", errUnknownOperator, sign)
	}

	return nil
}

func (tc *TempController) OptimalTemp() int {
	if tc.minTemp > tc.maxTemp {
		return invalidTemp
	}

	return tc.minTemp
}

func main() {
	var blocks int
	if _, err := fmt.Scan(&blocks); err != nil {
		fmt.Println("failed to read blocks:", err)

		return
	}

	for range blocks {
		var staffCount int
		if _, err := fmt.Scan(&staffCount); err != nil {
			fmt.Println("failed to read staff count:", err)

			return
		}

		controller := NewTempController(lowestTemp, highestTemp)

		for range staffCount {
			var (
				sign string
				val  int
			)

			if _, err := fmt.Scan(&sign, &val); err != nil {
				fmt.Println("failed to read condition:", err)

				return
			}

			if err := controller.ApplyCondition(sign, val); err != nil {
				fmt.Println(err)

				return
			}

			fmt.Println(controller.OptimalTemp())
		}
	}
}
