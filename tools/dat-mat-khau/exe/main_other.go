//go:build !windows

package main

// Bản dòng lệnh cho Linux/macOS (dùng để kiểm thử). Trên Windows dùng giao diện trong gui_windows.go.

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	tc := TuyChon{}
	flag.StringVar(&tc.MatKhau, "p", MatKhauMacDinh, "mật khẩu")
	flag.BoolVar(&tc.GhiDe, "ghi-de", false, "đặt mật khẩu thẳng lên file gốc")
	khongDeQuy := flag.Bool("khong-de-quy", false, "không xử lý thư mục con")
	khongZip := flag.Bool("khong-nen-zip", false, "bỏ qua file không phải Office/PDF")
	flag.StringVar(&tc.ThuMucRa, "o", "", "thư mục kết quả")
	flag.Parse()
	tc.DeQuy, tc.NenZip = !*khongDeQuy, !*khongZip
	ds, err := LapDanhSach(flag.Args(), tc)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	for _, v := range ds {
		kq := XuLy(v, tc)
		fmt.Printf("[%s %s] %s\n", kq.TrangThai, kq.ChiTiet, v.HienThi)
	}
}
