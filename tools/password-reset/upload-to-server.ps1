param(
    [Parameter(Mandatory = $true)][string]$Server,
    [string]$User = "$env:USERNAME",
    [string]$RemotePath = "",
    [switch]$DryRun
)

$ErrorActionPreference = "Stop"
$BundleDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$BundleName = Split-Path -Leaf $BundleDir
$Archive = Join-Path $BundleDir "frontend-output.tar.gz"
$Target = $User + "@" + $Server
if ([string]::IsNullOrWhiteSpace($RemotePath)) { $RemotePath = "/home/$User" }

Write-Host "=== Alexandrie password-reset patch: upload ===" -ForegroundColor Cyan
Write-Host "Source: $BundleDir"
Write-Host "Target: ${Target}:$RemotePath"
Write-Host ""

foreach ($tool in @("ssh", "scp")) {
    if (-not (Get-Command $tool -ErrorAction SilentlyContinue)) {
        throw "$tool not found. Install the OpenSSH client: Add-WindowsCapability -Online -Name OpenSSH.Client~~~~0.0.1.0"
    }
}
if (-not (Test-Path -LiteralPath $Archive)) { throw "Missing $Archive" }

$sizeMb = [math]::Round((Get-Item -LiteralPath $Archive).Length / 1MB, 1)
$localHash = (Get-FileHash -LiteralPath $Archive -Algorithm SHA256).Hash
Write-Host ("Archive: {0:N1} MB, SHA-256 {1}" -f $sizeMb, $localHash)

if ($DryRun) {
    Write-Host ""
    Write-Host "DryRun: nothing is transferred. Commands that would run:" -ForegroundColor Yellow
    Write-Host "  scp -r `"$BundleDir`" ${Target}:$RemotePath/"
    Write-Host "  ssh $Target `"sha256sum $RemotePath/$BundleName/frontend-output.tar.gz`""
    Write-Host "  ssh $Target `"cd $RemotePath/$BundleName && chmod +x *.sh`""
    return
}

$tcp = Test-NetConnection -ComputerName $Server -Port 22 -WarningAction SilentlyContinue
if (-not $tcp.TcpTestSucceeded) { throw "Port 22 on $Server is closed or unreachable" }

Write-Host ""
Write-Host "Copying (the SSH password is asked once; scp shows no progress)..." -ForegroundColor Yellow
& scp -r "$BundleDir" "${Target}:$RemotePath/"
if ($LASTEXITCODE -ne 0) { throw "scp failed (exit code $LASTEXITCODE)" }

Write-Host ""
Write-Host "Verifying the checksum on the server..."
$remoteHash = (& ssh $Target "sha256sum '$RemotePath/$BundleName/frontend-output.tar.gz'" 2>$null)
if ($LASTEXITCODE -ne 0) { throw "could not read the file on the server" }
$remoteHashValue = ($remoteHash -split '\s+')[0].ToUpper()
if ($remoteHashValue -ne $localHash) {
    throw "Checksums do not match!`nLocal:  $localHash`nRemote: $remoteHashValue`nThe file was corrupted in transit."
}
Write-Host "Checksums match." -ForegroundColor Green

Write-Host ""
Write-Host "Setting permissions on the server..."
& ssh $Target "cd '$RemotePath/$BundleName' && chmod +x *.sh && ls -lh"
if ($LASTEXITCODE -ne 0) { throw "could not prepare the files on the server" }

Write-Host ""
Write-Host "Done. Then run on the server:" -ForegroundColor Green
Write-Host "  cd $RemotePath/$BundleName"
Write-Host "  sudo ./apply.sh"
Write-Host ""
Write-Host "Rollback: sudo ./rollback.sh"
