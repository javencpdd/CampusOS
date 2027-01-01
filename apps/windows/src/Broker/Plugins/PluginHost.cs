using CampusOS.Client.Forum;
using CampusOS.Client.Forum.Editing;
using CampusOS.Client.Plugins;
using CampusOS.PluginPackages;
using CampusOS.Client.Protocol;
using CampusOS.Personal;

namespace CampusOS.Client.Broker;

internal delegate Task<WorkerMetrics> ExecuteGuest(ReadOnlyMemory<byte> module, ReadOnlyMemory<byte> command,
    Func<byte[], CancellationToken, Task<byte[]?>> onRequest, CancellationToken token);

public sealed record PluginInventory(Installation[] Items, int UnreadableInstallations,
    int UnreadableRevocations, int Here, int Other)
{
    public bool Complete => UnreadableInstallations == 0 && UnreadableRevocations == 0;
}

public sealed partial class PluginHost : IDisposable
{
    private readonly ForumSession _session;
    private readonly LocalCatalog _catalog;
    private readonly CancellationTokenSource _lifetime;
    private readonly SemaphoreSlim _serial = new(1, 1);
    private CancellationTokenSource? _running;
    private ExecuteGuest? _execute;
    private bool _development;
    private readonly Dictionary<Approval, ForumGrant> _leases = [];

    public PluginHost(ForumSession session)
    {
        _session = session;
        _catalog = new LocalCatalog(session.Vault);
        _lifetime = CancellationTokenSource.CreateLinkedTokenSource(session.Lifetime);
    }

    public bool Development
    {
        get => _development;
        set { if (!value) Stop(); _development = value; }
    }

    public void Enable(PluginExecutor executor) => _execute = executor.RunAsync;

    public void BlockExecution()
    {
        _execute = null;
        Stop();
    }

    internal void UseTestWorker(ExecuteGuest runner) => _execute = runner;
    public PluginInventory Inventory()
    {
        var installs = _catalog.Registrations();
        var markers = _catalog.Revocations();
        int here = markers.Readable.Count(m => m.Device == _session.Identity.Device);
        return new PluginInventory(installs.Readable.OrderBy(i => i.Id, StringComparer.Ordinal).ToArray(),
            installs.Unreadable, markers.Unreadable, here, markers.Readable.Length - here);
    }
    public Manifest Describe(Installation item) => _catalog.Open(item, Development).Manifest;

    public void Stop()
    {
        lock (_serial) _running?.Cancel();
    }

    public void Dispose()
    {
        Stop();
        _lifetime.Cancel();
        lock (_leases)
        {
            foreach (var lease in _leases.Values) lease.Dispose();
            _leases.Clear();
        }
        _lifetime.Dispose();
        _execute = null;
    }

    public Task<Installation?> InstallAsync(Package package, Confirm confirm, CancellationToken ct) =>
        ExclusiveAsync<Installation?>(true, async token =>
        {
            var execute = RequireWorker();
            if (package.Fingerprint == null && !Development) throw new UnauthorizedAccessException();
            var inspected = _catalog.Inspect(package);
            var manifest = package.Manifest;
            string publisher = package.Fingerprint ?? "未签名 · 仅限本机开发模式";
            var review = new Review(_session.Identity, inspected.Replaces == null ? "安装本地插件" : "停用旧授权并升级",
                $"{manifest.Id}   ·   {manifest.Version}", "",
                $"发布者公钥指纹\n{publisher}\n\n包摘要\n{package.Digest}\n\n" +
                $"新增声明\n{string.Join("、", inspected.Added.Select(CapabilityName))}\n\n" +
                "请通过独立渠道核对完整指纹。安装后仍需单独选择权限。升级失败将保留旧包并保持停用。");
            if (!await confirm(review, token)) return null;
            token.ThrowIfCancellationRequested();
            if (inspected.Replaces is { } previous)
            {
                await DisableCore(previous, token);
                if (_catalog.Pending(_session.Identity.Device).Any(p => p.Instance == previous.Instance))
                    throw new InvalidOperationException("Pending server revocation.");
            }

            // The trial has no user data, site authorization or storage.
            int answers = 0;
            await execute(package.Module, new byte[] { 0xfe }, (response, _) =>
            {
                if (++answers != 1 || !response.AsSpan().SequenceEqual(new byte[] { 0 })) throw new InvalidDataException();
                return Task.FromResult<byte[]?>(null);
            }, token);
            token.ThrowIfCancellationRequested();
            if (answers != 1 || (package.Fingerprint == null && !Development)) throw new InvalidDataException();
            return _catalog.Commit(inspected);
        }, ct);

    public static string CapabilityName(string scope) => scope == Manifest.Storage ?
        "私有收藏（仅站内引用）" : scope switch
        {
            Permissions.FilesWrite => "建议上传用户选定的独立原件",
            Permissions.MineWrite => "建议修改指定的本人帖子",
            _ => Permissions.Label(scope)
        };

    public Task<Installation?> AuthorizeAsync(Installation item, Guid board, string[] permissions, Confirm confirm,
        CancellationToken ct)
    {
        var selected = permissions.Distinct(StringComparer.Ordinal).Order(StringComparer.Ordinal).ToArray();
        return ExclusiveAsync<Installation?>(true, async token =>
        {
            RequireWorker();
            _catalog.ForChanges();
            var package = _catalog.Open(item, Development);
            if (selected.Length == 0 || selected.Except(package.Manifest.Permissions).Any())
                throw new UnauthorizedAccessException();
            var scope = GrantPolicy.Restrict(_session.Primary, board, selected);
            string previous = item.Access == null ? "" :
                string.Join("\n", item.Access.Allowed.Split(' ').Select(CapabilityName));
            string changed = string.Join("\n", selected.Except(item.Access?.Allowed.Split(' ') ?? []).Select(CapabilityName));
            var preview = new Review(_session.Identity, "核对本地插件授权",
                $"{item.Id}  ·  {item.Version}  ·  {item.Digest}", "",
                (board != Guid.Empty ? $"仅版块 {board:D}\n\n" : "") +
                $"本次授权\n{string.Join("\n", selected.Select(CapabilityName))}\n\n" +
                (previous != "" ? $"新增权限\n{(changed == "" ? "无" : changed)}\n\n" : "") +
                (item.Access != null && item.Access.Device != _session.Identity.Device ?
                    $"旧授权属于设备 {item.Access.Device:D}。如有站点权限，请切回原设备完成撤销。\n\n" : "") +
                "旧授权及其私有状态将封存。写入时仍需逐次确认。");
            if (!await confirm(preview, token)) return null;
            await DisableCore(item, token);
            token.ThrowIfCancellationRequested();
            if (_catalog.Pending(_session.Identity.Device).Any(p => p.Instance == item.Instance))
                throw new InvalidOperationException("Pending server revocation.");
            // Validate the requested scope against the live service before exposing it.
            var pending = _catalog.PrepareApproval(item, _session.Identity.Device, _session.Primary.Id, board, selected, Development);
            try
            {
                if (scope != null)
                {
                    var grant = Lease(pending.Access!, scope);
                    await grant.UseAsync((_, _) => Task.FromResult(true), token);
                }
                token.ThrowIfCancellationRequested();
                return _catalog.Activate(pending);
            }
            catch
            {
                Release(pending);
                throw;
            }
        }, ct);
    }

    public Task<bool> DisableAsync(Installation item, CancellationToken ct) =>
        ExclusiveAsync(true, token => DisableCore(item, token), ct);

    public Task<bool> UninstallAsync(Installation item, bool clearState, CancellationToken ct) =>
        ExclusiveAsync(true, async token =>
        {
            bool revoked = await DisableCore(item, token);
            _catalog.Uninstall(item, clearState);
            return revoked;
        }, ct);

    public Task<int> RetryRevocationsAsync(CancellationToken ct) => ExclusiveAsync(false, async token =>
    {
        var device = _session.Identity.Device;
        foreach (var marker in _catalog.Revocations().Readable.Where(m => m.Device == device).Take(10))
        {
            token.ThrowIfCancellationRequested();
            try { if (!await Revoke(marker, token)) break; }
            catch (Exception e) when (LocalCatalog.RecordFailure(e))
            {
                // Keep the marker on a failed local acknowledgement. Other
                // independently verifiable grants can still be revoked.
            }
        }
        var remaining = _catalog.Revocations();
        return remaining.Unreadable + remaining.Readable.Count(m => m.Device == device);
    }, ct);

    private async Task<bool> DisableCore(Installation item, CancellationToken ct)
    {
        Release(item);
        var pending = _catalog.Disable(item);
        if (pending != null && !await Revoke(pending, ct)) return false;
        var markers = _catalog.Revocations();
        return markers.Unreadable == 0 && !markers.Readable.Any(p =>
            p.Device == _session.Identity.Device && p.Instance == item.Instance);
    }

    // Keep at most one short-lived client per immutable approval on this page.
    // Repeated commands still recheck the installation and live site access.
    private ForumGrant Lease(Approval approval, Authorization scope)
    {
        lock (_leases)
        {
            _lifetime.Token.ThrowIfCancellationRequested();
            if (!_leases.TryGetValue(approval, out var grant))
                _leases.Add(approval, grant = _session.Limited(approval.Id, scope));
            return grant;
        }
    }

    private void Release(Installation item)
    {
        lock (_leases)
            if (item.Access != null && _leases.Remove(item.Access, out var grant)) grant.Dispose();
    }

    private async Task<bool> Revoke(PendingRevocation pending, CancellationToken ct)
    {
        if (pending.Device != _session.Identity.Device) return false;
        try { await _session.RevokeAsync(pending.Id, ct); }
        catch (Exception e) when (e is PersonalApiException or OperationCanceledException or ObjectDisposedException)
        {
            return false;
        }
        _catalog.Acknowledge(pending);
        return true;
    }

    private ExecuteGuest RequireWorker() => _execute ??
        throw new InvalidOperationException("Isolation check required.");

    private async Task<T> ExclusiveAsync<T>(bool stopFirst, Func<CancellationToken, Task<T>> operation, CancellationToken ct)
    {
        if (stopFirst) Stop();
        using var linked = CancellationTokenSource.CreateLinkedTokenSource(ct, _lifetime.Token);
        await _serial.WaitAsync(linked.Token).ConfigureAwait(false);
        try
        {
            lock (_serial) _running = linked;
            linked.Token.ThrowIfCancellationRequested();
            return await operation(linked.Token).ConfigureAwait(false);
        }
        finally
        {
            lock (_serial) _running = null;
            _serial.Release();
        }
    }
}
