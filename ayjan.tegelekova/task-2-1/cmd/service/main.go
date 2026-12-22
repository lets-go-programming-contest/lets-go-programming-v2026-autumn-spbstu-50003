package main

import (
	"bufio"
	"fmt"
	"os"
)

const (
	lowDefault  = 15
	highDefault = 30
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	writer := bufio.NewWriter(os.Stdout)

	defer func() {
		_ = writer.Flush()
	}()

	var departments int

	if _, err := fmt.Fscan(reader, &departments); err != nil {
		return
	}

	for range departments {
		processDepartment(reader, writer)
	}
}

func processDepartment(reader *bufio.Reader, writer *bufio.Writer) {
	var employees int

	if _, err := fmt.Fscan(reader, &employees); err != nil {
		return
	}

	low, high := lowDefault, highDefault

	for range employees {
		var operator string

		var value int

		if _, err := fmt.Fscan(reader, &operator, &value); err != nil {
			return
		}

		low, high = updateRange(low, high, operator, value)

		if low > high {
			_, _ = fmt.Fprintln(writer, -1)

			continue
		}

		_, _ = fmt.Fprintln(writer, low)
	}
}

func updateRange(low, high int, operator string, value int) (int, int) {
	switch operator {
	case ">=":
		return max(low, value), high
	case ">":
		return max(low, value+1), high
	case "<=":
		return low, min(high, value)
	case "<":
		return low, min(high, value-1)
	}

	return low, high
}
