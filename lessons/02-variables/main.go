package main

import "fmt"

func main() {
	// Ví dụ: khai báo biến, chuyển kiểu và zero value.
	var price int64 = 5_000_000
	quantity := 2
	var discountPercent int64 = 10
	subtotal := price * int64(quantity)
	discount := subtotal * discountPercent / 100
	total := subtotal - discount
	var paid bool
	fmt.Println("Giá điện thoại là:", total)
	fmt.Println("Bạn thanh toán chưa?", paid)

	// Bài tập: tính tổng tiền sau khi giảm 7%.
	var exercisePrice int64 = 125_000
	var exerciseQuantity int64 = 3
	exerciseDiscountPercent := 7
	exerciseSubtotal := exercisePrice * exerciseQuantity
	exerciseDiscount := exerciseSubtotal * int64(exerciseDiscountPercent) / 100
	exerciseTotal := exerciseSubtotal - exerciseDiscount
	fmt.Println("Tổng tiền bài tập:", exerciseTotal)
}
