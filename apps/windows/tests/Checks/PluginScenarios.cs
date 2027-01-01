using System.Security.Cryptography;
using CampusOS.Client.Broker;
using CampusOS.Client.Forum;
using CampusOS.Client.Forum.Editing;
using CampusOS.Client.Plugins;
using CampusOS.PluginPackages;

internal static partial class PluginScenarios
{
    private static Task<bool> Yes(Review review, CancellationToken token) => Task.FromResult(true);
    private static Task<string?> NoFile(CancellationToken token) => throw new InvalidOperationException();

    internal static async Task RunAsync(ForumSession session, string folder)
    {
        using var publisher = ECDsa.Create(ECCurve.NamedCurves.nistP256);
        using var host = new PluginHost(session);
        var pkg = Packages.Fixture(publisher);
        await ThrowsAsync<InvalidOperationException>(() => host.InstallAsync(pkg, Yes, default));
        bool failedTrial = false;
        byte[]? action = null;
        Guid found = Guid.Empty;
        bool returning = false;
        // Simulates the untrusted pipe endpoint, never the broker, SDK or site.
        host.UseTestWorker(async (module, command, request, ct) =>
        {
            if (command.Span[0] == 0xfe)
            {
                if (failedTrial) throw new InvalidDataException();
                await request([0], ct);
                return new WorkerMetrics(0, 1);
            }
            True(command.Span[0] == 0x10 && command.Length < 80);
            if (action != null)
            {
                await request(action, ct);
                return new WorkerMetrics(1, 1);
            }
            var visible = await request([1], ct) ?? throw new InvalidDataException();
            True(visible.Length >= 29 && visible[0] == 0x11 && visible[1] != 0);
            found = new Guid(visible.AsSpan(3, 16), true);
            await request([2, 1, 0, .. found.ToByteArray(true)], ct);
            returning = true;
            return new WorkerMetrics(2, 1);
        });
        var item = (await host.InstallAsync(pkg, Yes, default))!;
        True(item.Access == null && host.Inventory().Items.Single().Instance == item.Instance);
        var command = new Gesture("collect", "校园", "自习室", null);
        await ThrowsAsync<UnauthorizedAccessException>(() => host.RunAsync(item, command, Yes, NoFile, default));
        var demo = await host.DemoAsync(item, "collect", default);
        True(demo.Posts.Length == 1 && demo.Posts[0].Title.StartsWith("图书馆", StringComparison.Ordinal));
        Guid board = session.Primary.Scope.Resources.Boards.Ids.Single();
        await ThrowsAsync<UnauthorizedAccessException>(() => host.AuthorizeAsync(item, Guid.NewGuid(),
            pkg.Manifest.Permissions, Yes, default));
        await ThrowsAsync<UnauthorizedAccessException>(() => host.AuthorizeAsync(item, board,
            [Permissions.FilesWrite], Yes, default));
        var active = (await host.AuthorizeAsync(item, board, pkg.Manifest.Permissions, Yes, default))!;
        returning = false;
        var result = await host.RunAsync(active, command, (review, ct) =>
        {
            True(returning && review.Author == session.Identity && review.After.Contains(found.ToString("D")));
            return Task.FromResult(true);
        }, NoFile, default);
        True(result.Posts.Single().Id == found);
        True((await host.ReopenReferencesAsync(active, default)).Single().Id == found);
        foreach (var forbidden in new byte[][] {
            [3], [4, 65], [5], [7], [8], [6, 1], [2, 1, 0, .. Guid.NewGuid().ToByteArray(true)]
        })
        {
            action = forbidden;
            await ThrowsAsync<UnauthorizedAccessException>(() =>
                host.RunAsync(active, command with { MyPost = found }, Yes, NoFile, default));
        }
        var upgrade = Packages.Fixture(publisher, "1.0.1", "\"posts.mine.write\",\"files.write\"");
        failedTrial = true;
        await ThrowsAsync<InvalidDataException>(() => host.InstallAsync(upgrade, Yes, default));
        True(host.Inventory().Items.Single() is { Access: null, Version: "1.0.0" });
        await ThrowsAsync<UnauthorizedAccessException>(() => host.ReopenReferencesAsync(active, default));
        failedTrial = false;
        var updated = (await host.InstallAsync(upgrade, Yes, default))!;
        var writer = (await host.AuthorizeAsync(updated, board, [Permissions.MineWrite, Permissions.FilesWrite], Yes, default))!;
        var targeted = command with { MyPost = found };
        const string replacement = "本人已确认插件建议";
        action = [4, .. System.Text.Encoding.UTF8.GetBytes(replacement)];
        bool checkedBefore = false;
        Task<bool> CheckDiff(Review review, CancellationToken ct)
        {
            True(review.Before.Contains("自习室") && review.After.Contains(replacement));
            checkedBefore = true;
            return Task.FromResult(true);
        }
        await host.RunAsync(writer, targeted, (_, _) => Task.FromResult(false), NoFile, default);
        True((await session.Primary.UseAsync((api, ct) => api.MyPostAsync(found, ct), default)).Body != replacement);
        await host.RunAsync(writer, targeted, CheckDiff, NoFile, default);
        True(checkedBefore && (await session.Primary.UseAsync((api, ct) => api.MyPostAsync(found, ct), default)).Body == replacement);
        action = [5];
        string path = Path.Combine(folder, "plugin-selected.txt");
        await File.WriteAllTextAsync(path, "只由宿主处理");
        await host.RunAsync(writer, command, Yes, ct => Task.FromResult<string?>(path), default);
        True((await session.Primary.UseAsync((api, ct) => api.FilesAsync(cancellationToken: ct), default))
            .Items.Any(file => file.Name == "plugin-selected.txt"));
        True(await host.UninstallAsync(writer, true, default));
        using var again = new PluginHost(session);
        True(again.Inventory().Items.Length == 0);
    }
}
