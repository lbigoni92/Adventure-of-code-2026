package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	path := "input.txt"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}

	program, err := readInput(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, "errore lettura input:", err)
		os.Exit(1)
	}

	fmt.Println("Parte 1:", part1(program))
	fmt.Println("Parte 2:", part2(program))
}

func part1(program string) int64 {
	var total int64
	current := 0

	for _, instruction := range program {
		target := colorIndex(instruction)
		distance := (target-current+5)%6 + 1

		total += int64(distance)
		current = target
	}

	return total
}

func part2(program string) int64 {
	var counts [6]int

	for _, instruction := range program {
		counts[colorIndex(instruction)]++
	}

	var total int64
	current := 0

	for remaining := len(program); remaining > 0; remaining-- {
		bestColor := -1
		bestDistance := -1

		for color := 0; color < 6; color++ {
			if counts[color] == 0 {
				continue
			}

			distance := (color-current+5)%6 + 1

			if distance > bestDistance {
				bestDistance = distance
				bestColor = color
			}
		}

		total += int64(bestDistance)
		counts[bestColor]--
		current = bestColor
	}

	return total
}

func colorIndex(c rune) int {
	switch c {
	case 'r':
		return 0
	case 'o':
		return 1
	case 'y':
		return 2
	case 'g':
		return 3
	case 'b':
		return 4
	case 'v':
		return 5
	default:
		panic(fmt.Sprintf("colore non valido: %c", c))
	}
}

func readInput(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(data)), nil
}
