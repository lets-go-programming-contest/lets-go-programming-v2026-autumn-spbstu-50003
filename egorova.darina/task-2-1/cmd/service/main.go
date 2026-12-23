package main

import "fmt"

func main() {
	var n int
	fmt.Scan(&n)

	for i := 0; i < n; i++ {
		var k int
		fmt.Scan(&k)

		lo, hi := 15, 30
		for j := 0; j < k; j++ {
			var sign string
			var t int
			fmt.Scan(&sign, &t)

			if sign == ">=" {
				if t > lo {
					lo = t
				}
			} else { // "<="
				if t < hi {
					hi = t
				}
			}

			if lo <= hi {
				fmt.Print(lo, " ")
			} else {
				fmt.Print(-1, " ")
			}
		}
	}
	fmt.Println()
}
