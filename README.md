# Học Go theo giáo trình 80/20

Mỗi bài có một thư mục và `package main` riêng. Tất cả dùng chung `go.mod` ở thư mục gốc.

## Chạy bài học

Chạy từ thư mục `go-study`:

```bash
go run ./lessons/02-variables
go run ./lessons/03-control-flow
go run ./lessons/04-array-slice
```

Hiện tại bài đang học là **Bài 04 — Array và slice** (trang 17–20).

## Tiến độ theo code đã lưu

| Bài | Thư mục | Nội dung đã thực hành |
| --- | --- | --- |
| 02 — Biến, kiểu dữ liệu và zero value | `lessons/02-variables` | Khai báo biến, chuyển kiểu, tính giảm giá, zero value của bool |
| 03 — Điều kiện, vòng lặp và hàm | `lessons/03-control-flow` | `shipping`, `finalPrice`, `statusLabel`, `if`, `switch`, `for range` |
| 04 — Array và slice | `lessons/04-array-slice` | `filterPrices`, `make`, `append`, sửa kết quả và kiểm tra input không đổi |

Bài 04 còn phần thử biên: nil slice, slice rỗng, không giá nào đạt, tất cả đều đạt; cùng bài tập dự án lọc sản phẩm còn hàng và sắp xếp giá tăng dần.

Bài tiếp theo: **Bài 05 — Map, string và rune** (trang 21).

## Thêm bài mới

Tạo thư mục `lessons/05-map-string-rune` cùng file `main.go` khi bắt đầu bài 05. Chỉ chia thêm thư mục ví dụ/bài tập khi cần nhiều chương trình chạy độc lập.

Khi bắt đầu dự án Phone Store xuyên suốt giáo trình, đặt code trong `phone-store/` riêng để tiếp tục phát triển qua nhiều bài.

## Môi trường

- Module: `example.com/go-study`.
- Phiên bản trong `go.mod`: Go 1.27.2.
- Phiên bản đã dùng để kiểm tra việc tách bài: Go 1.27.4 (Linux/amd64).
