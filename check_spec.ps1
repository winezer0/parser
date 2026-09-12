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

$parserOwnedFiles = $productionFiles | Where-Object { $_.FullName -match '\\languages\\langutils\\parserowned\\' }
foreach ($file in $parserOwnedFiles) {
    $content = Get-Content -LiteralPath $file.FullName -Raw
    if ($content -cmatch '\bbuiltinTypeNames\b|\bknownStdSymbols\b|\bgoQueryGetSymbol\b') {
        Add-Violation ("parserowned must query langmeta catalogs instead of local symbol catalogs: {0}" -f $file.FullName)
    }
    if ($content -match 'map\[string\]map\[string\](bool|struct\s*\{\})') {
        Add-Violation ("parserowned must not maintain language-to-symbol catalogs: {0}" -f $file.FullName)
    }
    if ($content -match 'stdlib\.LookupGlobal\([^,]+,\s*""') {
        Add-Violation ("parserowned unqualified stdlib lookups must enforce visibility evidence: {0}" -f $file.FullName)
    }
    if ($content -match 'FindGlobalCandidatesByName|LookupVisibleGlobal|withImportEvidence|importProvidesGlobal') {
        Add-Violation ("parserowned must delegate visibility and import matching to langmeta/system: {0}" -f $file.FullName)
    }
    if ($content -match '\bbuiltin\.Lookup|\bstdlib\.(Lookup|FindGlobalCandidates|IsStdLib)') {
        Add-Violation ("parserowned must not query builtin or stdlib identity catalogs directly: {0}" -f $file.FullName)
    }
    if ($content -match 'langmeta/stdlib') {
        Add-Violation ("parserowned must consume system identities instead of importing stdlib: {0}" -f $file.FullName)
    }
}

foreach ($file in $productionFiles) {
    $content = Get-Content -LiteralPath $file.FullName -Raw
    if ($content -match 'LookupGlobal|LookupVisibleGlobal|FindGlobalCandidatesByName|CanonicalSymbolName|importProvidesGlobal') {
        Add-Violation ("obsolete system-symbol API is forbidden: {0}" -f $file.FullName)
    }
    if ($file.FullName -notmatch '\\langmeta\\(stdlib|system)\\' -and $content -match 'langmeta/internal/stdlibglobal') {
        Add-Violation ("private stdlib global catalog may only be consumed by langmeta: {0}" -f $file.FullName)
    }
    if ($file.FullName -match '\\languages\\' -and
        $file.FullName -notmatch '\\languages\\langutils\\parserowned\\' -and
        ($content -match '(?s)ToNode\s*\{[^}]*SystemLayer\s*:[^}]*IsResolved\s*:\s*true' -or
         $content -match '(?s)ToNode\s*\{[^}]*IsResolved\s*:\s*true[^}]*SystemLayer\s*:')) {
        Add-Violation ("system ToNode targets must be resolved through parserowned materialization: {0}" -f $file.FullName)
    }
}

$codeindexRoot = [System.IO.Path]::GetFullPath((Join-Path $root "..\codeindex"))
if (Test-Path -LiteralPath $codeindexRoot) {
    $codeindexFiles = Get-ChildItem -LiteralPath $codeindexRoot -Recurse -File -Filter *.go |
        Where-Object { $_.Name -notmatch '_test\.go$' }
    foreach ($file in $codeindexFiles) {
        $content = Get-Content -LiteralPath $file.FullName -Raw
        if ($content -match 'LookupGlobal|LookupVisibleGlobal|FindGlobalCandidatesByName|CanonicalSymbolName|importProvidesGlobal|system\.Classify\s*\(') {
            Add-Violation ("codeindex must not use obsolete system-symbol APIs: {0}" -f $file.FullName)
        }
        if ($file.FullName -match '\\resolver\\callfilter\\' -and $content -match 'langmeta/(builtin|stdlib)') {
            Add-Violation ("callfilter must consume langmeta/system instead of catalogs: {0}" -f $file.FullName)
        }
    }
}

foreach ($file in $productionFiles) {
    $content = Get-Content -LiteralPath $file.FullName -Raw
    if ($content -match '\bbuiltin\.(Lookup|MakeToNode|MakeToNodeID|LookupAndMakeToNode)\s*\(') {
        Add-Violation ("builtin queries must preserve explicit or unique symbol kind: {0}" -f $file.FullName)
    }
}

if ($violations.Count -gt 0) {
    foreach ($violation in $violations) {
        Write-Error -Message $violation -ErrorAction Continue
    }
    exit 1
}

Write-Output "parser specification checks passed"
