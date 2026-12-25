package day2

import (
	"fmt"
	"strconv"
)

func Part1(input string) (string, error) {
	i := 0
	d := 0
	// fmt.Printf("input -> %s\n", input)
	for _, v := range input {
		var pos int

		switch v {
		case 'r':
			pos = 0
		case 'o':
			pos = 1
		case 'y':
			pos = 2
		case 'g':
			pos = 3
		case 'b':
			pos = 4
		case 'v':
			pos = 5
		default:
			panic("erro no switch")
		}

		var calc int
		calc = (pos - i + 6) % 6
		if calc == 0 {
			calc = 6
		}
		d += calc
		fmt.Printf("v=%c; i=%d; pos=%d; calc=%d; d=%d\n", v, i, pos, calc, d)
		i = pos
	}

	return strconv.Itoa(d), nil
}
