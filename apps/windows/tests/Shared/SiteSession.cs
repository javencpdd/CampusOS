using System.IO;
using System.Text.Json;
using CampusOS.Client.Forum;

internal static class SiteSession
{
    internal static async Task<ForumSession> Connect(Accounts accounts, CancellationToken ct)
    {
        using var data = await JsonDocument.ParseAsync(Console.OpenStandardInput(), cancellationToken: ct);
        var raw = data.RootElement.GetProperty("origin").GetString()!;
        var origin = new Uri(raw);
        if (raw != $"http://127.0.0.1:{origin.Port}" || origin.Port is < 1024 or > 65535)
            throw new InvalidDataException("Expected the ephemeral loopback forum");
        var key = data.RootElement.GetProperty("key").GetString()!;
        return await accounts.ImportAsync(origin, "阅读演练", key, (review, token) =>
            Task.FromResult(review.Origin == origin && review.Access.Actions.Contains("浏览校园帖子")), ct)
            ?? throw new InvalidDataException("Missing campus permission");
    }
}
