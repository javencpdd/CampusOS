using CampusOS.Client.Broker;
using CampusOS.Client.Forum;
using CampusOS.Client.Forum.Editing;
using CampusOS.Client.Plugins;
using CampusOS.PluginPackages;
using CampusOS.Client.Vault;

internal static class PluginFlow
{
    private static void Check(bool valid, [System.Runtime.CompilerServices.CallerLineNumber] int line = 0)
    {
        if (!valid) throw new InvalidDataException($"Signed plugin scenario failed at line {line}");
    }

    private static async Task Denied(Func<Task> action)
    {
        try { await action(); }
        catch (UnauthorizedAccessException) { return; }
        throw new InvalidDataException("Command succeeded without a live approval");
    }

    internal static async Task<(string Digest, int Reviews, ulong PeakCommit)> Verify(
        Accounts accounts, string file, Action<PluginHost> enable, CancellationToken ct)
    {
        var package = await Package.ReadFileAsync(file, false, ct);
        Check(package.Manifest.Id == "campusos.tag-digest" && package.Fingerprint != null);
        using var session = await SiteSession.Connect(accounts, ct);
        var board = session.Primary.Scope.Resources.Boards.Ids.Single();
        using var host = new PluginHost(session);
        enable(host);
        Check(!host.Development && host.Inventory() is { Complete: true, Items.Length: 0 });

        int reviews = 0;
        Confirm Decide(string step, bool approve) => (review, cancel) =>
        {
            cancel.ThrowIfCancellationRequested();
            Check(review.Author == session.Identity && review.Action.Contains(step));
            if (step == "安装") Check(review.After.Contains(package.Fingerprint!) && review.After.Contains(package.Digest));
            if (step == "授权") Check(review.After.Contains(board.ToString("D")));
            if (step == "收藏") Check(review.After.Contains("周末安排") && !review.After.Contains("开放自习室"));
            reviews++;
            return Task.FromResult(approve);
        };
        Task<PluginResult> Run(Installation item, bool save) => host.RunAsync(item,
            new Gesture("collect", "校园", "自习室", null), Decide("收藏", save),
            _ => throw new InvalidDataException("Unexpected file request"), ct);

        Check(await host.InstallAsync(package, Decide("安装", false), ct) == null);
        Check(host.Inventory().Items.Length == 0);
        var installed = (await host.InstallAsync(package, Decide("安装", true), ct))!;
        Check(installed.Access == null && installed.Publisher == package.Fingerprint);
        await Denied(() => Run(installed, false));
        var scopes = package.Manifest.Permissions;
        Check(await host.AuthorizeAsync(installed, board, scopes, Decide("授权", false), ct) == null);
        await Denied(() => Run(installed, false));
        var active = (await host.AuthorizeAsync(installed, board, scopes, Decide("授权", true), ct))!;
        Check(active.Access != null && active.Access.Id != session.Primary.Id && active.Access.Parent == session.Primary.Id);

        Check((await Run(active, false)).Posts.Length == 0);
        Check((await host.ReopenReferencesAsync(active, ct)).Length == 0);
        var result = await Run(active, true);
        Check(result.Posts is [{ Title: "周末安排" }] && result.Metrics.Rounds == 1 && reviews == 6);
        Check((await host.ReopenReferencesAsync(active, ct)).SequenceEqual(result.Posts));
        // The fixture now hides the only post. No stale title may survive.
        Check((await host.ReopenReferencesAsync(active, ct)).Length == 0);
        Check(await host.DisableAsync(active, ct));
        await Denied(() => Run(active, true));
        await Denied(() => host.ReopenReferencesAsync(active, ct));
        var disabled = host.Inventory();
        Check(disabled is { Complete: true, Items: [{ Access: null }], Here: 0, Other: 0 });
        Check(await host.UninstallAsync(disabled.Items[0], true, ct));
        Check(host.Inventory().Items.Length == 0 && reviews == 6);
        Check((await session.DisconnectAsync(false, ct)).Revoked);
        Check(session.Vault.List(Slot.Device).Count == 0 && session.Vault.List(Slot.Revocation).Count == 0);
        return (package.Digest, reviews, result.Metrics.PeakCommitBytes);
    }
}
