package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

func main() {
	for {
		fmt.Println("**Калькулятор среднего, суммы и медианы**")
		oper, err := chooseOperation()
		if err != nil {
			fmt.Println(err)
			continue
		}
		nums, err := readNumbers()
		if err != nil {
			fmt.Println(err)
			continue
		}
		sum, err := sumOperation(nums)
		avg, err := avgOperation(nums)
		med, err := medOperation(nums)
		switch {
		case oper == "SUM":
			fmt.Println("Результат:", sum)
		case oper == "MED":
			fmt.Printf("Результат: %.2f\n", med)
		case oper == "AVG":
			fmt.Printf("Результат: %.2f\n", avg)
		}
		restart := wantToRestart()
		if restart != true {
			break
		}
	}
}

func chooseOperation() (string, error) {
	fmt.Println("Выберете операцию: AVG, SUM, MED")
	var operation string
	fmt.Scan(&operation)
	fmt.Scanln()
	if operation != "AVG" && operation != "SUM" && operation != "MED" {
		return "", errors.New("Некорректная операция")
	}
	return operation, nil
}

func readNumbers() ([]float64, error) {
	fmt.Print("Введите числа через запятую: ")
	reader := bufio.NewReader(os.Stdin)
	input, err := reader.ReadString('\n')
	if err != nil {
		return nil, fmt.Errorf("ошибка чтения: %w", err)
	}

	parts := strings.Split(input, ",")
	var nums []float64

	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed == "" {
			continue
		}
		n, err := strconv.ParseFloat(trimmed, 64)
		if err != nil {
			return nil, fmt.Errorf("не удалось распознать %q как число", trimmed)
		}
		nums = append(nums, n)
	}

	if len(nums) == 0 {
		return nil, fmt.Errorf("не введено ни одного числа")
	}
	return nums, nil
}

func sumOperation(nums []float64) (float64, error) {
	if len(nums) == 0 {
		return 0, fmt.Errorf("пустой слайс")
	}
	sum := 0.0
	for _, n := range nums {
		sum += n
	}
	return sum, nil
}

func avgOperation(nums []float64) (float64, error) {
	if len(nums) == 0 {
		return 0, fmt.Errorf("пустой слайс")
	}
	sum := 0.0
	for _, n := range nums {
		sum += n
	}
	sum = sum / float64(len(nums))
	return sum, nil
}

func medOperation(nums []float64) (float64, error) {
	if len(nums) == 0 {
		return 0, fmt.Errorf("пустой слайс")
	}

	sorted := make([]float64, len(nums))
	copy(sorted, nums)
	sort.Float64s(sorted)
	mid := len(sorted) / 2
	if len(sorted)%2 == 0 {
		return (sorted[mid-1] + sorted[mid]) / 2, nil
	}
	return sorted[mid], nil
}

func wantToRestart() bool {
	var restart string
	fmt.Println("Хотите повторить вычисление? (y/n)")
	fmt.Scan(&restart)
	if restart == "y" {
		return true
	} else {
		return false
	}
}
