using CampusOS.Client.Forum;
using CampusOS.Client.Forum.Editing;
using CampusOS.Client.Plugins;
using CampusOS.PluginPackages;

namespace CampusOS.Client.Broker;

public sealed partial class PluginHost
{
    public Task<PluginResult> RunAsync(Installation item, Gesture intent, Confirm confirm,
        Func<CancellationToken, Task<string?>> chooseFile, CancellationToken ct) => ExclusiveAsync(false, async token =>
    {
        var execute = RequireWorker();
        var package = _catalog.Open(item, Development);
        if (!package.Manifest.Commands.Any(c => c.Id == intent.Command) || intent.Tag.Length > 24 ||
            intent.Keyword.Length > 128 || intent.Tag.Any(char.IsControl) || intent.Keyword.Any(char.IsControl))
            throw new ArgumentException("Invalid command or search terms.");
        var grant = Access(item, package);
        if (grant != null) await grant.UseAsync((_, _) => Task.FromResult(true), token);
        var invocation = new Invocation(_session, _catalog, item, grant, intent);
        var metrics = await execute(package.Module, GuestProtocol.Start(intent), invocation.RequestAsync, token);
        token.ThrowIfCancellationRequested();
        return await invocation.CompleteAsync(metrics, confirm, chooseFile, token);
    }, ct);

    public Task<VisiblePost[]> ReopenReferencesAsync(Installation item, CancellationToken ct) => ExclusiveAsync(false, async token =>
    {
        var package = _catalog.Open(item, Development);
        var grant = Access(item, package);
        var invocation = new Invocation(_session, _catalog, item, grant, new Gesture("", "", "", null));
        return await invocation.ReopenAsync(token);
    }, ct);

    private ForumGrant? Access(Installation item, Package package)
    {
        var approval = _catalog.Require(item);
        string[] allowed = approval.Allowed.Split(' ');
        if (approval.Device != _session.Identity.Device || approval.Parent != _session.Primary.Id ||
            allowed.Except(package.Manifest.Permissions).Any()) throw new UnauthorizedAccessException();
        var scope = GrantPolicy.Restrict(_session.Primary, approval.Board, allowed);
        return scope == null ? null : Lease(approval, scope);
    }
}
