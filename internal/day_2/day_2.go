package day2

var cicle = "roygbv"

func calcDistance(program string) int {
	if len(program) == 0 {
		return 0
	}

	distance := 0
	pointer := 0

	for _, pChar := range program {
		currentPointer := pointer + 1
		currentDistance := 1

		for {
			if currentPointer == 6 {
				currentPointer = 0
			}

			if pChar == rune(cicle[currentPointer]) {
				pointer = currentPointer
				distance += currentDistance
				break
			}

			currentPointer++
			currentDistance++
		}
	}

	return distance
}

func calcMaxDistance(program string) int {
	chars := make(map[rune]int, len(program)/2)
	for _, char := range program {
		chars[char] = chars[char] + 1
	}

	cPointer := 0
	distance := 0
	currentDistance := 6
	remaining := len(program)

	for remaining > 0 {
		currentChar := rune(cicle[cPointer])
		programChar := chars[currentChar]
		if programChar > 0 {
			chars[currentChar] = chars[currentChar] - 1
			distance += currentDistance
			currentDistance = 6
			remaining--
			continue
		}

		if cPointer == 0 {
			cPointer = 5
		} else {
			cPointer--
		}

		currentDistance--
	}

	return distance
}

func Execute(program string) []int {
	return []int{calcDistance(program), calcMaxDistance(program)}
}
