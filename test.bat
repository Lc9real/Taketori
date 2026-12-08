
@echo off
setlocal

set BASE=http://localhost:8000
set USERNAME=Admin
set PASSWORD=AdminPassword123

echo === 1. LOGIN ===
curl -s -X POST "%BASE%/api/login" -H "Content-Type: application/json" -d "{\"username\":\"%USERNAME%\",\"password\":\"%PASSWORD%\"}" -o login.json
type login.json
echo.

for /f "delims=" %%T in ('powershell -NoProfile -Command "(Get-Content login.json | ConvertFrom-Json).token"') do set TOKEN=%%T
for /f "delims=" %%U in ('powershell -NoProfile -Command "(Get-Content login.json | ConvertFrom-Json).user_id"') do set USER_ID=%%U

if "%TOKEN%"=="" (
    echo Login failed or token missing.
    goto end
)

if "%USER_ID%"=="" (
    echo User ID missing from login response.
    goto end
)

set AUTH=Authorization: Bearer %TOKEN%

echo User ID: %USER_ID%

echo.
echo === 2. START SESSION ===
curl -s -X POST "%BASE%/api/sessions/start" -H "%AUTH%" -H "Content-Type: application/json" -o session.json
type session.json
echo.

for /f "delims=" %%S in ('powershell -NoProfile -Command "(Get-Content session.json | ConvertFrom-Json).session_id"') do set SESSION_ID=%%S

if "%SESSION_ID%"=="" (
    echo Could not extract session_id. Aborting session tests.
    goto end
)

echo Session ID: %SESSION_ID%

echo.
echo === 3. FINISH TRIAL ===
curl -i -X POST "%BASE%/api/sessions/trial" -H "%AUTH%" -H "Content-Type: application/json" -d "{\"session_id\":%SESSION_ID%,\"learning_time_ms\":1000,\"recalled_number\":12345678,\"recall_time_ms\":2000}"

echo.
echo === 4. FINISH SESSION ===
curl -i -X POST "%BASE%/api/sessions/finish" -H "%AUTH%" -H "Content-Type: application/json" -d "{\"session_id\":%SESSION_ID%,\"learning_time_ms\":1000,\"recalled_number\":12345678,\"recall_time_ms\":2000}"

echo.
echo === 5. GET USER SESSIONS ===
curl -i -X GET "%BASE%/api/users/%USER_ID%/sessions" -H "%AUTH%"

echo.
echo === 6. GET SESSION ===
curl -i -X GET "%BASE%/api/sessions/%SESSION_ID%" -H "%AUTH%"

echo.
echo === 7. CREATE USER ===
curl -i -X POST "%BASE%/api/users/create" -H "%AUTH%" -H "Content-Type: application/json" -d "{\"username\":\"testuser\",\"password\":\"testpassword123\"}"

echo.
echo === 8. ASSIGN ROLE ===
curl -i -X POST "%BASE%/api/users/assign" -H "%AUTH%" -H "Content-Type: application/json" -d "{\"id\":2,\"role\":\"client\"}"

echo.
echo === 9. LOGOUT ===
curl -i -X POST "%BASE%/api/logout" -H "%AUTH%"

:end
echo.
echo === TESTS FINISHED ===
pause
