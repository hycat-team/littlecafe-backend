#requires -Version 5.1
$ErrorActionPreference = 'Stop'

$repoRoot = (Resolve-Path (Join-Path $PSScriptRoot '..\..')).Path
$failures = New-Object System.Collections.Generic.List[string]

function Add-Failure([string]$message) {
    $failures.Add($message)
}

function Assert-Contains([string]$path, [string]$marker) {
    if (-not (Test-Path -LiteralPath $path)) {
        Add-Failure "missing file: $path"
        return
    }
    $content = Get-Content -LiteralPath $path -Raw
    if (-not $content.Contains($marker)) {
        Add-Failure "missing marker in ${path}: $marker"
    }
}

$templateMarkers = @{
    'spec-template.md' = @(
        '**Feature Branch**: `feat/[slug]`'
    )
    'plan-template.md' = @(
        '**Branch**: `feat/[slug]`',
        '**Feature**: `specs/[owner]-[NNN]-[slug]`'
    )
    'tasks-template.md' = @(
        '**Tests**: Required by repository policy',
        '## Parallel and wave rules',
        '### Frontend handoff decision',
        '### Backend integration handoff decision'
    )
}

foreach ($name in $templateMarkers.Keys) {
    $path = Join-Path $repoRoot ".specify/templates/overrides/$name"
    foreach ($marker in $templateMarkers[$name]) {
        Assert-Contains $path $marker
    }
}

$tasksTemplate = Join-Path $repoRoot '.specify/templates/overrides/tasks-template.md'
foreach ($forbidden in @('[###-feature-name]', 'Tests are OPTIONAL')) {
    if ((Test-Path -LiteralPath $tasksTemplate) -and (Get-Content -LiteralPath $tasksTemplate -Raw).Contains($forbidden)) {
        Add-Failure "tasks-template.md still contains upstream sample marker: $forbidden"
    }
}

$specsRoot = Join-Path $repoRoot 'specs'
if (Test-Path -LiteralPath $specsRoot) {
    Get-ChildItem -LiteralPath $specsRoot -Directory | ForEach-Object {
        $featureDir = $_.FullName
        $metaPath = Join-Path $featureDir 'meta.json'
        if (-not (Test-Path -LiteralPath $metaPath)) {
            return
        }
        $meta = Get-Content -LiteralPath $metaPath -Raw | ConvertFrom-Json
        if ($meta.status -eq 'closed') {
            return
        }
        if (-not $meta.slug -or -not $meta.branch) {
            Add-Failure "meta.json missing slug/branch: $metaPath"
            return
        }
        Assert-Contains (Join-Path $featureDir 'spec.md') "**Feature Branch**: ``feat/$($meta.slug)``"
        Assert-Contains (Join-Path $featureDir 'plan.md') "**Feature**: ``specs/$($_.Name)``"
        $tasksPath = Join-Path $featureDir 'tasks.md'
        foreach ($marker in @(
            '**Tests**',
            '## Parallel and wave rules',
            '### Frontend handoff decision',
            '### Backend integration handoff decision'
        )) {
            Assert-Contains $tasksPath $marker
        }
    }
}

if ($failures.Count -gt 0) {
    [Console]::Error.WriteLine('template marker check failed:')
    foreach ($failure in $failures) {
        [Console]::Error.WriteLine(" - $failure")
    }
    exit 1
}

Write-Output 'OK: template markers are consistent.'
