param([string]$Install, [string]$Beatmap, [switch]$Live)
$ErrorActionPreference = 'Stop'
foreach ($assembly in 'osu.Framework.dll', 'osu.Game.dll', 'osu.Game.Rulesets.Taiko.dll') {
    [Reflection.Assembly]::LoadFrom((Join-Path $Install $assembly)) | Out-Null
}
$ruleset = [osu.Game.Rulesets.Taiko.TaikoRuleset]::new()
$store = [osu.Game.Rulesets.AssemblyRulesetStore]::new()
[osu.Game.Beatmaps.Formats.Decoder]::RegisterDependencies($store)
$map = [osu.Game.Beatmaps.FlatWorkingBeatmap]::new($Beatmap)
$mods = [System.Collections.Generic.List[osu.Game.Rulesets.Mods.Mod]]::new()
foreach ($entry in (ConvertFrom-Json -InputObject $env:DANSER_TAIKO_PERFORMANCE_MODS -AsHashtable)) {
    if (!$entry) { continue }
    $apiMod = [osu.Game.Online.API.APIMod]::new()
    $apiMod.Acronym = $entry.acronym
    foreach ($key in $entry.settings.Keys) {
        $apiMod.Settings[$key] = $entry.settings[$key]
    }
    $mods.Add([osu.Game.Scoring.ConfiguredModExtensions]::ToMod($apiMod, $ruleset))
}
$activeMods = $mods.ToArray()
$token = [System.Threading.CancellationToken]::None
$difficulty = $ruleset.CreateDifficultyCalculator($map)
$timeSeries = $difficulty.CalculateTimed($activeMods, $token)
$full = $difficulty.Calculate($activeMods, $token)
$performance = $ruleset.CreatePerformanceCalculator()
$score = [osu.Game.Scoring.ScoreInfo]::new()
$score.BeatmapInfo = $map.BeatmapInfo
$score.Ruleset = $ruleset.RulesetInfo
$score.Mods = $activeMods
$great = [osu.Game.Rulesets.Scoring.HitResult]::Great
$ok = [osu.Game.Rulesets.Scoring.HitResult]::Ok
$miss = [osu.Game.Rulesets.Scoring.HitResult]::Miss
$score.Accuracy = 1
$score.MaxCombo = $full.MaxCombo
$processor = $ruleset.CreateScoreProcessor()
$processor.ApplyBeatmap($map.GetPlayableBeatmap($ruleset.RulesetInfo, $activeMods))
$score.Statistics = $processor.MaximumStatistics
$maxPP = $performance.Calculate($score, $full).Total

function Measure-Judgement($event) {
    $low = 0
    $high = $timeSeries.Count
    while ($low -lt $high) {
        $mid = ($low + $high) -shr 1
        if ($timeSeries[$mid].Time -le $event.EndTime) { $low = $mid + 1 } else { $high = $mid }
    }
    $attributes = if ($timeSeries.Count -gt 0) { $timeSeries[[Math]::Max(0, $low - 1)].Attributes } else { $full }
    $score.MaxCombo = $event.Combo
    $score.Accuracy = ($event.Great + $event.OK / 2.0) / ($event.Great + $event.OK + $event.Miss)
    $score.Statistics[$great] = $event.Great
    $score.Statistics[$ok] = $event.OK
    $score.Statistics[$miss] = $event.Miss
    return $performance.Calculate($score, $attributes).Total
}

if ($Live) {
    [Console]::WriteLine((@{ Stars = $full.StarRating; MaxPP = $maxPP } | ConvertTo-Json -Compress))
    while ($null -ne ($line = [Console]::In.ReadLine())) {
        $point = Measure-Judgement (ConvertFrom-Json -InputObject $line)
        [Console]::WriteLine((ConvertTo-Json -InputObject $point -Compress))
    }
    return
}
$inputEvents = ConvertFrom-Json -InputObject ([Console]::In.ReadToEnd()) -NoEnumerate
$points = [System.Collections.Generic.List[double]]::new()
$points.Add(0)
foreach ($event in $inputEvents) {
    $points.Add((Measure-Judgement $event))
}
@{ Stars = $full.StarRating; MaxPP = $maxPP; Points = $points } | ConvertTo-Json -Compress
