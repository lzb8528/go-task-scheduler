# ==============================================
# 分布式任务调度系统 - 课堂演示测试脚本 (Windows PowerShell)
# 使用方式: powershell -ExecutionPolicy Bypass -File .\scripts	est_v3.ps1
# ==============================================

$BASE_URL = "http://localhost:8080"

function Print-Step {
    param([string]$msg)
    Write-Host ""
    Write-Host "========================================" -ForegroundColor Blue
    Write-Host "  $msg" -ForegroundColor Yellow
    Write-Host "========================================" -ForegroundColor Blue
}

function Print-OK {
    param([string]$msg)
    Write-Host " OK $msg" -ForegroundColor Green
}

function Submit-Task {
    param([string]$Name, [string]$Type, [string]$Params, [string]$ScheduledAt)
    $body = @{
        name         = $Name
        type         = $Type
        params       = $Params
        scheduled_at = $ScheduledAt
    } | ConvertTo-Json -Compress
    return Invoke-RestMethod -Uri "$BASE_URL/api/v1/tasks" -Method Post -Body ([System.Text.Encoding]::UTF8.GetBytes($body)) -ContentType "application/json; charset=utf-8"
}

# ---------- Step 1: Health Check ----------
Print-Step "Step 1: Health Check"
$resp = Invoke-RestMethod -Uri "$BASE_URL/health" -Method Get
$resp | ConvertTo-Json
Print-OK "Service is running"

# ---------- Step 2: Submit print_log task (5s later) ----------
Print-Step "Step 2: Submit task - print_log after 5s"

$time5s = (Get-Date).AddSeconds(5).ToString("yyyy-MM-ddTHH:mm:ss+08:00")
$time15s = (Get-Date).AddSeconds(15).ToString("yyyy-MM-ddTHH:mm:ss+08:00")
$time25s = (Get-Date).AddSeconds(25).ToString("yyyy-MM-ddTHH:mm:ss+08:00")

$resp1 = Submit-Task -Name "demo-print-log" -Type "print_log" -Params "Hello! I am a scheduled task!" -ScheduledAt $time5s
$resp1 | ConvertTo-Json
$taskId1 = $resp1.data.id
Print-OK "Task ID: $taskId1 (will execute in 5s)"

# ---------- Step 3: Submit http_callback task (15s later) ----------
Print-Step "Step 3: Submit task - http_callback after 15s"

$httpParams = ("{0}url{0}:{0}http://httpbin.org/post{0},{0}method{0}:{0}POST{0}" -f [char]34)
$resp2 = Submit-Task -Name "demo-http-callback" -Type "http_callback" -Params $httpParams -ScheduledAt $time15s
$resp2 | ConvertTo-Json
$taskId2 = $resp2.data.id
Print-OK "Task ID: $taskId2 (will execute in 15s)"

# ---------- Step 4: Submit email task then cancel it ----------
Print-Step "Step 4: Submit email task - then cancel immediately"

$resp3 = Submit-Task -Name "demo-email-to-cancel" -Type "send_email" -Params "student@university.com" -ScheduledAt $time25s
$taskId3 = $resp3.data.id
Print-OK "Email task submitted, ID: $taskId3"

Write-Host ""
Write-Host "Cancelling task[$taskId3]..." -ForegroundColor Cyan
$cancelResp = Invoke-RestMethod -Uri "$BASE_URL/api/v1/tasks/$taskId3" -Method Delete
$cancelResp | ConvertTo-Json
Print-OK "Task cancelled, it will not be executed"

# ---------- Step 5: Query task status (before execution) ----------
Print-Step "Step 5: Query task[$taskId1] status (before execution, should be pending)"
$taskResp = Invoke-RestMethod -Uri "$BASE_URL/api/v1/tasks/$taskId1" -Method Get
$taskResp | ConvertTo-Json

# ---------- Step 6: List all tasks ----------
Print-Step "Step 6: List all tasks"
$listResp = Invoke-RestMethod -Uri "$BASE_URL/api/v1/tasks?page=1&size=10" -Method Get
$listResp | ConvertTo-Json

# ---------- Wait for execution ----------
Write-Host ""
Write-Host "Waiting 7s for task[$taskId1] to complete..." -ForegroundColor Yellow
for ($i = 7; $i -ge 1; $i--) {
    Write-Host -NoNewline "  Countdown: ${i}s `r"
    Start-Sleep -Seconds 1
}
Write-Host ""

# ---------- Step 7: Query again (after execution) ----------
Print-Step "Step 7: Query task[$taskId1] status (after execution, should be success)"
$taskResp2 = Invoke-RestMethod -Uri "$BASE_URL/api/v1/tasks/$taskId1" -Method Get
$taskResp2 | ConvertTo-Json

# ---------- Step 8: Filter by status ----------
Print-Step "Step 8: Filter tasks by status=success"
$successResp = Invoke-RestMethod -Uri "$BASE_URL/api/v1/tasks?status=success" -Method Get
$successResp | ConvertTo-Json

Print-Step "Step 9: Filter tasks by status=cancelled"
$cancelledResp = Invoke-RestMethod -Uri "$BASE_URL/api/v1/tasks?status=cancelled" -Method Get
$cancelledResp | ConvertTo-Json

Write-Host ""
Write-Host "========================================" -ForegroundColor Green
Write-Host "  Demo Complete!" -ForegroundColor Green
Write-Host "========================================" -ForegroundColor Green
