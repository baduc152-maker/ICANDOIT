package main

// Phần xử lý: đặt mật khẩu cho file. Không phụ thuộc giao diện, chạy được trên mọi hệ điều hành.

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/xuri/excelize/v2"
	yzip "github.com/yeka/zip"
)

const MatKhauMacDinh = "0101296385"

var officeExt = map[string]bool{
	".docx": true, ".xlsx": true, ".pptx": true, ".docm": true, ".xlsm": true,
	".pptm": true, ".dotx": true, ".xltx": true, ".potx": true,
}

var cfbMagic = []byte{0xD0, 0xCF, 0x11, 0xE0, 0xA1, 0xB1, 0x1A, 0xE1}

func init() {
	// Không để pdfcpu tạo thư mục cấu hình trên máy người dùng.
	model.ConfigPath = "disable"
}

// TuyChon là các lựa chọn khi đặt mật khẩu.
type TuyChon struct {
	MatKhau  string
	GhiDe    bool   // đặt mật khẩu thẳng lên file gốc
	DeQuy    bool   // xử lý cả thư mục con
	NenZip   bool   // file không phải Office/PDF thì nén ZIP có mật khẩu
	ThuMucRa string // rỗng = tự đặt tên "<tên>_co_mat_khau"
}

// KetQua của một file.
type KetQua struct {
	Nguon     string
	Dich      string
	TrangThai string // "OK", "BỎ QUA", "LỖI"
	ChiTiet   string
}

// Viec là một file cần xử lý và nơi lưu kết quả.
type Viec struct {
	Nguon      string
	ThuMucDich string // thư mục chứa file kết quả
	HienThi    string // tên tương đối để hiển thị
}

// LapDanhSach liệt kê các file cần xử lý từ danh sách file/thư mục người dùng chọn.
func LapDanhSach(duongDan []string, tc TuyChon) ([]Viec, error) {
	var ds []Viec
	daCo := map[string]bool{}
	for _, goc := range duongDan {
		goc, err := filepath.Abs(goc)
		if err != nil {
			return nil, err
		}
		st, err := os.Stat(goc)
		if err != nil {
			return nil, fmt.Errorf("không tìm thấy: %s", goc)
		}
		if !st.IsDir() {
			dich := ThuMucKetQua(goc, false, tc)
			if !daCo[goc] {
				daCo[goc] = true
				ds = append(ds, Viec{Nguon: goc, ThuMucDich: dich, HienThi: filepath.Base(goc)})
			}
			continue
		}
		raGoc := ""
		if !tc.GhiDe {
			raGoc = ThuMucKetQua(goc, true, tc)
		}
		var cacFile []string
		err = filepath.WalkDir(goc, func(p string, d os.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if d.IsDir() {
				if p == goc {
					return nil
				}
				if !tc.DeQuy || (raGoc != "" && laConCua(p, raGoc)) {
					return filepath.SkipDir
				}
				return nil
			}
			if boQuaTen(d.Name()) {
				return nil
			}
			cacFile = append(cacFile, p)
			return nil
		})
		if err != nil {
			return nil, err
		}
		sort.Strings(cacFile)
		for _, p := range cacFile {
			if daCo[p] {
				continue
			}
			daCo[p] = true
			rel, _ := filepath.Rel(goc, p)
			dich := filepath.Dir(p)
			if !tc.GhiDe {
				dich = filepath.Join(raGoc, filepath.Dir(rel))
			}
			ds = append(ds, Viec{Nguon: p, ThuMucDich: dich, HienThi: filepath.Join(filepath.Base(goc), rel)})
		}
	}
	return ds, nil
}

// ThuMucKetQua cho biết file kết quả của một mục (file hoặc thư mục) người dùng chọn nằm ở đâu.
func ThuMucKetQua(goc string, laThuMuc bool, tc TuyChon) string {
	if tc.GhiDe {
		if laThuMuc {
			return goc
		}
		return filepath.Dir(goc)
	}
	if laThuMuc {
		return thuMucRa(tc, filepath.Join(filepath.Dir(goc), filepath.Base(goc)+"_co_mat_khau"), filepath.Base(goc))
	}
	return thuMucRa(tc, filepath.Join(filepath.Dir(goc), "co_mat_khau"), "")
}

func thuMucRa(tc TuyChon, macDinh, con string) string {
	if tc.ThuMucRa == "" {
		return macDinh
	}
	if con == "" {
		return tc.ThuMucRa
	}
	return filepath.Join(tc.ThuMucRa, con)
}

func laConCua(p, cha string) bool {
	rel, err := filepath.Rel(cha, p)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

func boQuaTen(ten string) bool {
	l := strings.ToLower(ten)
	return l == "desktop.ini" || l == "thumbs.db" || l == ".ds_store" ||
		strings.HasPrefix(ten, "~$") || strings.HasPrefix(ten, ".tmp_dmk_")
}

// XuLy đặt mật khẩu cho một file.
func XuLy(v Viec, tc TuyChon) KetQua {
	kq := KetQua{Nguon: v.Nguon}
	data, err := os.ReadFile(v.Nguon)
	if err != nil {
		return loi(kq, err)
	}
	ext := strings.ToLower(filepath.Ext(v.Nguon))
	ten := filepath.Base(v.Nguon)

	var out []byte
	var loai string
	switch {
	case officeExt[ext]:
		if bytes.HasPrefix(data, cfbMagic) {
			return boQua(kq, v, tc, "đã có mật khẩu")
		}
		if !laZip(data) {
			return loi(kq, errors.New("file Office bị hỏng hoặc không đúng định dạng"))
		}
		out, err = excelize.Encrypt(data, &excelize.Options{Password: tc.MatKhau})
		loai = "Office"
	case ext == ".pdf":
		if pdfDaMaHoa(data) {
			return boQua(kq, v, tc, "đã có mật khẩu")
		}
		var buf bytes.Buffer
		conf := model.NewAESConfiguration(tc.MatKhau, tc.MatKhau, 256)
		err = api.Encrypt(context.Background(), bytes.NewReader(data), &buf, conf)
		out, loai = buf.Bytes(), "PDF"
	default:
		if ext == ".zip" && zipDaMaHoa(data) {
			return boQua(kq, v, tc, "đã có mật khẩu")
		}
		if !tc.NenZip {
			return boQua(kq, v, tc, "loại file không đặt mật khẩu trực tiếp được")
		}
		out, err = nenZip(ten, data, tc.MatKhau)
		ten += ".zip"
		loai = "ZIP mã hoá"
	}
	if err != nil {
		return loi(kq, err)
	}
	dich := filepath.Join(v.ThuMucDich, ten)
	if err := ghiAnToan(dich, out); err != nil {
		return loi(kq, err)
	}
	if tc.GhiDe && dich != v.Nguon {
		_ = os.Remove(v.Nguon) // đã thay bằng bản .zip
	}
	kq.Dich, kq.TrangThai, kq.ChiTiet = dich, "OK", loai
	return kq
}

func loi(kq KetQua, err error) KetQua {
	kq.TrangThai, kq.ChiTiet = "LỖI", err.Error()
	return kq
}

// boQua: không đặt mật khẩu; nếu đang tạo bản sao thì vẫn chép file sang cho đủ bộ.
func boQua(kq KetQua, v Viec, tc TuyChon, lyDo string) KetQua {
	kq.TrangThai, kq.ChiTiet = "BỎ QUA", lyDo
	if !tc.GhiDe {
		dich := filepath.Join(v.ThuMucDich, filepath.Base(v.Nguon))
		if dich != v.Nguon {
			if data, err := os.ReadFile(v.Nguon); err == nil && ghiAnToan(dich, data) == nil {
				kq.Dich = dich
			}
		}
	}
	return kq
}

func laZip(b []byte) bool { return len(b) > 4 && bytes.HasPrefix(b, []byte("PK\x03\x04")) }

func pdfDaMaHoa(b []byte) bool {
	// Từ điển mã hoá luôn được khai báo bằng khoá /Encrypt trong trailer.
	return bytes.Contains(b, []byte("/Encrypt"))
}

func zipDaMaHoa(b []byte) bool {
	r, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil || len(r.File) == 0 {
		return false
	}
	for _, f := range r.File {
		if f.Flags&0x1 == 0 {
			return false
		}
	}
	return true
}

func nenZip(ten string, data []byte, mk string) ([]byte, error) {
	var buf bytes.Buffer
	zw := yzip.NewWriter(&buf)
	fh := &yzip.FileHeader{Name: ten, Method: yzip.Deflate, Flags: 0x800} // 0x800: tên file UTF-8
	fh.SetPassword(mk)
	fh.SetEncryptionMethod(yzip.AES256Encryption)
	w, err := zw.CreateHeader(fh)
	if err != nil {
		return nil, err
	}
	if _, err := io.Copy(w, bytes.NewReader(data)); err != nil {
		return nil, err
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// ghiAnToan ghi ra file tạm rồi mới thay thế, tránh hỏng file nếu bị ngắt giữa chừng.
func ghiAnToan(dich string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(dich), 0o755); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(dich), ".tmp_dmk_*")
	if err != nil {
		return err
	}
	tmp := f.Name()
	_, err = f.Write(data)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(tmp, dich)
		if err != nil { // Windows: không rename đè được khi file đích đang tồn tại
			if rmErr := os.Remove(dich); rmErr == nil || os.IsNotExist(rmErr) {
				err = os.Rename(tmp, dich)
			}
		}
	}
	if err != nil {
		_ = os.Remove(tmp)
	}
	return err
}
