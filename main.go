package main

import (
	"fmt"
)

func shipping(subtotal int64, innerCity bool) (int64, bool) {
	if subtotal < 0 {
		return 0, false
	}
	if subtotal >= 1_000_000 {
		return 0, true
	}
	if innerCity {
		return 20_000, true
	}
	return 35_000, true
}
func finalPrice(price int64, qty int) (int64, bool) {
	if price < 1 || price > 1_000_000_000 {
		return 0, false
	}
	if qty < 1 || qty > 100 {
		return 0, false
	}
	return price * int64(qty), true
}
func statusLabel(status string) string {
	switch status {
	case "pending":
		return "Chờ thanh toán"
	case "paid":
		return "Đã thanh toán"
	case "cancelled":
		return "Đã hủy"
	default:
		return "Không xác định"
	}
}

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
	// Buổi 2: Khai báo biến và hằng số
	// var price int64 = 5_000_000
	// quantity := 2
	// var discountPercent int64 = 10
	// subtotal := price * int64(quantity)
	// discount := subtotal * discountPercent/100
	// total := subtotal - discount
	// var paid bool
	// fmt.Println("Giá điện thoại là: ",total)
	// fmt.Println("Bạn thanh toán chưa?", paid)
	// Bài tập
	// var price int64 = 125_000
	// var quantity int64 = 3
	// dCP := 7
	// subtotal := price * quantity
	// discount := subtotal * int64(dCP) / 100
	// total := subtotal - discount
	// for _, amount := range []int64{500_000, 1_000_000, -1} {
	// 	fee, ok := shipping(amount, false)
	// 	fmt.Println(amount, fee, ok)
	// }
	total, ok := finalPrice(125_000, 3)

	if ok {
		fmt.Println("Tổng tiền:", total, "đồng")
	} else {
		fmt.Println("Giá hoặc số lượng không hợp lệ")
	}

	shippingFee, ok := shipping(total, true)
	fmt.Println("Trạng thái:", statusLabel("pending"))
	fmt.Println("Phí vận chuyển:", shippingFee, "đồng")

	prices := []int64{50, 100, 150}
	filtered := filterPrices(prices, 100)
	fmt.Println("Kết quả lọc:", filtered)

	if len(filtered) > 0 {
		filtered[0] = 999
	}
	fmt.Println("Kết quả sau khi sửa:", filtered)
	fmt.Println("Input sau khi sửa:", prices)
}
