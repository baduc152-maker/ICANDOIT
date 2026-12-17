#!/usr/bin/env python3
"""Tự động đặt mật khẩu cho tất cả các file trong một thư mục (hoặc từng file).

- Word/Excel/PowerPoint (.docx .xlsx .pptx .docm .xlsm .pptm): mã hoá chuẩn Office,
  mở bằng Office sẽ hỏi mật khẩu.
- PDF: mã hoá AES-256, mở bằng trình đọc PDF sẽ hỏi mật khẩu.
- Các loại file khác (ảnh, .doc/.xls cũ, .txt, ...): nén vào file .zip mã hoá AES-256
  (giải nén bằng 7-Zip/WinRAR với mật khẩu).

Mặc định file gốc KHÔNG bị sửa: kết quả được ghi vào thư mục mới "<tên>_co_mat_khau".
Dùng --ghi-de để đặt mật khẩu trực tiếp lên file gốc.
"""
from __future__ import annotations

import argparse
import io
import os
import shutil
import sys
import tempfile
from pathlib import Path

MAT_KHAU_MAC_DINH = "0101296385"

OFFICE_EXT = {".docx", ".xlsx", ".pptx", ".docm", ".xlsm", ".pptm", ".dotx", ".xltx", ".potx"}
PDF_EXT = {".pdf"}
BO_QUA_TEN = {"desktop.ini", "thumbs.db", ".ds_store"}


def _can_thu_vien():
    thieu = []
    for mod, pkg in (("msoffcrypto", "msoffcrypto-tool"), ("pypdf", "pypdf"),
                     ("pyzipper", "pyzipper"), ("cryptography", "cryptography")):
        try:
            __import__(mod)
        except ImportError:
            thieu.append(pkg)
    if thieu:
        sys.exit("Thiếu thư viện. Hãy chạy:\n  pip install " + " ".join(thieu))


# ---------- Kiểm tra file đã có mật khẩu chưa ----------

def office_da_ma_hoa(path: Path) -> bool:
    import msoffcrypto
    try:
        with open(path, "rb") as f:
            return msoffcrypto.OfficeFile(f).is_encrypted()
    except Exception:
        return False


def pdf_da_ma_hoa(path: Path) -> bool:
    from pypdf import PdfReader
    try:
        return PdfReader(str(path)).is_encrypted
    except Exception:
        return False


def zip_da_ma_hoa(path: Path) -> bool:
    import zipfile
    try:
        with zipfile.ZipFile(path) as zf:
            infos = zf.infolist()
            return bool(infos) and all(i.flag_bits & 0x1 for i in infos)
    except Exception:
        return False


# ---------- Mã hoá ----------

def ma_hoa_office(src: Path, dst: Path, mk: str) -> None:
    from msoffcrypto.format.ooxml import OOXMLFile
    with open(src, "rb") as f:
        data = f.read()
    out = io.BytesIO()
    OOXMLFile(io.BytesIO(data)).encrypt(mk, out)
    _ghi_an_toan(dst, out.getvalue())


def ma_hoa_pdf(src: Path, dst: Path, mk: str) -> None:
    from pypdf import PdfReader, PdfWriter
    reader = PdfReader(str(src))
    writer = PdfWriter(clone_from=reader)
    writer.encrypt(user_password=mk, owner_password=mk, algorithm="AES-256")
    out = io.BytesIO()
    writer.write(out)
    _ghi_an_toan(dst, out.getvalue())


def ma_hoa_zip(src: Path, dst: Path, mk: str) -> None:
    import pyzipper
    out = io.BytesIO()
    with pyzipper.AESZipFile(out, "w", compression=pyzipper.ZIP_DEFLATED,
                             encryption=pyzipper.WZ_AES) as zf:
        zf.setpassword(mk.encode("utf-8"))
        zf.write(src, arcname=src.name)
    _ghi_an_toan(dst, out.getvalue())


def _ghi_an_toan(dst: Path, data: bytes) -> None:
    """Ghi ra file tạm rồi mới thay thế, tránh hỏng file nếu bị ngắt giữa chừng."""
    dst.parent.mkdir(parents=True, exist_ok=True)
    fd, tmp = tempfile.mkstemp(dir=dst.parent, prefix=".tmp_", suffix=dst.suffix)
    try:
        with os.fdopen(fd, "wb") as f:
            f.write(data)
        os.replace(tmp, dst)
    except BaseException:
        if os.path.exists(tmp):
            os.remove(tmp)
        raise


# ---------- Xử lý ----------

def xu_ly_file(src: Path, dst_dir: Path, mk: str, ghi_de: bool, nen_zip: bool) -> str:
    ext = src.suffix.lower()
    if ext in OFFICE_EXT:
        if office_da_ma_hoa(src):
            return "BỎ QUA (đã có mật khẩu)"
        dst = src if ghi_de else dst_dir / src.name
        ma_hoa_office(src, dst, mk)
        return "OK (Office)"
    if ext in PDF_EXT:
        if pdf_da_ma_hoa(src):
            return "BỎ QUA (đã có mật khẩu)"
        dst = src if ghi_de else dst_dir / src.name
        ma_hoa_pdf(src, dst, mk)
        return "OK (PDF)"
    if ext == ".zip" and zip_da_ma_hoa(src):
        return "BỎ QUA (đã có mật khẩu)"
    if not nen_zip:
        return "BỎ QUA (định dạng không hỗ trợ mật khẩu trực tiếp)"
    dst = (src.parent if ghi_de else dst_dir) / (src.name + ".zip")
    ma_hoa_zip(src, dst, mk)
    if ghi_de:
        src.unlink()
    return "OK (ZIP mã hoá)"


def liet_ke_file(goc: Path, de_quy: bool, bo_qua: Path | None):
    if goc.is_file():
        yield goc
        return
    it = goc.rglob("*") if de_quy else goc.glob("*")
    for p in sorted(it):
        if not p.is_file():
            continue
        if bo_qua and (p == bo_qua or bo_qua in p.parents):
            continue
        if p.name.lower() in BO_QUA_TEN or p.name.startswith((".tmp_", "~$")):
            continue
        yield p


def chon_thu_muc_windows() -> str:
    """Mở hộp thoại chọn thư mục của Windows (qua PowerShell). Trả về '' nếu huỷ/lỗi."""
    import subprocess
    ps = (
        "[Console]::OutputEncoding=[Text.Encoding]::UTF8;"
        "Add-Type -AssemblyName System.Windows.Forms;"
        "$d=New-Object System.Windows.Forms.FolderBrowserDialog;"
        "$d.Description='Chọn thư mục cần đặt mật khẩu';"
        "$d.ShowNewFolderButton=$false;"
        "if($d.ShowDialog() -eq 'OK'){Write-Output $d.SelectedPath}"
    )
    try:
        r = subprocess.run(["powershell", "-NoProfile", "-STA", "-Command", ps],
                           capture_output=True, timeout=600)
        return r.stdout.decode("utf-8", "ignore").strip()
    except Exception:
        return ""


def main(argv=None) -> int:
    ap = argparse.ArgumentParser(description="Tự động đặt mật khẩu cho tất cả các file.")
    ap.add_argument("duong_dan", nargs="?", help="Thư mục hoặc file cần đặt mật khẩu")
    ap.add_argument("-p", "--mat-khau", default=MAT_KHAU_MAC_DINH,
                    help=f"Mật khẩu (mặc định: {MAT_KHAU_MAC_DINH})")
    ap.add_argument("-o", "--thu-muc-ra", help="Thư mục lưu kết quả (mặc định: <tên>_co_mat_khau)")
    ap.add_argument("--ghi-de", action="store_true",
                    help="Đặt mật khẩu trực tiếp lên file gốc (không tạo bản sao)")
    ap.add_argument("--khong-de-quy", action="store_true", help="Không xử lý thư mục con")
    ap.add_argument("--khong-nen-zip", action="store_true",
                    help="Bỏ qua file không phải Office/PDF thay vì nén ZIP có mật khẩu")
    args = ap.parse_args(argv)

    _can_thu_vien()

    tuong_tac = not args.duong_dan
    duong_dan = args.duong_dan
    if tuong_tac and os.name == "nt":
        print("Đang mở hộp thoại chọn thư mục...")
        duong_dan = chon_thu_muc_windows()
    if not duong_dan:
        duong_dan = input("Nhập (hoặc kéo thả) thư mục/file cần đặt mật khẩu: ").strip().strip('"')
    if not duong_dan:
        print("Chưa chọn thư mục.")
        return 1
    if tuong_tac and not args.ghi_de:
        tl = input("Ghi đè lên file gốc? (c = có / Enter = không, tạo bản sao riêng): ").strip().lower()
        args.ghi_de = tl in ("c", "co", "có", "y", "yes")
    goc = Path(duong_dan).expanduser().resolve()
    if not goc.exists():
        print(f"Không tìm thấy: {goc}")
        return 1

    thu_muc_goc = goc if goc.is_dir() else goc.parent
    if args.ghi_de:
        ra = None
    elif args.thu_muc_ra:
        ra = Path(args.thu_muc_ra).expanduser().resolve()
    else:
        ra = thu_muc_goc.parent / f"{thu_muc_goc.name}_co_mat_khau" if goc.is_dir() \
            else goc.parent / "co_mat_khau"

    print(f"Nguồn   : {goc}")
    print(f"Kết quả : {'GHI ĐÈ file gốc' if ra is None else ra}")
    print(f"Mật khẩu: {args.mat_khau}\n")

    dem = {"ok": 0, "bo_qua": 0, "loi": 0}
    for f in liet_ke_file(goc, not args.khong_de_quy, ra):
        dst_dir = None if ra is None else ra / f.parent.relative_to(thu_muc_goc)
        try:
            kq = xu_ly_file(f, dst_dir, args.mat_khau, args.ghi_de, not args.khong_nen_zip)
            if kq.startswith("BỎ QUA") and ra is not None:
                # vẫn chép sang thư mục kết quả để đủ bộ file
                dst_dir.mkdir(parents=True, exist_ok=True)
                shutil.copy2(f, dst_dir / f.name)
            dem["ok" if kq.startswith("OK") else "bo_qua"] += 1
        except Exception as e:  # noqa: BLE001
            kq = f"LỖI: {e}"
            dem["loi"] += 1
        print(f"[{kq}] {f.relative_to(thu_muc_goc)}")

    print(f"\nXong: {dem['ok']} file đã đặt mật khẩu, {dem['bo_qua']} bỏ qua, {dem['loi']} lỗi.")
    return 0 if dem["loi"] == 0 else 2


if __name__ == "__main__":
    sys.exit(main())
