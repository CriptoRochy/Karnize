[CmdletBinding()]
param(
    [string[]]$ResultFiles = @(),
    [string]$Output = (Join-Path $PWD 'karnize-share.json')
)

$ErrorActionPreference = 'Stop'
# Allowlist fixed enumerations and bounded numeric data. Raw captures, paths,
# configuration, logs and URL strings are intentionally absent.
$records = foreach ($file in $ResultFiles) {
    foreach ($row in (Get-Content -LiteralPath $file -Raw | ConvertFrom-Json)) {
        if ($row.Test -cnotin @('Direct','VPN','Literal') -or
            $row.Expected -isnot [bool] -or $row.Connected -isnot [bool] -or
            $row.CurlExit -isnot [ValueType] -or $row.CurlExit -lt 0 -or $row.CurlExit -gt 255) {
            throw 'Unexpected result schema'
        }
        [pscustomobject]@{
            Test = $row.Test
            Expected = $row.Expected
            Connected = $row.Connected
            CurlExit = [int]$row.CurlExit
        }
    }
}
[pscustomobject]@{
    System = & (Join-Path $PSScriptRoot 'router-preflight.ps1')
    Results = @($records)
} | ConvertTo-Json -Depth 4 | Set-Content -LiteralPath $Output -Encoding UTF8
