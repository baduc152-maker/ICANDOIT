# Tool tự động đặt mật khẩu cho file

Đặt mật khẩu **0101296385** (mặc định, đổi được) cho file Word, Excel, PowerPoint, PDF
và các loại file khác.

## Dùng ngay: `dist/DatMatKhau.exe`

Một file `.exe` duy nhất, không cần cài đặt gì (Windows 10/11 64-bit).

1. Nhấp đúp `DatMatKhau.exe` để mở màn hình thao tác.
2. Bấm **Thêm file...** / **Thêm thư mục...**, hoặc kéo thả file/thư mục vào cửa sổ.
3. Kiểm tra mật khẩu và các tuỳ chọn, bấm **ĐẶT MẬT KHẨU**.
4. Xong một đợt, cửa sổ vẫn mở: chọn tiếp file khác và bấm lại, không cần tắt đi bật lại.
   Nút **Mở thư mục kết quả** mở nơi lưu file vừa xử lý.

| Loại file | Cách bảo vệ |
|---|---|
| `.docx .xlsx .pptx` (và `.docm .xlsm .pptm`…) | Mã hoá chuẩn Office – mở bằng Word/Excel/PowerPoint sẽ hỏi mật khẩu |
| `.pdf` | Mã hoá AES-256 – mở bằng trình đọc PDF sẽ hỏi mật khẩu |
| Các loại khác (ảnh, `.txt`, `.doc/.xls` đời cũ, …) | Nén thành `tên_file.zip` mã hoá AES-256 (mở bằng 7-Zip/WinRAR) |

- Mặc định file gốc giữ nguyên; bản có mật khẩu nằm ở thư mục `<tên thư mục>_co_mat_khau`
  (hoặc thư mục `co_mat_khau` cạnh file, nếu chọn từng file).
- Tích **Ghi đè lên file gốc** để đặt mật khẩu thẳng lên file gốc (có hỏi xác nhận).
- File đã có mật khẩu sẽ được bỏ qua.
- Nếu Windows báo "Windows protected your PC": bấm **More info → Run anyway**
  (file chưa được ký số nên SmartScreen cảnh báo).

> ⚠️ Quên mật khẩu sẽ không mở lại được file. Nên sao lưu trước khi dùng chế độ ghi đè.

## Mã nguồn

- `exe/` – mã nguồn Go của `DatMatKhau.exe`
  - `core.go`: phần đặt mật khẩu, `gui_windows.go`: màn hình thao tác,
    `main_other.go`: bản dòng lệnh cho Linux/macOS (để kiểm thử).
  - Build lại: `bash exe/build.sh` (cần Go), kiểm thử: `cd exe && go test ./...`
- `dat_mat_khau.py` – bản dòng lệnh Python (cần cài Python + `pip install -r requirements.txt`).
