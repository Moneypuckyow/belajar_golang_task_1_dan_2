package smallest_number

func Find_smallest_number(numbers []int) int {
	var current_smallest_number int = numbers[0]
	for _, number := range numbers {
		if number <= current_smallest_number {
			current_smallest_number = number
		} else {
			continue
		}

	}
	return current_smallest_number
}
