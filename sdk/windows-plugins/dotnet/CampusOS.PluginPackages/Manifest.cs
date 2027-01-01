using System.Globalization;
using System.Text.Json;
using System.Text.Json.Serialization;
using System.Text.RegularExpressions;

namespace CampusOS.PluginPackages;

public sealed record PluginCommand(string Id, string Label);

public sealed record Manifest(int Format, string Target, string Id, string Version, int HostApi, string Entry,
    PluginCommand[] Commands, string[] Permissions)
{
    internal static readonly JsonSerializerOptions Json = new()
    {
        PropertyNamingPolicy = JsonNamingPolicy.CamelCase,
        PropertyNameCaseInsensitive = false,
        UnmappedMemberHandling = JsonUnmappedMemberHandling.Disallow,
        AllowDuplicateProperties = false,
        MaxDepth = 6,
        RespectNullableAnnotations = true,
        RespectRequiredConstructorParameters = true
    };

    public const string Storage = "storage.private";
    private const string NamePart = "[a-z][a-z0-9-]{0,31}";

    internal static bool ValidIdentity(string id, string version) => id.Length <= 96 &&
        Regex.IsMatch(id, @"\A" + NamePart + @"(?:\." + NamePart + @"){1,3}\z") &&
        Regex.IsMatch(version, @"\A(?:0|[1-9][0-9]{0,3})(?:\.(?:0|[1-9][0-9]{0,3})){2}\z");

    internal static bool ValidPermissions(string[] values) => values.Length is >= 1 and <= 5 &&
        values.All(p => p is Storage or "posts.campus.read" or "posts.mine.read" or "posts.mine.write" or "files.write") &&
        values.Distinct().Count() == values.Length;

    public static Manifest Parse(ReadOnlySpan<byte> bytes)
    {
        if (bytes.Length is 0 or > 32768) throw new InvalidDataException();
        var m = JsonSerializer.Deserialize<Manifest>(bytes, Json) ?? throw new InvalidDataException();
        if (m.Format != 1 || m.HostApi != 1 || m.Target != "windows-user" || m.Entry != "plugin.wasm" ||
            !ValidIdentity(m.Id, m.Version) || m.Commands.Length is < 1 or > 8 || !ValidPermissions(m.Permissions))
            throw new InvalidDataException("Invalid personal plugin manifest.");
        foreach (var command in m.Commands)
        {
            if (command == null || !Regex.IsMatch(command.Id, @"\A" + NamePart + @"\z") ||
                command.Label.Length is < 1 or > 60 || command.Label != command.Label.Trim() ||
                command.Label.Any(c => char.GetUnicodeCategory(c) is UnicodeCategory.Control or UnicodeCategory.Format or
                    UnicodeCategory.LineSeparator or UnicodeCategory.ParagraphSeparator or UnicodeCategory.Surrogate))
                throw new InvalidDataException("Invalid command.");
        }
        if (m.Commands.Select(c => c.Id).Distinct().Count() != m.Commands.Length) throw new InvalidDataException();
        return m;
    }
}
