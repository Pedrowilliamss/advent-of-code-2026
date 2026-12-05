package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func listIds() []int {
	data, err := os.ReadFile("day_1/input.json")
	if err != nil {
		panic(err)
	}

	var ids []int
	if err := json.Unmarshal(data, &ids); err != nil {
		panic(err)
	}

	return ids
}

func main() {
	ids := listIds()
	idsMap := make(map[int]int, len(ids))

	if len(ids) == 0 {
		return
	}

	for _, id := range ids {
		value, ok := idsMap[id]
		if !ok {
			idsMap[id] = 1
		} else {
			idsMap[id] = value + 1
		}
	}

	maxIds := [3][2]int{}
	for id, count := range idsMap {
		if count > maxIds[0][1] {
			maxIds[2] = maxIds[1]
			maxIds[1] = maxIds[0]
			maxIds[0] = [2]int{id, count}
		} else if count > maxIds[1][1] {
			maxIds[2] = maxIds[1]
			maxIds[1] = [2]int{id, count}
		} else if count > maxIds[2][1] {
			maxIds[2] = [2]int{id, count}
		}
	}

	fmt.Println(maxIds)

	amount := maxIds[0][0] * maxIds[1][0] * maxIds[2][0]
	fmt.Println(amount)
}
