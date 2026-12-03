using System.Collections;
using System.Reflection;
using System.Text.Json;

static class RulesetPerformance
{
    private static readonly JsonSerializerOptions jsonOptions = new() { PropertyNameCaseInsensitive = true };

    public static void Run(bool live)
    {
        string input = live ? Console.In.ReadLine() ?? "" : Console.In.ReadToEnd();
        var request = JsonSerializer.Deserialize<Request>(input, jsonOptions)
                      ?? throw new ArgumentException("Missing performance request");
        var rulesetName = request.Mode switch
        {
            "osu" => "Osu",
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

        var multiplierContext = Activator.CreateInstance(GameType("Rulesets.Scoring.ScoreMultiplierContext"),
            new object?[] { map.BeatmapInfo.Difficulty, null })!;
        double multiplier = ruleset.CreateScoreMultiplierCalculator((dynamic)multiplierContext).CalculateFor(activeMods);
        double stars = (double)attributes.StarRating;
        var hitResult = GameType("Rulesets.Scoring.HitResult");
        var statsType = typeof(Dictionary<,>).MakeGenericType(hitResult, typeof(int));
        (double Time, object Attributes)[] timed = live || request.Samples is { Length: > 0 }
            ? ((IEnumerable)difficulty.CalculateTimed(activeMods, CancellationToken.None)).Cast<object>()
                .Select(entry => ((double)((dynamic)entry).Time, (object)((dynamic)entry).Attributes))
                .OrderBy(entry => entry.Item1).ToArray()
            : [];

        double Calculate(Sample sample)
        {
            if (sample.Statistics is not { Count: > 0 })
                return 0;

            var statistics = (IDictionary)Activator.CreateInstance(statsType)!;
            foreach (var (name, count) in sample.Statistics)
            {
                if (Enum.TryParse(hitResult, name.Replace("_", ""), ignoreCase: true, out var key) && key != null)
                    statistics[key] = count;
            }
            score.Statistics = (dynamic)statistics;
            score.Accuracy = sample.Accuracy;
            score.MaxCombo = sample.Combo;
            score.IsLegacyScore = request.Legacy;
            if (sample.Complete || timed.Length == 0)
                return performance.Calculate(score, attributes).Total;

            int lo = 0, hi = timed.Length;
            while (lo < hi)
            {
                int mid = (lo + hi) / 2;
                if (timed[mid].Time <= sample.Time)
                    lo = mid + 1;
                else
                    hi = mid;
            }
            return performance.Calculate(score, (dynamic)timed[Math.Max(0, lo - 1)].Attributes).Total;
        }

        if (live)
        {
            Console.WriteLine(JsonSerializer.Serialize(new Result(stars, maxPP, null, multiplier, null)));
            while (Console.In.ReadLine() is { } line)
            {
                var sample = JsonSerializer.Deserialize<Sample>(line, jsonOptions) ?? throw new ArgumentException("Missing performance sample");
                Console.WriteLine(JsonSerializer.Serialize(new Result(stars, maxPP, Calculate(sample), multiplier, null)));
            }
            return;
        }

        double? pp = request.Statistics is { Count: > 0 }
            ? Calculate(new Sample(0, request.Statistics, request.Accuracy, request.Combo, true))
            : null;
        var points = request.Samples?.Select(Calculate).ToArray();
        JsonSerializer.Serialize(Console.OpenStandardOutput(), new Result(stars, maxPP, pp, multiplier, points));
    }

    private record Request(string Mode, string Beatmap, Mod[]? Mods, Dictionary<string, int>? Statistics, double Accuracy, int Combo, bool Legacy, Sample[]? Samples);
    private record Sample(double Time, Dictionary<string, int>? Statistics, double Accuracy, int Combo, bool Complete);
    private record Mod(string Acronym, Dictionary<string, JsonElement>? Settings);
    private record Result(double Stars, double MaxPP, double? PP, double? ScoreMultiplier, double[]? Points);
}
