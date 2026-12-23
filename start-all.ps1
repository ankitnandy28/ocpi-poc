# Start the two Echo applications: Mock CPO first, then Mock eMSP.
Set-Location $PSScriptRoot

Write-Host "Starting Mock CPO (port 8081)..."
Start-Process powershell -ArgumentList "-NoExit", "-Command", "Set-Location '$PSScriptRoot'; go run .\cmd\mock-cpo"
Start-Sleep -Seconds 2

Write-Host "Starting Mock eMSP (port 8083)..."
Start-Process powershell -ArgumentList "-NoExit", "-Command", "Set-Location '$PSScriptRoot'; go run .\cmd\mock-emsp"

Write-Host "Started the two Echo applications. Check both terminal windows for startup and registration logs."
