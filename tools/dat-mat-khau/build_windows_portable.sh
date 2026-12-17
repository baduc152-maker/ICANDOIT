#!/usr/bin/env bash
# Đóng gói bản chạy ngay cho Windows 64-bit (kèm sẵn Python, không cần cài đặt).
# Chạy trên Linux/macOS: bash build_windows_portable.sh  -> dist/DatMatKhau-Windows-portable.zip
set -euo pipefail
PYVER=3.12.8
HERE="$(cd "$(dirname "$0")" && pwd)"
W="$(mktemp -d)"; trap 'rm -rf "$W"' EXIT
B="$W/DatMatKhau"; P="$B/app/python"; mkdir -p "$B/app"

# 1) Python cho Windows (gói chính thức trên NuGet)
curl -sSL -o "$W/py.nupkg" "https://api.nuget.org/v3-flatcontainer/python/$PYVER/python.$PYVER.nupkg"
unzip -q "$W/py.nupkg" 'tools/*' -d "$W/py"; mv "$W/py/tools" "$P"
rm -rf "$P"/{include,libs,Scripts} "$P"/Lib/site-packages/* \
       "$P"/Lib/{test,idlelib,ensurepip,tkinter,turtledemo,lib2to3,pydoc_data,venv}

# 2) Thư viện bản Windows
pip download -q -d "$W/whl" --platform win_amd64 --python-version 3.12 --implementation cp \
  --only-binary=:all: -r "$HERE/requirements.txt"
for w in "$W"/whl/*.whl; do unzip -q -o "$w" -d "$P/Lib/site-packages"; done
find "$P" -name __pycache__ -prune -exec rm -rf {} +

# 3) Script + file chạy + hướng dẫn (dòng kết thúc kiểu Windows)
cp "$HERE/dat_mat_khau.py" "$B/app/"
printf '@echo off\r\nchcp 65001 >nul\r\ntitle Dat mat khau cho file\r\n"%%~dp0app\\python\\python.exe" -I "%%~dp0app\\dat_mat_khau.py" %%*\r\necho.\r\npause\r\n' > "$B/DAT_MAT_KHAU.bat"
sed 's/$/\r/' "$HERE/HUONG_DAN.txt" > "$B/HUONG_DAN.txt"

mkdir -p "$HERE/dist"; rm -f "$HERE/dist/DatMatKhau-Windows-portable.zip"
(cd "$W" && zip -q -r -9 "$HERE/dist/DatMatKhau-Windows-portable.zip" DatMatKhau)
echo "Đã tạo: $HERE/dist/DatMatKhau-Windows-portable.zip"
