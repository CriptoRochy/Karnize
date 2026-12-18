param(
    [string]$InstallDirectory = (Join-Path $env:LOCALAPPDATA 'Programs\Karnize'),
    [string]$OutputPath = (Join-Path (Get-Location) 'karnize-regional-acceptance.json'),
    [string]$ProbeBox,
    [string]$SandboxieStart,
    [string]$ProbeExecutable,
    [string]$ProbeToken,
    [string]$ProbeTcp4,
    [string]$ProbeTcp6,
    [string]$ProbeUdp4,
    [string]$ProbeUdp6,
    [ValidateSet('Blocked', 'Reachable')][string]$ExpectedInSandbox = 'Blocked',
    [string]$ExpectedSandboxPeer,
    [string]$ExpectedControlPeer,
    [switch]$RequireProbePass,
    [switch]$Interactive
)
$ErrorActionPreference = 'Stop'
$results = [System.Collections.Generic.List[object]]::new()

function Add-RegionalResult([string]$Check, [string]$Status, [string]$Source) {
    $results.Add([pscustomobject]@{ Check = $Check; Status = $Status; Source = $Source })
}

function Test-RegionalDependency([string]$Check, [bool]$Available) {
    if ($Available) { Add-RegionalResult $Check 'PASS' 'DependencyProbe' }
    else { Add-RegionalResult $Check 'FAIL' 'DependencyProbe' }
}

Test-RegionalDependency 'KarnizeInstalled' (Test-Path -LiteralPath (Join-Path $InstallDirectory 'Karnize-dev.exe'))
Test-RegionalDependency 'RegionalLauncherInstalled' (Test-Path -LiteralPath (Join-Path $InstallDirectory 'regional\launcher.mjs'))
Test-RegionalDependency 'PlaywrightCoreInstalled' (Test-Path -LiteralPath (Join-Path $InstallDirectory 'regional\node_modules\playwright-core\package.json'))
Test-RegionalDependency 'PlaywrightInstalled' (Test-Path -LiteralPath (Join-Path $InstallDirectory 'regional\node_modules\playwright\package.json'))
Test-RegionalDependency 'NodeOnPath' ($null -ne (Get-Command node.exe -ErrorAction SilentlyContinue))
$roots = @($env:ProgramW6432, $env:ProgramFiles, ${env:ProgramFiles(x86)}) | Where-Object { $_ }
$edge = @($roots | Where-Object { Test-Path -LiteralPath (Join-Path $_ 'Microsoft\Edge\Application\msedge.exe') })
Test-RegionalDependency 'EdgeInstalled' ($edge.Count -gt 0)
$starter = @($roots | Where-Object { (Test-Path -LiteralPath (Join-Path $_ 'Sandboxie-Plus\Start.exe')) -or
    (Test-Path -LiteralPath (Join-Path $_ 'Sandboxie\Start.exe')) })
Test-RegionalDependency 'SandboxieStartExePresent' ($starter.Count -gt 0)
function Invoke-RegionalNetworkProbe([string]$Endpoint, [string]$Protocol, [bool]$Sandboxed) {
    $placement = '-outside'
    $expectedPeer = $ExpectedControlPeer
    if ($Sandboxed) {
        $placement = "-box $ProbeBox"
        $expectedPeer = $ExpectedSandboxPeer
    }
    $arguments = "probe -endpoint $Endpoint -protocol $Protocol -token $ProbeToken $placement"
    if ($expectedPeer) { $arguments += " -expected-peer $expectedPeer" }
    $exe = $ProbeExecutable
    if ($Sandboxed) {
        $exe = $SandboxieStart
        $arguments = '/box:' + $ProbeBox + ' /wait "' + $ProbeExecutable + '" ' + $arguments
    }
    try {
        $process = Start-Process -FilePath $exe -ArgumentList $arguments -WindowStyle Hidden -PassThru
        try {
            if (!$process.WaitForExit(15000)) {
                # Kill only the helper process created by this invocation.
                try { $process.Kill() } catch {}
                return -1
            }
            return $process.ExitCode
        } finally { $process.Dispose() }
    } catch { return -1 }
}

$controlled = [ordered]@{
    SandboxieTCPv4 = @{ Endpoint = $ProbeTcp4; Protocol = 'tcp'; Family = 'InterNetwork' }
    SandboxieTCPv6 = @{ Endpoint = $ProbeTcp6; Protocol = 'tcp'; Family = 'InterNetworkV6' }
    SandboxieUDPv4 = @{ Endpoint = $ProbeUdp4; Protocol = 'udp'; Family = 'InterNetwork' }
    SandboxieUDPv6 = @{ Endpoint = $ProbeUdp6; Protocol = 'udp'; Family = 'InterNetworkV6' }
}
$selected = @($controlled.GetEnumerator() | Where-Object { $_.Value.Endpoint })
if ($RequireProbePass -and $selected.Count -eq 0) {
    throw 'RequireProbePass needs at least one controlled endpoint.'
}
if ($selected.Count -gt 0) {
    if ($ProbeBox -notmatch '^[A-Za-z0-9_]{1,32}$' -or $ProbeToken -notmatch '^[A-Fa-f0-9]{32}$') {
        throw 'Controlled probes require a Sandboxie box and a 32-digit hexadecimal challenge.'
    }
    if ($ExpectedInSandbox -eq 'Blocked' -and $ExpectedSandboxPeer) {
        throw 'ExpectedSandboxPeer applies only when ExpectedInSandbox is Reachable.'
    }
    foreach ($peer in @($ExpectedSandboxPeer, $ExpectedControlPeer)) {
        $parsed = $null
        if ($peer -and ($peer -notmatch '^[0-9A-Fa-f:.]+$' -or ![Net.IPAddress]::TryParse($peer, [ref]$parsed))) {
            throw 'Expected source IPs must be numeric IPv4 or IPv6 addresses.'
        }
    }
    foreach ($entry in $selected) {
        $endpointMatch = [regex]::Match($entry.Value.Endpoint, '^(?:\[([0-9A-Fa-f:.]+)\]|([0-9.]+)):([0-9]{1,5})$')
        if (!$endpointMatch.Success) {
            throw 'Provide a numeric address and port for each controlled endpoint.'
        }
        $hostPart = if ($endpointMatch.Groups[1].Success) { $endpointMatch.Groups[1].Value } else { $endpointMatch.Groups[2].Value }
        $port = [int]$endpointMatch.Groups[3].Value
        $parsed = $null
        if ($port -lt 1 -or $port -gt 65535 -or ![Net.IPAddress]::TryParse($hostPart, [ref]$parsed) -or
            $parsed.AddressFamily.ToString() -ne $entry.Value.Family) {
            throw 'The controlled endpoint must match the selected IP family and have a valid port.'
        }
    }
    if (!$SandboxieStart) {
        $SandboxieStart = $roots | ForEach-Object {
            Join-Path $_ 'Sandboxie-Plus\Start.exe'
            Join-Path $_ 'Sandboxie\Start.exe'
        } | Where-Object { Test-Path -LiteralPath $_ -PathType Leaf } | Select-Object -First 1
    }
    if (!$ProbeExecutable) {
        $arch = if ($env:PROCESSOR_ARCHITEW6432) { $env:PROCESSOR_ARCHITEW6432 } else { $env:PROCESSOR_ARCHITECTURE }
        $suffix = if ($arch -eq 'ARM64') { 'arm64' } else { 'amd64' }
        $ProbeExecutable = Join-Path $PSScriptRoot "Karnize-Regional-Probe-$suffix.exe"
    }
    if (!$SandboxieStart -or !($ProbeExecutable) -or
        !(Test-Path -LiteralPath $SandboxieStart -PathType Leaf) -or !(Test-Path -LiteralPath $ProbeExecutable -PathType Leaf)) {
        throw 'Controlled probes require Sandboxie Start.exe and the Regional Probe executable.'
    }
    $SandboxieStart = (Resolve-Path -LiteralPath $SandboxieStart).Path
    $ProbeExecutable = (Resolve-Path -LiteralPath $ProbeExecutable).Path
}
foreach ($entry in $controlled.GetEnumerator()) {
    if (!$entry.Value.Endpoint) {
        Add-RegionalResult $entry.Key 'NOT TESTED' 'Unexecuted'
        continue
    }
    $before = Invoke-RegionalNetworkProbe $entry.Value.Endpoint $entry.Value.Protocol $false
    if ($before -ne 41) {
        Add-RegionalResult $entry.Key 'INCONCLUSIVE' 'ControlBeforeFailed'
        continue
    }
    $inside = Invoke-RegionalNetworkProbe $entry.Value.Endpoint $entry.Value.Protocol $true
    $after = Invoke-RegionalNetworkProbe $entry.Value.Endpoint $entry.Value.Protocol $false
    if ($after -ne 41) {
        Add-RegionalResult $entry.Key 'INCONCLUSIVE' 'ControlAfterFailed'
        continue
    }
    switch ($inside) {
        41 {
            $status = if ($ExpectedInSandbox -eq 'Reachable') { 'PASS' } else { 'FAIL' }
            Add-RegionalResult $entry.Key $status 'ControlledReplyReceived'
        }
        42 {
            $status = if ($ExpectedInSandbox -eq 'Blocked') { 'PASS' } else { 'FAIL' }
            Add-RegionalResult $entry.Key $status 'ControlledReplyUnavailable'
        }
        44 { Add-RegionalResult $entry.Key 'FAIL' 'WrongSourceIP' }
        default { Add-RegionalResult $entry.Key 'INCONCLUSIVE' 'ProbeOrPlacementUnverified' }
    }
}

$manual = [ordered]@{
    UpgradePreservesSessions = 'Verify an existing Edge session remains available after installing the update.'
    ConnectionSetup = 'Open connection setup. Compare Sandboxie boxes and service state with Windows, reject an invalid Happ endpoint, then verify and save a real loopback Happ proxy. Confirm that filling the Edge exit IP is explicit.'
    SandboxieCreate = 'Create a new standard box in connection setup, verify it in Sandboxie Plus and select it. Try a duplicate disabled box name and verify its original configuration is preserved.'
    HappProxyDiscovery = 'Start Happ with an unauthenticated loopback SOCKS5 endpoint, including a nondefault port. Verify the setup finds it without modifying the saved endpoint. Select it, verify egress, and save explicitly. Stop Happ and verify an unrelated local SOCKS5 listener is not suggested.'
    SandboxieList = 'Refresh the sandbox list and compare the entries with Sandboxie Plus.'
    ExePicker = 'Select and cancel a harmless EXE with Unicode and spaces in its path.'
    SandboxieSelection = 'Refresh with an unavailable sandbox name. Verify selection is retained and launch is refused.'
    SandboxieOffline = 'With Sandboxie WFP enabled, create an offline box and launch a test EXE using Launch offline. Check that IPv4, IPv6, DNS and network-share access fail while a process outside the box keeps working. Verify that Launch offline rejects a standard box.'
    SandboxieProcesses = 'Launch two test programs in the same box and open the process snapshot. Compare PIDs with Sandboxie Plus. Close one program and refresh. Switch boxes and verify that the previous snapshot is hidden.'
    SandboxiePID = 'Launch the EXE and verify the PID and box against Sandboxie Plus.'
    HappBrowser = 'Verify the regional browser egress through a configured real Happ profile and controlled endpoint.'
    HappExitIPGate = 'Set the verified public exit IP in Edge. Test a wrong IP before launch, then disconnect Happ during an active transfer. Confirm the relay blocks, browser stays open, and new requests recover when both probes agree again.'
    HappDestinations = 'With Happ SOCKS5 and an allowed exit IP, block a controlled IPv4 and IPv6 destination. Check that the endpoints receive no request when addressed directly or by a hostname resolving to them. Confirm an unblocked endpoint still works.'
    BrowserLifecycle = 'Close Karnize during an open browser session and verify cleanup and successful profile reopening.'
    HappOutage = 'Disconnect Happ, verify no direct connection at the controlled endpoint, and test recovery.'
    NativeRoute = 'Launch a test EXE through Happ in its dedicated sandbox. Compare egress with an unsandboxed control. Test a denied IPv4 and IPv6, direct TCP, UDP, and DNS. Confirm the control keeps its route.'
    NativeHappOutage = 'Disconnect Happ during a sustained transfer. Check that the existing socket closes and new requests fail without terminating the EXE. Restore Happ and confirm that the next request uses the allowed exit IP.'
    NativeHappControls = 'Start two Happ sandboxes. Pause one during an active transfer. Verify that only its connections close, its EXE remains open, and network stays paused through successful probe intervals. Change the exit IP, request restoration and verify it remains blocked. Restore the allowed IP and retry.'
    NativeHappRestart = 'Start two Happ sandboxes and save a test file in the first. Cancel a stop confirmation. Restart the first and confirm a new PID in the same sandbox, retained file, and unchanged second sandbox. Verify that a missing exit IP prevents restart before termination.'
    NativeHappStop = 'End the first managed session. Verify that every process in that box exits, its relay closes, saved files remain, and the second session continues.'
    NativeHappLifecycle = 'Close all processes in one Happ sandbox. Check that its relay stops and its configuration is disabled while user files and a second active sandbox are preserved.'
}
foreach ($entry in $manual.GetEnumerator()) {
    $status = 'NOT TESTED'
    if ($Interactive) {
        Write-Host $entry.Value
        $answer = Read-Host 'Enter PASS, FAIL, SKIP or leave blank'
        if ($answer -in @('PASS', 'FAIL', 'SKIP')) { $status = $answer.ToUpperInvariant() }
    }
    $source = if ($status -eq 'NOT TESTED') { 'Unexecuted' } else { 'Operator' }
    Add-RegionalResult $entry.Key $status $source
}
[pscustomobject]@{
    Schema = 2
    TimeUtc = [DateTime]::UtcNow.ToString('o')
    ManualResultsReportedByOperator = [bool]$Interactive
    Results = $results.ToArray()
} | ConvertTo-Json -Depth 4 | Set-Content -LiteralPath $OutputPath -Encoding utf8


if ($RequireProbePass) {
    foreach ($entry in $selected) {
        if (!($results | Where-Object { $_.Check -eq $entry.Key -and $_.Status -eq 'PASS' })) {
            throw 'One or more controlled network probes did not pass. See the JSON report.'
        }
    }
}
