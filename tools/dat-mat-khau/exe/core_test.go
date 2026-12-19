package main

import (
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/xuri/excelize/v2"
	yzip "github.com/yeka/zip"
)

func taoFileMau(t *testing.T, dir string) {
	t.Helper()
	must := func(err error) {
		if err != nil {
			t.Fatal(err)
		}
	}
	must(os.MkdirAll(filepath.Join(dir, "con"), 0o755))
	f := excelize.NewFile()
	must(f.SetCellValue("Sheet1", "A1", "Xin chào"))
	must(f.SaveAs(filepath.Join(dir, "bang.xlsx")))
	must(os.WriteFile(filepath.Join(dir, "con", "ghi chú.txt"), []byte("bí mật"), 0o644))
	// PDF tối giản hợp lệ
	pdf := "%PDF-1.4\n1 0 obj<</Type/Catalog/Pages 2 0 R>>endobj\n2 0 obj<</Type/Pages/Kids[3 0 R]/Count 1>>endobj\n3 0 obj<</Type/Page/Parent 2 0 R/MediaBox[0 0 100 100]>>endobj\ntrailer<</Root 1 0 R>>\n%%EOF\n"
	must(os.WriteFile(filepath.Join(dir, "tai lieu.pdf"), []byte(pdf), 0o644))
}

func kiemTraKetQua(t *testing.T, ra string) {
	t.Helper()
	// Office
	data, err := os.ReadFile(filepath.Join(ra, "bang.xlsx"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(data, cfbMagic) {
		t.Fatal("xlsx chưa được mã hoá")
	}
	f, err := excelize.OpenReader(bytes.NewReader(data), excelize.Options{Password: MatKhauMacDinh})
	if err != nil {
		t.Fatal("mở xlsx bằng mật khẩu đúng thất bại:", err)
	}
	if v, _ := f.GetCellValue("Sheet1", "A1"); v != "Xin chào" {
		t.Fatalf("nội dung xlsx sai: %q", v)
	}
	if _, err := excelize.OpenReader(bytes.NewReader(data), excelize.Options{Password: "sai"}); err == nil {
		t.Fatal("xlsx mở được bằng mật khẩu sai")
	}
	// PDF
	pdfPath := filepath.Join(ra, "tai lieu.pdf")
	if err := api.ValidateFile(context.Background(), pdfPath, model.NewAESConfiguration(MatKhauMacDinh, MatKhauMacDinh, 256), nil); err != nil {
		t.Fatal("mở pdf bằng mật khẩu đúng thất bại:", err)
	}
	if err := api.ValidateFile(context.Background(), pdfPath, model.NewAESConfiguration("sai", "sai", 256), nil); err == nil {
		t.Fatal("pdf mở được bằng mật khẩu sai")
	}
	var dec bytes.Buffer
	pd, _ := os.ReadFile(pdfPath)
	if err := api.Decrypt(context.Background(), bytes.NewReader(pd), &dec, model.NewAESConfiguration(MatKhauMacDinh, MatKhauMacDinh, 256)); err != nil {
		t.Fatal("giải mã pdf thất bại:", err)
	}
	// ZIP
	zr, err := yzip.OpenReader(filepath.Join(ra, "con", "ghi chú.txt.zip"))
	if err != nil {
		t.Fatal(err)
	}
	defer zr.Close()
	zf := zr.File[0]
	if zf.Name != "ghi chú.txt" || !zf.IsEncrypted() {
		t.Fatalf("zip sai: tên=%q mã hoá=%v", zf.Name, zf.IsEncrypted())
	}
	zf.SetPassword(MatKhauMacDinh)
	rc, err := zf.Open()
	if err != nil {
		t.Fatal(err)
	}
	b, err := io.ReadAll(rc)
	rc.Close()
	if err != nil || string(b) != "bí mật" {
		t.Fatalf("nội dung zip sai: %q %v", b, err)
	}
}

func chayHet(t *testing.T, muc []string, tc TuyChon) (ok, bq, lo int) {
	t.Helper()
	ds, err := LapDanhSach(muc, tc)
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range ds {
		kq := XuLy(v, tc)
		switch kq.TrangThai {
		case "OK":
			ok++
		case "BỎ QUA":
			bq++
		default:
			lo++
			t.Errorf("lỗi %s: %s", v.HienThi, kq.ChiTiet)
		}
	}
	return
}

func TestBanSao(t *testing.T) {
	goc := filepath.Join(t.TempDir(), "TaiLieu")
	taoFileMau(t, goc)
	tc := TuyChon{MatKhau: MatKhauMacDinh, DeQuy: true, NenZip: true}
	if ok, bq, lo := chayHet(t, []string{goc}, tc); ok != 3 || bq != 0 || lo != 0 {
		t.Fatalf("ok=%d bq=%d lo=%d", ok, bq, lo)
	}
	ra := goc + "_co_mat_khau"
	kiemTraKetQua(t, ra)
	// File gốc không bị đổi
	if b, _ := os.ReadFile(filepath.Join(goc, "bang.xlsx")); bytes.HasPrefix(b, cfbMagic) {
		t.Fatal("file gốc bị sửa")
	}
	// Chạy lại trên kết quả: tất cả phải được bỏ qua
	tc.ThuMucRa = filepath.Join(t.TempDir(), "lan2")
	if ok, bq, _ := chayHet(t, []string{ra}, tc); ok != 0 || bq != 3 {
		t.Fatalf("chạy lại: ok=%d bq=%d", ok, bq)
	}
}

func TestGhiDe(t *testing.T) {
	goc := filepath.Join(t.TempDir(), "TaiLieu")
	taoFileMau(t, goc)
	tc := TuyChon{MatKhau: MatKhauMacDinh, GhiDe: true, DeQuy: true, NenZip: true}
	if ok, _, lo := chayHet(t, []string{goc}, tc); ok != 3 || lo != 0 {
		t.Fatalf("ok=%d lo=%d", ok, lo)
	}
	kiemTraKetQua(t, goc)
	if _, err := os.Stat(filepath.Join(goc, "con", "ghi chú.txt")); !os.IsNotExist(err) {
		t.Fatal("file .txt gốc lẽ ra đã được thay bằng .zip")
	}
	if ok, bq, _ := chayHet(t, []string{goc}, tc); ok != 0 || bq != 3 {
		t.Fatalf("chạy lại: ok=%d bq=%d", ok, bq)
	}
}

func TestTungFileVaKhongDeQuy(t *testing.T) {
	goc := filepath.Join(t.TempDir(), "TaiLieu")
	taoFileMau(t, goc)
	tc := TuyChon{MatKhau: MatKhauMacDinh, NenZip: true}
	// Thư mục không đệ quy: bỏ qua thư mục con
	if ok, _, _ := chayHet(t, []string{goc}, tc); ok != 2 {
		t.Fatalf("không đệ quy: ok=%d", ok)
	}
	// Chọn từng file: kết quả vào thư mục "co_mat_khau" cạnh file
	f := filepath.Join(goc, "bang.xlsx")
	if ok, _, _ := chayHet(t, []string{f, f}, tc); ok != 1 {
		t.Fatalf("từng file: ok=%d", ok)
	}
	if _, err := os.Stat(filepath.Join(goc, "co_mat_khau", "bang.xlsx")); err != nil {
		t.Fatal(err)
	}
}
