param(
    [string]$InstallDirectory = (Join-Path $env:LOCALAPPDATA 'Programs\Karnize'),
    [string]$OutputPath = (Join-Path (Get-Location) 'karnize-regional-acceptance.json'),
    [switch]$Interactive
)
$ErrorActionPreference = 'Stop'
$results = [System.Collections.Generic.List[object]]::new()

function Add-RegionalResult([string]$Check, [string]$Status) {
    $results.Add([pscustomobject]@{ Check = $Check; Status = $Status })
}

function Test-RegionalDependency([string]$Check, [bool]$Available) {
    if ($Available) { Add-RegionalResult $Check 'PASS' }
    else { Add-RegionalResult $Check 'FAIL' }
}

Test-RegionalDependency 'KarnizeInstalled' (Test-Path -LiteralPath (Join-Path $InstallDirectory 'Karnize-dev.exe'))
Test-RegionalDependency 'PlaywrightInstalled' (Test-Path -LiteralPath (Join-Path $InstallDirectory 'regional\node_modules\playwright\package.json'))
Test-RegionalDependency 'NodeOnPath' ($null -ne (Get-Command node.exe -ErrorAction SilentlyContinue))
$roots = @($env:ProgramW6432, $env:ProgramFiles, ${env:ProgramFiles(x86)}) | Where-Object { $_ }
$edge = @($roots | Where-Object { Test-Path -LiteralPath (Join-Path $_ 'Microsoft\Edge\Application\msedge.exe') })
Test-RegionalDependency 'EdgeInstalled' ($edge.Count -gt 0)
$starter = @($roots | Where-Object { (Test-Path -LiteralPath (Join-Path $_ 'Sandboxie-Plus\Start.exe')) -or
    (Test-Path -LiteralPath (Join-Path $_ 'Sandboxie\Start.exe')) })
Test-RegionalDependency 'SandboxieStartExePresent' ($starter.Count -gt 0)
$manual = [ordered]@{
    UpgradePreservesSessions = 'Verify an existing Edge session remains available after installing the update.'
    SandboxieList = 'Refresh the sandbox list and compare the entries with Sandboxie Plus.'
    ExePicker = 'Select and cancel a harmless EXE with Unicode and spaces in its path.'
    SandboxiePID = 'Launch the EXE and verify the PID and box against Sandboxie Plus.'
    HappBrowser = 'Verify the regional browser egress through a configured real Happ profile and controlled endpoint.'
    HappOutage = 'Disconnect Happ, verify no direct connection at the controlled endpoint, and test recovery.'
    NativeRoute = 'Only for a supported route, verify egress from the EXE itself and from a control process.'
}
foreach ($entry in $manual.GetEnumerator()) {
    $status = 'NOT TESTED'
    if ($Interactive) {
        Write-Host $entry.Value
        $answer = Read-Host 'Enter PASS, FAIL, SKIP or leave blank'
        if ($answer -in @('PASS', 'FAIL', 'SKIP')) { $status = $answer.ToUpperInvariant() }
    }
    Add-RegionalResult $entry.Key $status
}
[pscustomobject]@{
    Schema = 1
    TimeUtc = [DateTime]::UtcNow.ToString('o')
    ManualResultsReportedByOperator = [bool]$Interactive
    Results = $results.ToArray()
} | ConvertTo-Json -Depth 4 | Set-Content -LiteralPath $OutputPath -Encoding utf8
