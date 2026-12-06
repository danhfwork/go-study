package main

import "fmt"

func filterPrices(prices []int64, min int64) []int64 {
	result := make([]int64, 0, len(prices))
	for _, p := range prices {
		if p >= min {
			result = append(result, p)
		}
	}
	return result
}

func main() {
	prices := []int64{50, 100, 150}
	filtered := filterPrices(prices, 100)
	fmt.Println("Kết quả lọc:", filtered)

	if len(filtered) > 0 {
		filtered[0] = 999
	}
	fmt.Println("Kết quả sau khi sửa:", filtered)
	fmt.Println("Input sau khi sửa:", prices)
}
