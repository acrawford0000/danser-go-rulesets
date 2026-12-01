using System.Collections;
using System.Reflection;
using System.Text.Json;

static class RulesetPerformance
{
    public static void Run()
    {
        var request = JsonSerializer.Deserialize<Request>(Console.In.ReadToEnd(), new JsonSerializerOptions { PropertyNameCaseInsensitive = true })
                      ?? throw new ArgumentException("Missing performance request");
        var rulesetName = request.Mode switch
        {
            "taiko" => "Taiko",
            "catch" => "Catch",
            "mania" => "Mania",
            _ => throw new ArgumentException($"Unknown ruleset {request.Mode}")
        };
        var game = Assembly.Load("osu.Game");
        Assembly.Load("osu.Game.Rulesets.Osu");
        Type GameType(string name) => game.GetType("osu.Game." + name, true)!;
        var rulesetType = Assembly.Load($"osu.Game.Rulesets.{rulesetName}")
                                  .GetType($"osu.Game.Rulesets.{rulesetName}.{rulesetName}Ruleset", true)!;
        dynamic ruleset = Activator.CreateInstance(rulesetType)!;
        var storage = Assembly.Load("osu.Framework").GetType("osu.Framework.Platform.Storage", true)!;
        var store = GameType("Rulesets.AssemblyRulesetStore").GetConstructor(new[] { storage })!
                        .Invoke(new object?[] { null });
        GameType("Beatmaps.Formats.Decoder").GetMethod("RegisterDependencies")!.Invoke(null, new[] { store });
        dynamic map = Activator.CreateInstance(GameType("Beatmaps.FlatWorkingBeatmap"), request.Beatmap, null)!;

        var apiModType = GameType("Online.API.APIMod");
        var modType = GameType("Rulesets.Mods.Mod");
        var bindMod = GameType("Scoring.ConfiguredModExtensions").GetMethod("ToMod")!;
        var mods = Array.CreateInstance(modType, request.Mods?.Length ?? 0);
        for (var i = 0; i < mods.Length; i++)
        {
            var entry = request.Mods![i];
            dynamic apiMod = Activator.CreateInstance(apiModType)!;
            apiMod.Acronym = entry.Acronym;
            if (entry.Settings != null)
            {
                foreach (var (name, value) in entry.Settings)
                {
                    object setting = value.ValueKind switch
                    {
                        JsonValueKind.Number => value.GetDouble(),
                        JsonValueKind.True or JsonValueKind.False => value.GetBoolean(),
                        JsonValueKind.String => value.GetString()!,
                        _ => throw new ArgumentException($"Unsupported value for {name}")
                    };
                    apiMod.Settings.Add(name, setting);
                }
            }
            object mod = bindMod.Invoke(null, new object[] { apiMod, ruleset })!;
            if (mod.GetType().Name == "UnknownMod")
                throw new ArgumentException($"The installed ruleset does not offer {entry.Acronym}");
            mods.SetValue(mod, i);
        }

        dynamic activeMods = mods;
        dynamic difficulty = ruleset.CreateDifficultyCalculator(map);
        dynamic attributes = difficulty.Calculate(activeMods, CancellationToken.None);
        dynamic performance = ruleset.CreatePerformanceCalculator();

        dynamic score = Activator.CreateInstance(GameType("Scoring.ScoreInfo"), new object?[] { null, null, null })!;
        score.BeatmapInfo = map.BeatmapInfo;
        score.Ruleset = ruleset.RulesetInfo;
        score.Mods = activeMods;
        score.Accuracy = 1.0;
        score.MaxCombo = attributes.MaxCombo;
        dynamic playable = map.GetPlayableBeatmap(ruleset.RulesetInfo, activeMods);
        dynamic processor = ruleset.CreateScoreProcessor();
        processor.ApplyBeatmap(playable);
        score.Statistics = processor.MaximumStatistics;
        double maxPP = performance.Calculate(score, attributes).Total;

        double? pp = null;
        if (request.Statistics is { Count: > 0 })
        {
            var hitResult = GameType("Rulesets.Scoring.HitResult");
            var statistics = (IDictionary)Activator.CreateInstance(typeof(Dictionary<,>).MakeGenericType(hitResult, typeof(int)))!;
            foreach (var (name, count) in request.Statistics)
            {
                if (Enum.TryParse(hitResult, name.Replace("_", ""), ignoreCase: true, out var key) && key != null)
                    statistics[key] = count;
            }
            score.Statistics = (dynamic)statistics;
            score.Accuracy = request.Accuracy;
            score.MaxCombo = request.Combo;
            score.IsLegacyScore = request.Legacy;
            pp = performance.Calculate(score, attributes).Total;
        }
        JsonSerializer.Serialize(Console.OpenStandardOutput(), new Result((double)attributes.StarRating, maxPP, pp));
    }

    private record Request(string Mode, string Beatmap, Mod[]? Mods, Dictionary<string, int>? Statistics, double Accuracy, int Combo, bool Legacy);
    private record Mod(string Acronym, Dictionary<string, JsonElement>? Settings);
    private record Result(double Stars, double MaxPP, double? PP);
}
