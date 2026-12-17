@echo off
chcp 65001 >nul
cd /d "%~dp0"
python -m pip install -q -r requirements.txt
if "%~1"=="" (
  python dat_mat_khau.py
) else (
  python dat_mat_khau.py %*
)
pause
