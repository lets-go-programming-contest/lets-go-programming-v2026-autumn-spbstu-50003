package main

import (
	"bufio"
	"fmt"
	"os"
)

const (
	lowDefault  = 15
	highDefault = 30
	bufferSize  = 64 * 1024
	bufferMax   = 4 * 1024 * 1024
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Buffer(make([]byte, bufferSize), bufferMax)

	writer := bufio.NewWriter(os.Stdout)

	defer func() {
		_ = writer.Flush()
	}()

	departments, ok := readInt(scanner)
	if !ok {
		return
	}

	for range departments {
		processDepartment(scanner, writer)
	}
}

func processDepartment(scanner *bufio.Scanner, writer *bufio.Writer) {
	employees, ok := readInt(scanner)
	if !ok {
		return
	}

	low, high := lowDefault, highDefault

	for range employees {
		operator, value, parsed := readCondition(scanner)
		if !parsed {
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

func readInt(scanner *bufio.Scanner) (int, bool) {
	if !scanner.Scan() {
		return 0, false
	}

	var value int

	if _, err := fmt.Sscanf(scanner.Text(), "%d", &value); err != nil {
		return 0, false
	}

	return value, true
}

func readCondition(scanner *bufio.Scanner) (string, int, bool) {
	if !scanner.Scan() {
		return "", 0, false
	}

	operator := scanner.Text()

	if !scanner.Scan() {
		return "", 0, false
	}

	var value int

	if _, err := fmt.Sscanf(scanner.Text(), "%d", &value); err != nil {
		return "", 0, false
	}

	return operator, value, true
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
