package main

import (
	"bufio"
	"fmt"
	"os"
)

const (
	rangeMin = 15
	rangeMax = 30
)

type climate struct {
	low  int
	high int
}

func (c *climate) apply(op string, value int) int {
	if c.low != -1 {
		switch op {
		case ">=":
			if value > c.high {
				c.low = -1
			} else if value > c.low {
				c.low = value
			}
		case "<=":
			if value < c.low {
				c.low = -1
			} else if value < c.high {
				c.high = value
			}
		}
	}
	return c.low
}

func main() {
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(make([]byte, 64*1024), 4*1024*1024)
	sc.Split(bufio.ScanWords)

	nextToken := func() (string, bool) {
		if sc.Scan() {
			return sc.Text(), true
		}
		return "", false
	}
	nextInt := func() (int, bool) {
		token, ok := nextToken()
		if !ok {
			return 0, false
		}
		var v int
		if _, err := fmt.Sscan(token, &v); err != nil {
			return 0, false
		}
		return v, true
	}

	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()

	departments, ok := nextInt()
	if !ok || departments < 1 || departments > 1000 {
		return
	}

	for d := 0; d < departments; d++ {
		employees, ok := nextInt()
		if !ok || employees < 1 || employees > 1000 {
			return
		}

		c := &climate{low: rangeMin, high: rangeMax}
		for e := 0; e < employees; e++ {
			op, ok := nextToken()
			if !ok {
				return
			}

			value, ok := nextInt()
			if !ok {
				return
			}

			fmt.Fprintln(out, c.apply(op, value))
		}
	}
}
