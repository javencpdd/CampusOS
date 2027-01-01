using CampusOS.Client.Vault;
using CampusOS.Personal;

namespace CampusOS.Client.Forum;

public sealed record Disconnection(bool Revoked, Uri AccountSecurity);

public sealed class ForumSession : IDisposable
{
    private readonly PersonalSite _site;
    private readonly DeviceClient _device;
    private readonly CancellationTokenSource _lifetime;
    private int _closed;

    public SavedAccount Account { get; }
    public SessionIdentity Identity => Account.Identity;
    public ForumGrant Primary { get; }
    public ProfileStore Vault { get; }
    public CancellationToken Lifetime { get; }
    public Uri SecurityPage => _site.AccountSecurity;

    internal ForumSession(SavedAccount saved, ProfileStore vault, PersonalSite site, DeviceClient device,
        ForumGrant primary, CancellationTokenSource lifetime)
    {
        Account = saved;
        Vault = vault;
        _site = site;
        _device = device;
        Primary = primary;
        _lifetime = lifetime;
        Lifetime = lifetime.Token;
    }

    public ForumGrant Limited(Guid id, Authorization permission)
    {
        Lifetime.ThrowIfCancellationRequested();
        if (id == Primary.Id || !Permissions.Within(permission, Primary.Scope)) throw new UnauthorizedAccessException();
        return new ForumGrant(_site, _device, permission, id, Identity, Lifetime);
    }

    public async Task RevokeAsync(Guid grant, CancellationToken ct)
    {
        if (grant == Primary.Id || grant == Guid.Empty) throw new ArgumentException(nameof(grant));
        using var linked = CancellationTokenSource.CreateLinkedTokenSource(ct, Lifetime);
        await _device.RevokeGrantAsync(grant, linked.Token).ConfigureAwait(false);
    }

    public async Task<Disconnection> DisconnectAsync(bool eraseDrafts, CancellationToken ct)
    {
        ObjectDisposedException.ThrowIf(Interlocked.Exchange(ref _closed, 1) != 0, this);
        var target = SecurityPage;
        _lifetime.Cancel();
        Primary.Dispose();
        bool revoked = false;
        try
        {
            using var timeout = CancellationTokenSource.CreateLinkedTokenSource(ct);
            timeout.CancelAfter(TimeSpan.FromSeconds(12));
            await _device.DisconnectAsync(timeout.Token).ConfigureAwait(false);
            revoked = true;
        }
        catch (Exception e) when (e is PersonalApiException or OperationCanceledException) { }
        finally
        {
            Close();
            AccountStorage.Erase(Vault, Account, eraseDrafts);
        }
        return new Disconnection(revoked, target);
    }

    // Switching accounts or locking the client does not unbind the device.
    public void Dispose()
    {
        if (Interlocked.Exchange(ref _closed, 1) != 0) return;
        _lifetime.Cancel();
        Primary.Dispose();
        Close();
    }

    private void Close()
    {
        _device.Dispose();
        _site.Dispose();
        _lifetime.Dispose();
    }
}
