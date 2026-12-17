# Tool tự động đặt mật khẩu cho file

Đặt mật khẩu **0101296385** (mặc định) cho tất cả các file trong một thư mục, kể cả thư mục con.

| Loại file | Cách bảo vệ |
|---|---|
| `.docx .xlsx .pptx` (và `.docm .xlsm .pptm`) | Mã hoá chuẩn Office – mở bằng Word/Excel/PowerPoint sẽ hỏi mật khẩu |
| `.pdf` | Mã hoá AES-256 – mở bằng trình đọc PDF sẽ hỏi mật khẩu |
| Các loại khác (ảnh, `.txt`, `.doc/.xls` đời cũ, …) | Nén thành `tên_file.zip` mã hoá AES-256 (mở bằng 7-Zip/WinRAR) |

File đã có mật khẩu sẵn sẽ được bỏ qua.

## Cài đặt

Cần Python 3.9+.

```bash
pip install -r requirements.txt
```

## Sử dụng

**Windows:** kéo-thả thư mục vào file `dat_mat_khau.bat` (hoặc nhấp đúp rồi nhập đường dẫn).

**Dòng lệnh:**

```bash
# An toàn: tạo bản có mật khẩu trong thư mục mới "TaiLieu_co_mat_khau", file gốc giữ nguyên
python dat_mat_khau.py "D:\TaiLieu"

# Đặt mật khẩu trực tiếp lên file gốc
python dat_mat_khau.py "D:\TaiLieu" --ghi-de

# Đổi mật khẩu khác / chọn thư mục kết quả
python dat_mat_khau.py "D:\TaiLieu" -p MatKhauKhac -o "D:\Ra"

# Chỉ xử lý Office + PDF, bỏ qua các file khác
python dat_mat_khau.py "D:\TaiLieu" --khong-nen-zip
```

> ⚠️ Khi dùng `--ghi-de`, hãy sao lưu trước. Nếu quên mật khẩu sẽ không mở lại được file.
