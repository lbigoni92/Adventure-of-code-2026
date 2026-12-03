package main

import (
	"bufio"
	"cmp"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

func main() {
	path := "input.txt"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}

	ids, err := readInput(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, "errore lettura input:", err)
		os.Exit(1)
	}

	fmt.Println("Parte 1:", part1(ids))
	fmt.Println("Parte 2:", part2(ids))
}

func part1(ids []int) int {
	sorted := slices.Clone(ids)
	slices.Sort(sorted)

	type gruppo struct{ id, count int }
	var gruppi []gruppo
	for i := 0; i < len(sorted); {
		j := i
		for j < len(sorted) && sorted[j] == sorted[i] {
			j++
		}
		gruppi = append(gruppi, gruppo{sorted[i], j - i})
		i = j
	}

	slices.SortStableFunc(gruppi, func(a, b gruppo) int {
		return b.count - a.count
	})

	prod := 1
	n := 3
	if len(gruppi) < n {
		n = len(gruppi)
	}
	primi := gruppi[:n]

	for i := 0; i < len(primi); i++ {
		g := primi[i]
		prod *= g.id
	}
	return prod
}

func part2(ids []int) int {

	sorted := slices.Sorted(slices.Values(ids))

	type gruppo struct{ id, count int }
	var gruppi []gruppo
	for _, id := range sorted {
		if n := len(gruppi); n > 0 && gruppi[n-1].id == id {
			gruppi[n-1].count++
		} else {
			gruppi = append(gruppi, gruppo{id, 1})
		}
	}

	slices.SortStableFunc(gruppi, func(a, b gruppo) int {
		return cmp.Compare(a.count, b.count)
	})

	prod := 1
	n := 3
	if len(gruppi) < n {
		n = len(gruppi)
	}

	primi := gruppi[:n]

	for i := 0; i < len(primi); i++ {
		g := primi[i]
		prod *= g.id
	}
	return prod
}

func readInput(path string) ([]int, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var ids []int
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		n, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("riga non valida %q: %w", line, err)
		}
		ids = append(ids, n)
	}
	return ids, sc.Err()
}
