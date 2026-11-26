package main

import "fmt"

func main() {
	testData := []int{1, 2, 3, 4, 5, 6, 7}
	testData2 := []int{1, 2, 4, 5, 2, 2}

	fmt.Println(hasDuplicate(testData))
	fmt.Println(hasDuplicate(testData2))
}

func hasDuplicate(nums []int) bool {
	m := make(map[int]struct{}) // создаем мапу, нужна для фильтровки массива данных, так как в ключе у мапы могут быть только уникальные значения

	for _, num := range nums {
		if _, ex := m[num]; ex { // условие если, проверям было ли число уже в мапе
			return true
		}
		m[num] = struct{}{} // заносим число в мапу вместо ключа
	}
	return false
}
