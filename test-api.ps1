# User Management API Test Script
Write-Host "`n=== User Management API Test ===" -ForegroundColor Cyan

# 1. Health Check
Write-Host "`n1. Health Check:" -ForegroundColor Yellow
Invoke-RestMethod -Uri "http://localhost:3000/health" | Format-List

# 2. Create User
Write-Host "`n2. Create User (Alice Johnson):" -ForegroundColor Yellow
$user1 = Invoke-RestMethod -Uri "http://localhost:3000/users" -Method POST -ContentType "application/json" -Body '{"name": "Alice Johnson", "dob": "1995-08-22"}'
$user1 | Format-List

# 3. Create Another User
Write-Host "`n3. Create User (Bob Williams):" -ForegroundColor Yellow
$user2 = Invoke-RestMethod -Uri "http://localhost:3000/users" -Method POST -ContentType "application/json" -Body '{"name": "Bob Williams", "dob": "2000-12-15"}'
$user2 | Format-List

# 4. Get User by ID (with age calculation)
Write-Host "`n4. Get User by ID (with age):" -ForegroundColor Yellow
$userDetail = Invoke-RestMethod -Uri "http://localhost:3000/users/$($user1.id)" -Method GET
$userDetail | Format-List

# 5. List All Users (with pagination)
Write-Host "`n5. List All Users:" -ForegroundColor Yellow
$userList = Invoke-RestMethod -Uri "http://localhost:3000/users?page=1&page_size=10" -Method GET
Write-Host "Total Users: $($userList.total)" -ForegroundColor Green
$userList.users | Format-Table -AutoSize

# 6. Update User
Write-Host "`n6. Update User:" -ForegroundColor Yellow
$updated = Invoke-RestMethod -Uri "http://localhost:3000/users/$($user1.id)" -Method PUT -ContentType "application/json" -Body '{"name": "Alice Smith", "dob": "1995-08-22"}'
$updated | Format-List

# 7. Get Updated User
Write-Host "`n7. Get Updated User:" -ForegroundColor Yellow
$updatedDetail = Invoke-RestMethod -Uri "http://localhost:3000/users/$($user1.id)" -Method GET
$updatedDetail | Format-List

# 8. Test Validation Error
Write-Host "`n8. Test Validation (missing name):" -ForegroundColor Yellow
try {
    Invoke-RestMethod -Uri "http://localhost:3000/users" -Method POST -ContentType "application/json" -Body '{"dob": "1990-01-01"}'
} catch {
    Write-Host "Error (Expected): $($_.Exception.Message)" -ForegroundColor Red
}

# 9. Test Not Found
Write-Host "`n9. Test Not Found (ID 999):" -ForegroundColor Yellow
try {
    Invoke-RestMethod -Uri "http://localhost:3000/users/999" -Method GET
} catch {
    Write-Host "Error (Expected): $($_.Exception.Message)" -ForegroundColor Red
}

Write-Host "`n=== All Tests Complete ===" -ForegroundColor Cyan
