package main

import "fmt"

func main() {
	var departments int
	_, _ = fmt.Scan(&departments)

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
				fmt.Print(minTemp, " ")
			} else {
				fmt.Print(-1, " ")
			}
		}
	}

	fmt.Println()
}
