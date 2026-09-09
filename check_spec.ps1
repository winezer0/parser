param(
    [switch]$SkipSize
)

$ErrorActionPreference = "Stop"
$root = Split-Path -Parent $MyInvocation.MyCommand.Path
$violations = [System.Collections.Generic.List[string]]::new()

function Add-Violation([string]$message) {
    $violations.Add($message)
}

$goFiles = Get-ChildItem -LiteralPath $root -Recurse -File -Filter *.go |
    Where-Object {
        $_.FullName -notmatch '\\vendor\\' -and
        -not ((Get-Content -LiteralPath $_.FullName -TotalCount 10) -match '^// Code generated .* DO NOT EDIT\.$')
    }
$productionFiles = $goFiles | Where-Object { $_.Name -notmatch '_test\.go$' }

if (-not $SkipSize) {
    foreach ($file in $productionFiles) {
        $lineCount = (Get-Content -LiteralPath $file.FullName).Count
        if ($lineCount -gt 400) {
            Add-Violation ("production file exceeds 400 lines: {0} ({1})" -f $file.FullName, $lineCount)
        }
    }

    $baseTypesDir = [System.IO.Path]::GetFullPath((Join-Path $root "basetypes"))
    $packageDirs = $productionFiles |
        Where-Object { [System.IO.Path]::GetFullPath($_.DirectoryName) -ne $baseTypesDir } |
        Group-Object DirectoryName
    foreach ($group in $packageDirs) {
        if ($group.Count -gt 15) {
            Add-Violation ("package has more than 15 handwritten files: {0} ({1})" -f $group.Name, $group.Count)
        }
    }
}

foreach ($file in $productionFiles) {
    $content = Get-Content -LiteralPath $file.FullName -Raw
    if ($content -match '(?m)\bTo\s*:\s*(?:"|fmt\.|strings\.|[A-Za-z_][A-Za-z0-9_]*\s*\+)') {
        Add-Violation ("edge target must be built by ToNode: {0}" -f $file.FullName)
    }
    if ($content -match '(?m)\bKind\s*:\s*"') {
        Add-Violation ("node or edge type must use basetypes constants: {0}" -f $file.FullName)
    }
}

$testFiles = $goFiles | Where-Object { $_.Name -match '_test\.go$' }
foreach ($file in $testFiles) {
    $content = Get-Content -LiteralPath $file.FullName -Raw
    if ($content -cmatch '(?m)(C:\\\\Users\\windows|C:\\\\ISEC\\Deving)') {
        Add-Violation ("test contains an absolute local path: {0}" -f $file.FullName)
    }
}

$allowedBaseTypesTreeSitter = @(
    (Join-Path $root "basetypes\extractor_handler_ctx.go"),
    (Join-Path $root "basetypes\file_fact_index.go"),
    (Join-Path $root "basetypes\syntax_facts.go"),
    (Join-Path $root "basetypes\syntax_node_index.go")
)
$baseTypesFiles = Get-ChildItem -LiteralPath (Join-Path $root "basetypes") -File -Filter *.go |
    Where-Object { $_.Name -notmatch '_test\.go$' }
foreach ($file in $baseTypesFiles) {
    $content = Get-Content -LiteralPath $file.FullName -Raw
    if ($content -match 'github\.com/winezer0/parser/tsitter' -and $allowedBaseTypesTreeSitter -notcontains $file.FullName) {
        Add-Violation ("unexpected basetypes -> tsitter dependency: {0}" -f $file.FullName)
    }
    if ($content -match 'github\.com/winezer0/parser/languages/langutils') {
        Add-Violation ("unexpected basetypes -> langutils dependency: {0}" -f $file.FullName)
    }
}

if ($violations.Count -gt 0) {
    foreach ($violation in $violations) {
        Write-Error -Message $violation -ErrorAction Continue
    }
    exit 1
}

Write-Output "parser specification checks passed"
