using System.Security.Cryptography;
using CampusOS.Client.Broker;
using CampusOS.Client.Forum;
using CampusOS.Client.Plugins;
using CampusOS.PluginPackages;
using CampusOS.Client.Vault;
using CampusOS.Personal;

internal static partial class PluginScenarios
{
    internal static async Task DevicesAsync(ForumSession first, Func<Task<ForumSession>> importOther, TestArea area)
    {
        using var second = await importOther();
        True(first.Vault.Profile == second.Vault.Profile && first.Identity.Device != second.Identity.Device);
        Guid board = first.Primary.Scope.Resources.Boards.Ids.Single();
        using var publisher = ECDsa.Create(ECCurve.NamedCurves.nistP256);
        var pkg = Packages.Fixture(publisher);
        var permissions = pkg.Manifest.Permissions;
        static PluginHost Open(ForumSession session)
        {
            var host = new PluginHost(session);
            host.UseTestWorker(async (_, command, request, ct) =>
            {
                True(command.Span[0] == 0xfe);
                await request([0], ct);
                return new WorkerMetrics(0, 1);
            });
            return host;
        }

        using var a = Open(first);
        using var b = Open(second);
        var item = (await a.InstallAsync(pkg, Yes, default))!;
        area.FailNextWrite = Slot.PluginRegistration;
        await ThrowsAsync<IOException>(() => a.AuthorizeAsync(item, board, permissions, Yes, default));
        True(a.Inventory().Items.Single().Access == null && a.Inventory() is { Here: 1, Other: 0, Complete: true });
        True(b.Inventory() is { Here: 0, Other: 1, Complete: true } && await b.RetryRevocationsAsync(default) == 0);
        True(a.Inventory() is { Here: 1, Other: 0, Complete: true });
        await ThrowsAsync<InvalidOperationException>(() => a.AuthorizeAsync(item, board, permissions, Yes, default));
        True(await a.RetryRevocationsAsync(default) == 0 && b.Inventory() is { Here: 0, Other: 0, Complete: true });

        var original = (await a.AuthorizeAsync(item, board, permissions, Yes, default))!;
        await ThrowsAsync<UnauthorizedAccessException>(() => b.ReopenReferencesAsync(original, default));
        var changed = (await b.AuthorizeAsync(original, board, permissions, Yes, default))!;
        True(a.Inventory() is { Here: 1, Other: 0, Complete: true } && b.Inventory() is { Here: 0, Other: 1, Complete: true });
        // Partial management remains available without granting new access.
        var badItem = Guid.NewGuid();
        var badMarker = Guid.NewGuid();
        first.Vault.Save(Slot.PluginRegistration, badItem, new { broken = true });
        first.Vault.Save(Slot.Revocation, badMarker, new { broken = true });
        True(a.Inventory() is { Here: 1, Other: 0, UnreadableInstallations: 1, UnreadableRevocations: 1, Complete: false });
        True(b.Inventory().Items.Single().Access == changed.Access);
        await ThrowsAsync<InvalidDataException>(() => b.AuthorizeAsync(changed, board, permissions, Yes, default));
        await ThrowsAsync<InvalidDataException>(() => b.InstallAsync(Packages.Fixture(publisher, "1.0.1"), Yes, default));
        True(await a.RetryRevocationsAsync(default) == 1);
        True(a.Inventory() is { Here: 0, Other: 0, Complete: false });
        True(first.Vault.List(Slot.Revocation).Single() == badMarker);
        True(first.Vault.List(Slot.PluginRegistration).Contains(badItem));
        first.Vault.Erase(Slot.Revocation, badMarker);
        first.Vault.Erase(Slot.PluginRegistration, badItem);
        True(b.Inventory().Items.Single().Access == changed.Access && b.Inventory() is { Here: 0, Other: 0, Complete: true });
        var scope = GrantPolicy.Restrict(first.Primary, board, permissions)!;
        using var retired = first.Limited(original.Access!.Id, scope);
        await ThrowsAsync<PersonalApiException>(() => retired.ConnectAsync(default));
        await ThrowsAsync<UnauthorizedAccessException>(() => a.ReopenReferencesAsync(changed, default));

        // Re-importing the same device creates a new parent. The old grant
        // must not become usable simply because the device ID still matches.
        second.Dispose();
        using var reimported = await importOther();
        True(reimported.Identity == second.Identity && reimported.Primary.Id != second.Primary.Id &&
            reimported.Vault.List(Slot.Device).Count == 2);
        using var replacement = Open(reimported);
        await ThrowsAsync<UnauthorizedAccessException>(() => replacement.ReopenReferencesAsync(changed, default));
        True(await replacement.UninstallAsync(changed, true, default));
        True((await reimported.DisconnectAsync(false, default)).Revoked);
        True(first.Vault.List(Slot.Device).Single() == first.Account.KeyRevision);
    }
}
