@echo off
echo ========================================
echo SEEDING DATABASE WITH DUMMY DATA
echo ========================================
echo.

REM Load environment variables
for /f "tokens=1,2 delims==" %%a in ('type .env ^| findstr /v "^#"') do set %%a=%%b

REM Execute seed data SQL
echo Running seed_data.sql...
psql -h %DB_HOST% -p %DB_PORT% -U %DB_USER% -d %DB_NAME% -f migrations\seed_data.sql

echo.
echo ========================================
echo DATABASE SEEDING COMPLETED!
echo ========================================
echo.
echo Login credentials:
echo - Username: admin
echo - Password: admin123
echo.
echo - Username: staff1
echo - Password: admin123
echo.
echo - Username: staff2
echo - Password: admin123
echo.
pause
