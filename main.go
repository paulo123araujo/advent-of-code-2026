package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"paulo123araujo/advent-of-code-2026/internal/day1"
	"paulo123araujo/advent-of-code-2026/internal/day2"
)

// Solver recebe o conteúdo do arquivo de entrada e devolve a resposta.
type Solver func(input string) (string, error)

// Registre aqui cada dia novo: days[N] = [2]Solver{dayN.Part1, dayN.Part2}
var days = map[int][2]Solver{
	1: {day1.Part1, day1.Part2},
	2: {day2.Part1, day2.Part2},
}

func main() {
	day := flag.Int("day", 0, "dia do desafio (1-25)")
	part := flag.Int("part", 0, "parte do desafio (1 ou 2)")
	dry := flag.Bool("dry", false, "usa test.txt em vez de input.txt")
	flag.Parse()

	if err := run(*day, *part, *dry); err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
}

func run(day, part int, dry bool) error {
	parts, ok := days[day]
	if !ok {
		return fmt.Errorf("dia %d não registrado em main.go", day)
	}
	if part != 1 && part != 2 {
		return fmt.Errorf("parte inválida %d (use 1 ou 2)", part)
	}

	file := "input.txt"
	if dry {
		file = "test.txt"
	}
	path := filepath.Join("internal", fmt.Sprintf("day%d", day), file)

	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("lendo %s: %w", path, err)
	}

	fmt.Printf("dia %d, parte %d (%s)\n", day, part, path)
	answer, err := parts[part-1](strings.TrimRight(string(data), "\n"))
	if err != nil {
		return err
	}
	fmt.Println(answer)
	return nil
}
