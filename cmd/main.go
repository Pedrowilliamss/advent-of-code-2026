package main

import (
	"encoding/json"
	"fmt"
	"os"

	day1 "advent_of_code/internal/day_1"
	day2 "advent_of_code/internal/day_2"
)

func fileToInput[inputType any](index int) (*inputType, error) {
	byte, err := os.ReadFile(fmt.Sprintf("./internal/inputs/input_%d.json", index))
	if err != nil {
		return nil, err
	}

	input := new(inputType)
	if json.Unmarshal(byte, input) != nil {
		panic(fmt.Errorf("Invalid input for Day_1 programg."))
	}

	return input, nil
}

func main() {
	input1, err := fileToInput[[]int](1)
	if err != nil {
		panic(fmt.Errorf("Erro ao tentar ler o arquivo do input 1"))
	}

	result := day1.Execute(*input1)
	fmt.Printf("Resultados encontrado para o dia 1 do advent of code: %v\n", result)

	input2, err := fileToInput[[]string](2)
	if err != nil {
		panic(fmt.Errorf("Erro ao tentar ler o arquivo do input 1"))
	}

	result2 := day2.Execute((*input2)[0])
	fmt.Printf("Resultados encontrado para o dia 2 do advent of code: %v\n", result2)
}
