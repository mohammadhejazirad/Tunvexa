# Only for ephemeral hosted Windows runners, with file-only development packages.
param(
    [Parameter(Mandatory)][ValidateSet("amd64", "arm64")][string]$Arch,
    [Parameter(Mandatory)][string]$Bundle,
    [Parameter(Mandatory)][ValidatePattern('^[0-9a-f]{64}$')][string]$Expected
)
$ErrorActionPreference = 'Stop'
Set-StrictMode -Version Latest
$native = if ($Arch -eq 'amd64') { 'X64' } else { 'Arm64' }
if (-not $IsWindows -or $env:RUNNER_ENVIRONMENT -ne 'github-hosted' -or
    [System.Runtime.InteropServices.RuntimeInformation]::OSArchitecture.ToString() -ne $native) {
    throw 'Requires a matching disposable Windows runner.'
}
$package = Join-Path $Bundle "internal-windows-$Arch.msi"
if ((Get-FileHash -LiteralPath $package -Algorithm SHA256).Hash -ne $Expected) {
    throw 'MSI digest mismatch.'
}
$target = Join-Path ([Environment]::GetFolderPath('LocalApplicationData')) "Tunvexa-Internal-$Arch"
if (Test-Path -LiteralPath $target) { throw 'Installation directory already exists.' }
function Invoke-TunvexaInstaller([string]$Operation) {
    $cmd = Join-Path $env:SystemRoot 'System32\msiexec.exe'
    $result = Start-Process -FilePath $cmd -ArgumentList "$Operation `"$package`" /qn /norestart" -PassThru -Wait
    if ($result.ExitCode -ne 0) { throw "Windows Installer $Operation failed with $($result.ExitCode)." }
}
function Test-TunvexaPayload {
    $files = @(Get-ChildItem -LiteralPath $target -Force)
    if ($files.Count -ne 9) { throw 'Unexpected installation contents.' }
    $sbom = Get-Content -Raw -LiteralPath (Join-Path $target 'sbom.cdx.json') | ConvertFrom-Json
    foreach ($name in 'tunvexa','tunvexa-core') {
        $entry = @($sbom.components | Where-Object { $_.name -eq $name })
        $path = Join-Path $target "$name.exe"
        if ($entry.Count -ne 1 -or $entry[0].hashes[0].alg -ne 'SHA-256' -or
            (Get-FileHash -LiteralPath $path -Algorithm SHA256).Hash -ne $entry[0].hashes[0].content) {
            throw 'Installed binary differs from its inventory.'
        }
    }
    $info = & (Join-Path $target 'tunvexa.exe') version --json | ConvertFrom-Json
    if ($LASTEXITCODE -ne 0 -or -not $info.ok -or $info.data.os -ne 'windows' -or $info.data.arch -ne $Arch) {
        throw 'Unexpected controller platform.'
    }
}
Invoke-TunvexaInstaller '/i'
try {
    Test-TunvexaPayload
    Remove-Item -LiteralPath (Join-Path $target 'tunvexa-core.exe')
    Invoke-TunvexaInstaller '/fa'
    Test-TunvexaPayload
} finally {
    Invoke-TunvexaInstaller '/x'
}
if (Test-Path -LiteralPath $target) { throw 'Installation files remained after removal.' }
Write-Output "PASS native Windows $Arch user installation, file repair, version and removal"
