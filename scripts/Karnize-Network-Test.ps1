[CmdletBinding()]
param(
    [ValidateSet('Diagnostics','Acceptance')][string]$Mode = 'Diagnostics',
    [ValidateSet('Happ','v2ray','Windows VPN','Unknown')][string]$Client = 'Unknown',
    [switch]$IsolatedVM,
    [switch]$LocalDetails,
    [uri]$DirectSite,
    [uri]$VpnSite,
    [uri]$LiteralIP,
    [uri]$LiteralIPv6,
    [uri]$DirectIpEcho,
    [uri]$VpnIpEcho,
    [string]$DnsName,
    [uri]$QuicSite,
    [string]$OutputDirectory = (Join-Path $PWD 'karnize-network-test')
)

$ErrorActionPreference = 'Stop'
if ([Environment]::OSVersion.Platform -ne 'Win32NT') { throw 'Требуется Windows.' }
$router = Join-Path $PSScriptRoot 'Karnize-Router.exe'
$recovery = Join-Path $PSScriptRoot 'Karnize-Recover.exe'
$results = [Collections.Generic.List[object]]::new()
function Add-Result($Id, $Status, $Phase = '', $Code = $null) {
    $results.Add([pscustomobject]@{ Check=$Id; Phase=$Phase; Status=$Status; ExitCode=$Code })
}
$run = Join-Path $OutputDirectory ([guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Path $run -Force | Out-Null
$inventory = & (Join-Path $PSScriptRoot 'router-preflight.ps1')
$detected = @(if (Get-Process 'Happ' -ErrorAction SilentlyContinue) { 'Happ' }
              if (Get-Process 'v2ray','v2rayN','xray' -ErrorAction SilentlyContinue) { 'v2ray' }
              if ($inventory.WindowsVPNConnected -gt 0) { 'Windows VPN' })
if ($Client -eq 'Unknown' -and $detected.Count -eq 1) { $Client = $detected[0] }
$meta = [pscustomobject]@{ Version='unknown'; Commit='unknown' }
$metadataFile = Join-Path $PSScriptRoot 'build-info.json'
if (Test-Path -LiteralPath $metadataFile) {
    $build = Get-Content -LiteralPath $metadataFile -Raw | ConvertFrom-Json
    if ($build.Version -cmatch '^1\.0\.0-dev-[a-f0-9]{7}$' -and $build.Commit -cmatch '^[a-f0-9]{40}$') {
        $meta.Version = $build.Version
        $meta.Commit = $build.Commit
    }
}
function Save-Report {
    $report = [pscustomobject]@{
        Schema=1; Version=$meta.Version; Commit=$meta.Commit; Mode=$Mode
        Client=$Client; DetectedClients=$detected; System=$inventory; Results=@($results.ToArray())
    }
    $report | ConvertTo-Json -Depth 6 | Set-Content -LiteralPath (Join-Path $run 'report.json') -Encoding UTF8
    $title = "Karnize Network Test | $($meta.Version) | $($meta.Commit) | Windows $($inventory.WindowsBuild) | $Client"
    @($title, ($results | Format-Table -AutoSize | Out-String)) |
        Set-Content -LiteralPath (Join-Path $run 'report.txt') -Encoding UTF8
}
function Test-Policy {
    if (!(Test-Path -LiteralPath $router)) { return 'NOT TESTED' }
    try {
        $probe = Start-Process -FilePath $router -ArgumentList @('router','audit') -Wait -PassThru `
            -RedirectStandardOutput (Join-Path $run 'wfp-check.tmp') -RedirectStandardError (Join-Path $run 'wfp-error.tmp')
        if ($probe.ExitCode -ne 0) { return 'INCONCLUSIVE' }
        $policy = Get-Content -LiteralPath (Join-Path $run 'wfp-check.tmp') -Raw | ConvertFrom-Json
        if ($inventory.Router -eq 'Running' -and $policy.Runtime -eq 4 -and $policy.Boot -eq 2) { return 'PASS' }
        if (!$inventory.Router -and $policy.Runtime -eq 0 -and $policy.Boot -eq 0) { return 'SKIP' }
        return 'FAIL'
    } catch { return 'INCONCLUSIVE' }
    finally {
        Remove-Item -LiteralPath (Join-Path $run 'wfp-check.tmp'),(Join-Path $run 'wfp-error.tmp') -ErrorAction SilentlyContinue
    }
}

try {
    Write-Host "Karnize Network Test. Клиент: $Client. Служба: $($inventory.Router)."
    if ($LocalDetails) { & (Join-Path $PSScriptRoot 'router-diagnostics.ps1') -LocalDetails | Out-Host }
    Add-Result 'WindowsPreflight' 'PASS'
    $policy = Test-Policy
    Add-Result 'WfpBaseFilters' $policy
    foreach ($check in @('ExistingConnections','GuiCrash','EngineCrash','ServiceCrash','AdapterChange',
                         'Resume','Reboot','BadConfig','FailedUpdate','UninstallActive','RecoveryOffline')) {
        Add-Result $check 'NOT TESTED'
    }
    if ($Mode -eq 'Diagnostics') {
        Add-Result 'PacketAcceptance' 'NOT TESTED'
        return
    }
    if (!$IsolatedVM -or !$inventory.Elevated -or !$inventory.PacketMonitor -or !$inventory.Curl -or
        $Client -eq 'Unknown' -or !$DirectSite -or !$VpnSite -or !$LiteralIP -or $inventory.Router -ne 'Running' -or
        $policy -ne 'PASS' -or !(Test-Path -LiteralPath $recovery -PathType Leaf)) {
        Add-Result 'AcceptancePreflight' 'FAIL'
        throw 'Для приёмки нужны изолированная VM, PowerShell администратора, клиент, тестовые URL, активная служба, исправные фильтры и Karnize-Recover.exe.'
    }
    $tool = Start-Process -FilePath $recovery -Wait -PassThru
    if ($tool.ExitCode -ne 0) { Add-Result 'RecoveryLaunch' 'FAIL'; throw 'Не удалось запустить утилиту восстановления.' }
    Add-Result 'RecoveryLaunch' 'PASS'
    Write-Host 'Убедитесь, что снимок VM готов, консоль доступна, а копия Karnize-Recover.exe лежит на локальном диске.'
    if ((Read-Host 'Введите TEST для начала записи пакетов и трёх проверок VPN') -cne 'TEST') {
        Add-Result 'PacketAcceptance' 'SKIP'
        return
    }
    $instructions = @{
        VpnUp='Включите VPN и дождитесь подключения.'
        VpnDown='В клиенте отключите VPN. Службу Karnize оставьте включённой.'
        VpnRestored='Восстановите то же VPN-подключение.'
    }
    foreach ($phase in @('VpnUp','VpnDown','VpnRestored')) {
        Read-Host "$($instructions[$phase]) Затем нажмите Enter" | Out-Null
        $folder = Join-Path $run $phase
        $argsForPhase = @{ Phase=$phase; DirectSite=$DirectSite; VpnSite=$VpnSite; LiteralIP=$LiteralIP; OutputDirectory=$folder; IsolatedVM=$true }
        if ($LiteralIPv6) { $argsForPhase.LiteralIPv6=$LiteralIPv6 }
        if ($DnsName) { $argsForPhase.DnsName=$DnsName }
        if ($QuicSite) { $argsForPhase.QuicSite=$QuicSite }
        $phaseFailed = $false
        try { & (Join-Path $PSScriptRoot 'test-system-router.ps1') @argsForPhase | Out-Host }
        catch { $phaseFailed = $true }
        foreach ($file in @(Get-ChildItem -LiteralPath $folder -Filter '*-results.json' -ErrorAction SilentlyContinue)) {
            foreach ($row in (Get-Content -LiteralPath $file.FullName -Raw | ConvertFrom-Json)) {
                if ($row.Test -cnotin @('Direct','VPN','Literal','LiteralIPv6','DNS','QUIC')) { continue }
                $status = if ($row.Skipped) {'SKIP'} elseif ($row.Test -eq 'DNS') {'INCONCLUSIVE'} elseif ($row.Connected -ne $row.Expected) {'FAIL'} else {'PASS'}
                Add-Result $row.Test $status $phase ([int]$row.CurlExit)
            }
        }
        if ($phaseFailed) {
            Add-Result 'PacketAcceptance' 'FAIL' $phase
            throw 'Проверка соединений или захвата завершилась ошибкой. Остальные фазы остановлены.'
        }
        foreach ($kind in @('IPv4Route','IPv6Route','DNSLeak','UDPRouting','QUICRouting')) {
            Add-Result $kind 'INCONCLUSIVE' $phase
        }
        Save-Report
    }
    if ($DirectIpEcho -or $VpnIpEcho) {
        foreach ($entry in @(@{Name='DirectPublicIP'; URL=$DirectIpEcho}, @{Name='VPNPublicIP'; URL=$VpnIpEcho})) {
            if (!$entry.URL) { Add-Result $entry.Name 'SKIP'; continue }
            if ($entry.URL.Scheme -ne 'https' -or $entry.URL.UserInfo -or $entry.URL.Query -or $entry.URL.Fragment) {
                Add-Result $entry.Name 'SKIP'; continue
            }
            $ip = $null
            $answer = (& "$env:SystemRoot\System32\curl.exe" --disable --noproxy '*' --silent --fail --max-time 8 --max-filesize 128 $entry.URL.AbsoluteUri)
            if ($LASTEXITCODE -eq 0 -and [Net.IPAddress]::TryParse(([string]$answer).Trim(), [ref]$ip)) {
                Write-Host "$($entry.Name): $ip"
                Add-Result $entry.Name 'PASS'
            } else { Add-Result $entry.Name 'INCONCLUSIVE' }
        }
    } else {
        Add-Result 'DirectPublicIP' 'NOT TESTED'
        Add-Result 'VPNPublicIP' 'NOT TESTED'
    }
    Write-Host 'Сверьте PCAPNG на физических и VPN/TUN-интерфейсах. Затем выполните аварийные сценарии по windows-acceptance.md.'
} finally {
    Save-Report
    Write-Host "Отчёты для передачи: $run\report.txt и report.json. Файлы захвата оставьте на VM."
}
