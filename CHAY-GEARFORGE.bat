@echo off
chcp 65001 >nul
cd /d "%~dp0"
echo ============================================
echo   GearForge - Shop gaming gear (ban local)
echo ============================================
echo.
where docker >nul 2>nul
if errorlevel 1 (
  echo [LOI] Chua tim thay Docker.
  echo Hay cai Docker Desktop tu https://www.docker.com/products/docker-desktop/
  echo roi mo Docker Desktop len, cho no chay xong, sau do bam dup file nay lai.
  pause
  exit /b 1
)
docker info >nul 2>nul
if errorlevel 1 (
  echo [LOI] Docker chua chay.
  echo Hay mo Docker Desktop, cho bieu tuong Docker bao dang chay,
  echo roi bam dup file nay lai.
  pause
  exit /b 1
)
echo Dang build va khoi dong GearForge...
echo Lan dau co the mat vai phut. Giu cua so nay mo trong luc dung.
echo.
start "" cmd /c "timeout /t 20 /nobreak >nul && start http://localhost:5173"
docker compose up --build
echo.
echo GearForge da dung. De tat han, chay: docker compose down
pause
