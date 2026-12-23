package main

import (
	"fmt"
	"strings"
)

func main() {
	var departments int
	_, _ = fmt.Scan(&departments)

	var output strings.Builder

	for range departments {
		var employees int
		_, _ = fmt.Scan(&employees)

		minTemp, maxTemp := 15, 30

		for range employees {
			var sign string

			var temperature int

			_, _ = fmt.Scan(&sign, &temperature)

			if sign == ">=" {
				if temperature > minTemp {
					minTemp = temperature
				}
			} else {
				if temperature < maxTemp {
					maxTemp = temperature
				}
			}

			if minTemp <= maxTemp {
				output.WriteString(fmt.Sprint(minTemp))
			} else {
				output.WriteString("-1")
			}

			output.WriteString(" ")
		}
	}

	result := strings.TrimSpace(output.String())
	fmt.Println(result)
}
