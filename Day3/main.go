package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	path := "input.txt"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}

	grid, err := readInput(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, "errore lettura input:", err)
		os.Exit(1)
	}

	fmt.Println("Parte 1:", part1(grid))
	fmt.Println("Parte 2:", part2(grid))
}
func part1(grid []string) int {
	count := 0
	for r := range grid {
		for c := 0; c < len(grid[r]); c++ {
			if grid[r][c] != '#' {
				continue
			}
			for r2 := r + 1; r2 < len(grid); r2++ {
				if c >= len(grid[r2]) {
					continue
				}
				if grid[r2][c] != '#' {
					continue
				}

				d := r2 - r
				c2 := c + d

				if c2 >= len(grid[r]) {
					continue
				}

				if grid[r][c2] != '#' {
					continue
				}

				if c2 >= len(grid[r2]) {
					continue
				}
				if grid[r2][c2] != '#' {
					continue
				}

				count++
			}
		}
	}
	return count
}

func part2(grid []string) int {
	type punto struct{ r, c int }
	var alberi []punto
	for r := range grid {
		for c := 0; c < len(grid[r]); c++ {
			if grid[r][c] == '#' {
				alberi = append(alberi, punto{r, c})
			}
		}
	}

	count := 0
	for i, a := range alberi {
		for j, b := range alberi {
			if i == j {
				continue
			}
			dr, dc := b.r-a.r, b.c-a.c
			if isTree(grid, b.r+dc, b.c-dr) && isTree(grid, a.r+dc, a.c-dr) {
				count++
			}
		}
	}
	return count / 4
}

func isTree(grid []string, r, c int) bool {
	if r < 0 || r >= len(grid) {
		return false
	}

	if c < 0 || c >= len(grid[r]) {
		return false
	}

	return grid[r][c] == '#'
}

func readInput(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var grid []string
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1024*1024), 1024*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		grid = append(grid, line)
	}
	return grid, sc.Err()
}
