using System.Reflection;
using System.Text.Json;

try
{
    if (args.Length != 1)
        throw new ArgumentException("Expected the full path to client.realm.");

    if (args[0] == "--classic-taiko-samples")
    {
        using var sampleOutput = Console.OpenStandardOutput();
        JsonSerializer.Serialize(sampleOutput, ReadClassicTaikoSamples());
        return 0;
    }

    if (args[0] is "--performance" or "--performance-live")
    {
        RulesetPerformance.Run(args[0] == "--performance-live");
        return 0;
    }

    // Bind to the installed Realm version instead of requiring a particular
    // version of its managed assembly on the user's machine.
    var realmType = Type.GetType("Realms.Realm, Realm", true)!;
    var configurationType = Type.GetType("Realms.RealmConfiguration, Realm", true)!;
    dynamic config = Activator.CreateInstance(configurationType, args[0])!;
    config.IsReadOnly = true;
    config.IsDynamic = true;
    var open = realmType.GetMethods().First(method => method.Name == "GetInstance" &&
        method.GetParameters() is [var configuration] && configuration.ParameterType.IsAssignableFrom(configurationType));
    using var connection = (IDisposable)open.Invoke(null, new object[] { config })!;
    dynamic realm = connection;
    var sets = new List<Set>();
    var skins = new List<Skin>();
    var scores = new List<Replay>();

    foreach (dynamic set in realm.DynamicApi.All("BeatmapSet"))
    {
        if ((bool)set.DeletePending)
            continue;

        var maps = new List<Chart>();
        foreach (dynamic map in set.Beatmaps)
        {
            if (map.Ruleset == null || map.Metadata == null || map.Difficulty == null)
                continue;

            var mode = (string)map.Ruleset.ShortName;
            if ((bool)map.Hidden || !IsGameplayMode(mode))
                continue;

            dynamic metadata = map.Metadata;
            dynamic diff = map.Difficulty;
            maps.Add(new Chart((string)map.Hash, (string)map.MD5Hash, mode,
                (int)map.OnlineID, (string)metadata.Artist, (string)metadata.ArtistUnicode, (string)metadata.Title,
                (string)metadata.TitleUnicode, metadata.Author == null ? "" : (string)metadata.Author.Username, (string)map.DifficultyName,
                (string)metadata.AudioFile, (string)metadata.BackgroundFile, (int)metadata.PreviewTime,
                (double)map.Length, (double)map.BPM, (double)map.StarRating,
                (double)diff.CircleSize, (double)diff.ApproachRate, (double)diff.OverallDifficulty, (double)diff.DrainRate));
        }

        if (maps.Count > 0)
            sets.Add(new Set(((Guid)set.ID).ToString(), (int)set.OnlineID, NamedFiles(set.Files), maps));
    }

    foreach (dynamic skin in realm.DynamicApi.All("Skin"))
    {
        if (!(bool)skin.DeletePending)
            skins.Add(new Skin(((Guid)skin.ID).ToString(), (string)skin.Name, (string)skin.Creator, (string)skin.Hash, (string)skin.InstantiationInfo, NamedFiles(skin.Files)));
    }

    foreach (dynamic score in realm.DynamicApi.All("Score"))
    {
        if ((bool)score.DeletePending || score.BeatmapInfo == null || score.BeatmapInfo.Metadata == null || score.Ruleset == null)
            continue;

        var mode = (string)score.Ruleset.ShortName;
        if (!IsGameplayMode(mode))
            continue;

        foreach (NamedFile file in NamedFiles(score.Files))
        {
            if (file.Name.EndsWith(".osr", StringComparison.OrdinalIgnoreCase))
                scores.Add(new Replay(file, mode, (string)score.BeatmapInfo.MD5Hash,
                    (string)score.BeatmapInfo.Metadata.Title, (string)score.BeatmapInfo.DifficultyName,
                    (DateTimeOffset)score.Date));
        }
    }

    using var output = Console.OpenStandardOutput();
    JsonSerializer.Serialize(output, new Library(sets, skins, scores));
    return 0;
}
catch (Exception error)
{
    Console.Error.WriteLine(error.GetBaseException().Message);
    return 1;
}

static List<NamedFile> NamedFiles(IEnumerable<dynamic> files)
{
    var result = new List<NamedFile>();
    foreach (dynamic file in files)
    {
        if (file.File != null)
            result.Add(new NamedFile((string)file.Filename, (string)file.File.Hash));
    }

    return result;
}

static bool IsGameplayMode(string mode) => mode is "osu" or "taiko" or "fruits" or "mania";

static Dictionary<string, byte[]> ReadClassicTaikoSamples()
{
    var resources = Assembly.Load("osu.Game.Resources");
    var samples = new Dictionary<string, byte[]>();
    foreach (var bank in new[] { "normal", "soft", "drum" })
    {
        foreach (var sound in new[] { "hitnormal", "hitclap", "hitfinish", "hitwhistle" })
        {
            var name = $"{bank}-{sound}";
            using var sample = resources.GetManifestResourceStream($"osu.Game.Resources.Skins.Legacy.taiko-{name}.wav");
            if (sample == null)
                continue;
            using var buffer = new MemoryStream();
            sample.CopyTo(buffer);
            samples.Add(name, buffer.ToArray());
        }
    }
    return samples;
}

record Library(List<Set> Sets, List<Skin> Skins, List<Replay> Replays);
record Set(string ID, int OnlineID, List<NamedFile> Files, List<Chart> Charts);
record NamedFile(string Name, string Hash);
record Skin(string ID, string Name, string Creator, string Hash, string InstantiationInfo, List<NamedFile> Files);
record Replay(NamedFile File, string Mode, string MD5, string Title, string Difficulty, DateTimeOffset Date);
record Chart(string SHA256, string MD5, string Mode, int OnlineID, string Artist, string ArtistUnicode,
    string Title, string TitleUnicode, string Author, string Difficulty, string Audio, string Background,
    int PreviewTime, double Length, double BPM, double Stars, double CS, double AR, double OD, double HP);
