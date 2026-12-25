param(
    [Parameter(Mandatory)][int]$RootId,
    [Parameter(Mandatory)][ValidateRange(1, 86400)][int]$Seconds
)
$ErrorActionPreference = 'Stop'

function Read-Sample {
    $ids = @($RootId)
    do {
        $filter = ($ids | ForEach-Object { "ParentProcessId=$_" }) -join ' OR '
        $more = @(Get-CimInstance Win32_Process -Filter $filter -Property ProcessId,Name |
            Where-Object { $_.Name -eq 'msedgewebview2.exe' -and $_.ProcessId -notin $ids } |
            Select-Object -ExpandProperty ProcessId)
        $ids += $more
    } while ($more.Count)
    if ($ids.Count -lt 2) { throw 'No child WebView2 processes' }
    $processes = Get-Process -Id $ids
    [pscustomobject]@{
        Ids = ($ids | Sort-Object) -join ','
        Count = $ids.Count
        CPU = ($processes | Measure-Object CPU -Sum).Sum
        MiB = [math]::Round(($processes | Measure-Object PrivateMemorySize64 -Sum).Sum / 1MB, 1)
        Handles = ($processes | Measure-Object Handles -Sum).Sum
    }
}

$start = Read-Sample
$clock = [Diagnostics.Stopwatch]::StartNew()
Start-Sleep -Seconds $Seconds
$end = Read-Sample
$elapsed = $clock.Elapsed.TotalSeconds
if ($start.Ids -ne $end.Ids) { throw 'Process tree changed; rerun before comparing CPU times' }
$cpu = [math]::Round(100 * ($end.CPU - $start.CPU) / $elapsed / [Environment]::ProcessorCount, 3)
"$($end.Count) processes, $([math]::Round($elapsed,1)) s, CPU $cpu%, private MiB $($start.MiB) -> $($end.MiB), handles $($start.Handles) -> $($end.Handles)"
