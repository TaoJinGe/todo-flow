param(
    [string]$Dir = "bin",
    [string]$Output = "SHA256SUMS.txt"
)

# Generate SHA256 checksums for release artifacts (non-recursive).
$ErrorActionPreference = "Stop"
$files = Get-ChildItem -Path $Dir -File | Where-Object { $_.Name -ne $Output }
if (-not $files) {
    Write-Error "No files to hash in $Dir"
    exit 1
}
$lines = foreach ($file in $files) {
    $hash = (Get-FileHash -Path $file.FullName -Algorithm SHA256).Hash.ToLower()
    "{0}  {1}" -f $hash, $file.Name
}
$target = Join-Path $Dir $Output
$lines | Set-Content -Path $target -Encoding ascii
Write-Output "Wrote $target"
Get-Content $target