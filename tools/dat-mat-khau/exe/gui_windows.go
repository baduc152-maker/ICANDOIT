//go:build windows

package main

// Màn hình thao tác trên Windows. Cửa sổ luôn mở để đặt mật khẩu nhiều lần liên tiếp.

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime/debug"
	"strings"

	"github.com/tailscale/walk"
	. "github.com/tailscale/walk/declarative"
)

type ungDung struct {
	mw        *walk.MainWindow
	lb        *walk.ListBox
	edMatKhau *walk.LineEdit
	cbHienMK  *walk.CheckBox
	cbGhiDe   *walk.CheckBox
	cbDeQuy   *walk.CheckBox
	cbNenZip  *walk.CheckBox
	btnChay   *walk.PushButton
	btnMo     *walk.PushButton
	nutKhac   []*walk.PushButton
	pb        *walk.ProgressBar
	log       *walk.TextEdit
	lblTT     *walk.Label

	mucChon   []string
	thuMucMoi string // thư mục kết quả của lần chạy gần nhất
	dangChay  bool
}

func main() {
	defer func() {
		if r := recover(); r != nil {
			walk.MsgBox(nil, "Lỗi", fmt.Sprintf("Chương trình gặp lỗi:\n%v\n\n%s", r, debug.Stack()), walk.MsgBoxIconError)
		}
	}()

	app, err := walk.InitApp()
	if err != nil {
		walk.MsgBox(nil, "Lỗi", "Không khởi động được giao diện: "+err.Error(), walk.MsgBoxIconError)
		return
	}

	u := &ungDung{}
	// Cho phép kéo thả file lên biểu tượng .exe: các đường dẫn sẽ có sẵn trong danh sách.
	u.mucChon = append(u.mucChon, os.Args[1:]...)

	var btnThemFile, btnThemTM, btnBo, btnXoa *walk.PushButton
	font := Font{Family: "Segoe UI", PointSize: 10}

	err = MainWindow{
		AssignTo: &u.mw,
		Title:    "Đặt mật khẩu cho file",
		MinSize:  Size{Width: 620, Height: 560},
		Size:     Size{Width: 760, Height: 680},
		Font:     font,
		Layout:   VBox{Margins: Margins{Left: 10, Top: 10, Right: 10, Bottom: 10}},
		OnDropFiles: func(files []string) {
			if !u.dangChay {
				u.them(files...)
			}
		},
		Children: []Widget{
			GroupBox{
				Title:  "1. Chọn file / thư mục cần đặt mật khẩu (hoặc kéo thả vào cửa sổ này)",
				Layout: HBox{},
				Children: []Widget{
					ListBox{AssignTo: &u.lb, MinSize: Size{Height: 140}, MultiSelection: true},
					Composite{
						Layout: VBox{MarginsZero: true},
						Children: []Widget{
							PushButton{AssignTo: &btnThemFile, Text: "Thêm file...", OnClicked: u.chonFile},
							PushButton{AssignTo: &btnThemTM, Text: "Thêm thư mục...", OnClicked: u.chonThuMuc},
							PushButton{AssignTo: &btnBo, Text: "Bỏ mục đã chọn", OnClicked: u.boMucChon},
							PushButton{AssignTo: &btnXoa, Text: "Xoá danh sách", OnClicked: func() { u.datDanhSach(nil) }},
							VSpacer{},
						},
					},
				},
			},
			GroupBox{
				Title:  "2. Tuỳ chọn",
				Layout: Grid{Columns: 3},
				Children: []Widget{
					Label{Text: "Mật khẩu:"},
					LineEdit{AssignTo: &u.edMatKhau, Text: MatKhauMacDinh, PasswordMode: true},
					CheckBox{AssignTo: &u.cbHienMK, Text: "Hiện mật khẩu", OnCheckedChanged: func() {
						u.edMatKhau.SetPasswordMode(!u.cbHienMK.Checked())
					}},
					CheckBox{AssignTo: &u.cbGhiDe, ColumnSpan: 3,
						Text: "Ghi đè lên file gốc (nếu bỏ chọn: lưu bản có mật khẩu vào thư mục mới \"..._co_mat_khau\")"},
					CheckBox{AssignTo: &u.cbDeQuy, ColumnSpan: 3, Checked: true, Text: "Gồm cả các thư mục con"},
					CheckBox{AssignTo: &u.cbNenZip, ColumnSpan: 3, Checked: true,
						Text: "File khác (ảnh, .txt, .doc/.xls đời cũ...): nén thành .zip có mật khẩu"},
				},
			},
			Composite{
				Layout: HBox{MarginsZero: true},
				Children: []Widget{
					PushButton{AssignTo: &u.btnChay, Text: "ĐẶT MẬT KHẨU", MinSize: Size{Width: 170, Height: 38},
						Font: Font{Family: "Segoe UI", PointSize: 11, Bold: true}, OnClicked: u.chay},
					PushButton{AssignTo: &u.btnMo, Text: "Mở thư mục kết quả", Enabled: false, MinSize: Size{Height: 38},
						OnClicked: func() {
							if u.thuMucMoi != "" {
								_ = exec.Command("explorer.exe", u.thuMucMoi).Start()
							}
						}},
					HSpacer{},
				},
			},
			ProgressBar{AssignTo: &u.pb, MinValue: 0, MaxValue: 100},
			Label{AssignTo: &u.lblTT, Text: "Sẵn sàng. Chọn file/thư mục rồi bấm \"ĐẶT MẬT KHẨU\"."},
			TextEdit{AssignTo: &u.log, ReadOnly: true, VScroll: true, MinSize: Size{Height: 150},
				Font: Font{Family: "Consolas", PointSize: 9}},
		},
	}.Create()
	if err != nil {
		walk.MsgBox(nil, "Lỗi", "Không mở được cửa sổ: "+err.Error(), walk.MsgBoxIconError)
		return
	}
	u.nutKhac = []*walk.PushButton{btnThemFile, btnThemTM, btnBo, btnXoa}
	u.datDanhSach(u.mucChon)
	app.Run()
}

func (u *ungDung) them(ds ...string) {
	co := map[string]bool{}
	for _, p := range u.mucChon {
		co[strings.ToLower(p)] = true
	}
	moi := append([]string{}, u.mucChon...)
	for _, p := range ds {
		if p == "" || co[strings.ToLower(p)] {
			continue
		}
		co[strings.ToLower(p)] = true
		moi = append(moi, p)
	}
	u.datDanhSach(moi)
}

func (u *ungDung) datDanhSach(ds []string) {
	u.mucChon = ds
	hien := make([]string, len(ds))
	for i, p := range ds {
		if st, err := os.Stat(p); err == nil && st.IsDir() {
			hien[i] = "[Thư mục]  " + p
		} else {
			hien[i] = p
		}
	}
	_ = u.lb.SetModel(hien)
}

func (u *ungDung) chonFile() {
	dlg := &walk.FileDialog{Title: "Chọn các file cần đặt mật khẩu",
		Filter: "Tất cả file (*.*)|*.*|Word, Excel, PowerPoint, PDF|*.docx;*.xlsx;*.pptx;*.docm;*.xlsm;*.pptm;*.pdf"}
	if ok, err := dlg.ShowOpenMultiple(u.mw); err == nil && ok {
		u.them(dlg.FilePaths...)
	}
}

func (u *ungDung) chonThuMuc() {
	dlg := &walk.FileDialog{Title: "Chọn thư mục cần đặt mật khẩu"}
	if ok, err := dlg.ShowBrowseFolder(u.mw); err == nil && ok {
		u.them(dlg.FilePath)
	}
}

func (u *ungDung) boMucChon() {
	chon := map[int]bool{}
	for _, i := range u.lb.SelectedIndexes() {
		chon[i] = true
	}
	if len(chon) == 0 {
		return
	}
	var con []string
	for i, p := range u.mucChon {
		if !chon[i] {
			con = append(con, p)
		}
	}
	u.datDanhSach(con)
}

func (u *ungDung) ghiLog(s string) { u.log.AppendText(s + "\r\n") }

func (u *ungDung) khoa(dangChay bool) {
	u.dangChay = dangChay
	u.btnChay.SetEnabled(!dangChay)
	for _, b := range u.nutKhac {
		b.SetEnabled(!dangChay)
	}
	for _, w := range []walk.Widget{u.edMatKhau, u.cbHienMK, u.cbGhiDe, u.cbDeQuy, u.cbNenZip, u.lb} {
		w.SetEnabled(!dangChay)
	}
}

func (u *ungDung) chay() {
	if len(u.mucChon) == 0 {
		walk.MsgBox(u.mw, "Chưa chọn file", "Hãy thêm file hoặc thư mục (hoặc kéo thả vào cửa sổ).", walk.MsgBoxIconInformation)
		return
	}
	mk := u.edMatKhau.Text()
	if mk == "" {
		walk.MsgBox(u.mw, "Thiếu mật khẩu", "Hãy nhập mật khẩu.", walk.MsgBoxIconWarning)
		return
	}
	tc := TuyChon{MatKhau: mk, GhiDe: u.cbGhiDe.Checked(), DeQuy: u.cbDeQuy.Checked(), NenZip: u.cbNenZip.Checked()}
	if tc.GhiDe && walk.MsgBox(u.mw, "Xác nhận ghi đè",
		"Mật khẩu sẽ được đặt THẲNG lên file gốc (file loại khác được thay bằng bản .zip).\n"+
			"Nếu quên mật khẩu sẽ không mở lại được file.\n\nTiếp tục?",
		walk.MsgBoxYesNo|walk.MsgBoxIconWarning) != walk.DlgCmdYes {
		return
	}

	ds, err := LapDanhSach(u.mucChon, tc)
	if err != nil {
		walk.MsgBox(u.mw, "Lỗi", err.Error(), walk.MsgBoxIconError)
		return
	}
	if len(ds) == 0 {
		walk.MsgBox(u.mw, "Không có file", "Không tìm thấy file nào trong các mục đã chọn.", walk.MsgBoxIconInformation)
		return
	}

	// Thư mục để nút "Mở thư mục kết quả" mở ra: lấy theo mục đầu tiên.
	if st, err := os.Stat(u.mucChon[0]); err == nil {
		abs, _ := filepath.Abs(u.mucChon[0])
		u.thuMucMoi = ThuMucKetQua(abs, st.IsDir(), tc)
	}

	u.khoa(true)
	u.btnMo.SetEnabled(false)
	u.pb.SetRange(0, len(ds))
	u.pb.SetValue(0)
	u.ghiLog(fmt.Sprintf("=== Bắt đầu: %d file ===", len(ds)))

	go func() {
		ok, bq, lo := 0, 0, 0
		for i, v := range ds {
			kq := xuLyAnToan(v, tc)
			switch kq.TrangThai {
			case "OK":
				ok++
			case "BỎ QUA":
				bq++
			default:
				lo++
			}
			dong := fmt.Sprintf("[%s] %s  (%s)", kq.TrangThai, v.HienThi, kq.ChiTiet)
			n := i + 1
			u.mw.Synchronize(func() {
				u.ghiLog(dong)
				u.pb.SetValue(n)
				u.lblTT.SetText(fmt.Sprintf("Đang xử lý %d/%d...", n, len(ds)))
			})
		}
		u.mw.Synchronize(func() {
			tom := fmt.Sprintf("Xong: %d file đã đặt mật khẩu, %d bỏ qua, %d lỗi.", ok, bq, lo)
			u.ghiLog("=== " + tom + " ===\r\n")
			u.lblTT.SetText(tom + "  Có thể chọn tiếp file khác.")
			u.khoa(false)
			_, err := os.Stat(u.thuMucMoi)
			u.btnMo.SetEnabled(err == nil)
			if lo == 0 {
				u.datDanhSach(nil) // xoá danh sách để chọn đợt tiếp theo; có lỗi thì giữ lại để thử lại
			}
			icon := walk.MsgBoxIconInformation
			if lo > 0 {
				icon = walk.MsgBoxIconWarning
			}
			walk.MsgBox(u.mw, "Hoàn tất", tom, icon)
		})
	}()
}

func xuLyAnToan(v Viec, tc TuyChon) (kq KetQua) {
	defer func() {
		if r := recover(); r != nil {
			kq = KetQua{Nguon: v.Nguon, TrangThai: "LỖI", ChiTiet: fmt.Sprint(r)}
		}
	}()
	return XuLy(v, tc)
}
