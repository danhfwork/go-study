package main

import "fmt"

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

func main() {
	for _, amount := range []int64{500_000, 1_000_000, -1} {
		fee, ok := shipping(amount, false)
		fmt.Println(amount, fee, ok)
	}

	total, ok := finalPrice(125_000, 3)
	if ok {
		fmt.Println("Tổng tiền:", total, "đồng")
	} else {
		fmt.Println("Giá hoặc số lượng không hợp lệ")
	}

	shippingFee, ok := shipping(total, true)
	fmt.Println("Trạng thái:", statusLabel("pending"))
	fmt.Println("Phí vận chuyển:", shippingFee, "đồng")
}
