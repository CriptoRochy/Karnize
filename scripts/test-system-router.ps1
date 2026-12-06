#Requires -RunAsAdministrator
[CmdletBinding()]
param(
    [Parameter(Mandatory)][switch]$IsolatedVM,
    [Parameter(Mandatory)][ValidateSet('VpnUp','VpnDown','VpnRestored')][string]$Phase,
    [Parameter(Mandatory)][uri]$DirectSite,
    [Parameter(Mandatory)][uri]$VpnSite,
    [Parameter(Mandatory)][uri]$LiteralIP,
    [uri]$LiteralIPv6,
    [string]$DnsName,
    [uri]$QuicSite,
    [string]$OutputDirectory = (Join-Path $PWD 'karnize-router-test')
)

$ErrorActionPreference = 'Stop'
if (!$IsolatedVM) { throw 'Packet capture requires an isolated VM and explicit -IsolatedVM' }
foreach ($site in @($DirectSite, $VpnSite, $LiteralIP, $LiteralIPv6, $QuicSite) | Where-Object { $_ }) {
    if ($site.Scheme -notin @('http','https') -or !$site.IsAbsoluteUri -or $site.UserInfo -or $site.Query -or $site.Fragment) {
        throw 'Use an absolute test HTTP(S) URL without credentials'
    }
}
if ($LiteralIP.HostNameType -notin @('IPv4','IPv6')) { throw 'LiteralIP must use an IP address' }

if ($LiteralIPv6 -and $LiteralIPv6.HostNameType -ne 'IPv6') { throw 'LiteralIPv6 must use an IPv6 address' }
if ($DnsName -and $DnsName -notmatch '^[A-Za-z0-9][A-Za-z0-9.-]{0,252}$') { throw 'Use an ASCII test DNS name' }

New-Item -ItemType Directory -Path $OutputDirectory -Force | Out-Null
$prefix = Join-Path (Resolve-Path $OutputDirectory).Path ($Phase + '-' + (Get-Date -Format 'yyyyMMdd-HHmmss'))
$pktmon = Join-Path $env:SystemRoot 'System32/pktmon.exe'
$curl = Join-Path $env:SystemRoot 'System32/curl.exe'
& $pktmon list --all | Out-File "$prefix-components.txt"
& $pktmon start --capture --comp nics --pkt-size 128 --file-name "$prefix.etl"
if ($LASTEXITCODE -ne 0) { throw 'Could not start packet capture' }

$results = try {
    Clear-DnsClientCache
    $vpnExpected = $Phase -ne 'VpnDown'
    $cases = @(
        @{Name='Direct'; URL=$DirectSite; Expected=$true; Options=@()},
        @{Name='VPN'; URL=$VpnSite; Expected=$vpnExpected; Options=@()},
        @{Name='Literal'; URL=$LiteralIP; Expected=$vpnExpected; Options=@()}
    )
    if ($LiteralIPv6) { $cases += @{Name='LiteralIPv6'; URL=$LiteralIPv6; Expected=$vpnExpected; Options=@('-6')} }
    if ($QuicSite) {
        if ((& $curl --version | Out-String) -match '(?m)^Features:.*\bHTTP3\b') {
            $cases += @{Name='QUIC'; URL=$QuicSite; Expected=$vpnExpected; Options=@('--http3-only')}
        } else {
            [pscustomobject]@{ Test='QUIC'; Expected=$vpnExpected; Connected=$false; CurlExit=0; Skipped=$true }
        }
    }
    foreach ($case in $cases) {
        $curlOptions = $case.Options
        & $curl @curlOptions --disable --noproxy '*' --silent --fail --connect-timeout 4 --max-time 10 --output NUL $case.URL.AbsoluteUri
        [pscustomobject]@{ Test=$case.Name; Expected=$case.Expected; Connected=($LASTEXITCODE -eq 0); CurlExit=$LASTEXITCODE }
    }
    if ($DnsName) {
        $resolved = $false
        try {
            $records = @(Resolve-DnsName -Name ($DnsName.TrimEnd('.') + '.') -Type A -DnsOnly -NoHostsFile -QuickTimeout -ErrorAction Stop)
            $resolved = @($records | Where-Object { $_.Type -eq 'A' }).Count -gt 0
        } catch { }
        [pscustomobject]@{ Test='DNS'; Expected=$true; Connected=$resolved; CurlExit=0 }
    }
} finally {
    & $pktmon stop | Out-Host
}
& $pktmon etl2pcap "$prefix.etl" --out "$prefix.pcapng" | Out-Host
if ($LASTEXITCODE -ne 0) { throw "Packet conversion failed. The ETL is available at $prefix.etl" }
$results | Format-Table -AutoSize
$results | ConvertTo-Json | Set-Content "$prefix-results.json" -Encoding UTF8
if ($results | Where-Object { !$_.Skipped -and $_.Test -ne 'DNS' -and $_.Expected -ne $_.Connected }) { throw 'Connectivity acceptance check failed' }
Write-Host "Inspect the physical and VPN/TUN packet capture before recording a pass: $prefix.pcapng"
