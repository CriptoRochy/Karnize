#Requires -RunAsAdministrator
[CmdletBinding()]
param(
    [Parameter(Mandatory)][switch]$IsolatedVM,
    [Parameter(Mandatory)][ValidateSet('VpnUp','VpnDown','VpnRestored')][string]$Phase,
    [Parameter(Mandatory)][uri]$DirectSite,
    [Parameter(Mandatory)][uri]$VpnSite,
    [Parameter(Mandatory)][uri]$LiteralIP,
    [string]$OutputDirectory = (Join-Path $PWD 'karnize-router-test')
)

$ErrorActionPreference = 'Stop'
if (!$IsolatedVM) { throw 'Packet capture requires an isolated VM and explicit -IsolatedVM' }
foreach ($site in @($DirectSite, $VpnSite, $LiteralIP)) {
    if ($site.Scheme -notin @('http','https') -or !$site.IsAbsoluteUri -or $site.UserInfo -or $site.Query -or $site.Fragment) {
        throw 'Use an absolute test HTTP(S) URL without credentials'
    }
}
if ($LiteralIP.HostNameType -notin @('IPv4','IPv6')) { throw 'LiteralIP must use an IP address' }

New-Item -ItemType Directory -Path $OutputDirectory -Force | Out-Null
$prefix = Join-Path (Resolve-Path $OutputDirectory).Path ($Phase + '-' + (Get-Date -Format 'yyyyMMdd-HHmmss'))
$pktmon = Join-Path $env:SystemRoot 'System32/pktmon.exe'
$curl = Join-Path $env:SystemRoot 'System32/curl.exe'
& $pktmon list --all | Out-File "$prefix-components.txt"
& $pktmon start --capture --comp nics --pkt-size 128 --file-name "$prefix.etl"
if ($LASTEXITCODE -ne 0) { throw 'Could not start packet capture' }

$results = try {
    Clear-DnsClientCache
    foreach ($case in @(
        @{Name='Direct'; URL=$DirectSite; Expected=$true},
        @{Name='VPN'; URL=$VpnSite; Expected=($Phase -ne 'VpnDown')},
        @{Name='Literal'; URL=$LiteralIP; Expected=($Phase -ne 'VpnDown')}
    )) {
        & $curl --disable --noproxy '*' --silent --connect-timeout 4 --max-time 10 --output NUL $case.URL.AbsoluteUri
        [pscustomobject]@{ Test=$case.Name; Expected=$case.Expected; Connected=($LASTEXITCODE -eq 0); CurlExit=$LASTEXITCODE }
    }
} finally {
    & $pktmon stop | Out-Host
}
& $pktmon etl2pcap "$prefix.etl" --out "$prefix.pcapng" | Out-Host
if ($LASTEXITCODE -ne 0) { throw "Packet conversion failed. The ETL is available at $prefix.etl" }
$results | Format-Table -AutoSize
$results | ConvertTo-Json | Set-Content "$prefix-results.json" -Encoding UTF8
if ($results | Where-Object { $_.Expected -ne $_.Connected }) { throw 'Connectivity acceptance check failed' }
Write-Host "Inspect the physical and VPN/TUN packet capture before recording a pass: $prefix.pcapng"
