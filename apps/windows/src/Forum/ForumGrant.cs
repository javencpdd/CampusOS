using CampusOS.Personal;

namespace CampusOS.Client.Forum;

public sealed class ForumGrant : IDisposable
{
    private readonly PersonalSite _site;
    private readonly DeviceClient _device;
    private readonly Authorization _scope;
    private readonly SemaphoreSlim _gate = new(1, 1);
    private readonly CancellationTokenSource _stop;
    private readonly CancellationToken _lifetime;
    private BoundClient? _current;
    private SessionIdentity? _expected;
    private int _closed;
    private sealed record BoundClient(AccessClient Client, SessionInfo Info);

    public Guid Id { get; }
    public Authorization Scope => Permissions.Copy(_scope);
    public bool Can(string scope) => _scope.Scopes.Contains(scope);
    public SessionIdentity Identity => _expected ?? throw new InvalidOperationException("Session check required.");

    internal ForumGrant(PersonalSite site, DeviceClient device, Authorization scope, Guid id,
        SessionIdentity? expected, CancellationToken lifetime)
    {
        if (id == Guid.Empty) throw new ArgumentException(nameof(id));
        Permissions.Validate(scope);
        _scope = Permissions.Copy(scope);
        _site = site;
        _device = device;
        Id = id;
        _expected = expected;
        _stop = CancellationTokenSource.CreateLinkedTokenSource(lifetime);
        _lifetime = _stop.Token;
    }

    internal Task ConnectAsync(CancellationToken ct) => UseAsync((_, _) => Task.FromResult(true), ct);

    // No automatic retries. A 401 or an expired local lease requires a new
    // session check before the next explicit operation.
    public async Task<T> UseAsync<T>(Func<AccessClient, CancellationToken, Task<T>> action, CancellationToken ct)
    {
        using var call = CancellationTokenSource.CreateLinkedTokenSource(_lifetime, ct);
        await _gate.WaitAsync(call.Token).ConfigureAwait(false);
        try
        {
            call.Token.ThrowIfCancellationRequested();
            var current = _current;
            if (current == null || current.Info.ExpiresAt <= DateTimeOffset.UtcNow.AddSeconds(20))
            {
                current = await RenewAsync(call.Token).ConfigureAwait(false);
                Interlocked.Exchange(ref _current, current)?.Client.Dispose();
                if (_lifetime.IsCancellationRequested) Clear();
            }
            call.Token.ThrowIfCancellationRequested();
            var result = await action(current.Client, call.Token).ConfigureAwait(false);
            call.Token.ThrowIfCancellationRequested();
            return result;
        }
        catch (PersonalApiException e) when (e.Status == 401)
        {
            Clear();
            throw;
        }
        finally { _gate.Release(); }
    }

    private async Task<BoundClient> RenewAsync(CancellationToken token)
    {
        var lease = await _device.ExchangeAsync(new TokenRequest
        {
            CommandId = Guid.NewGuid(), GrantId = Id, Scopes = _scope.Scopes, Resources = _scope.Resources
        }, token).ConfigureAwait(false);
        var client = _site.Access(lease.AccessToken);
        try
        {
            var info = await client.SessionAsync(token).ConfigureAwait(false);
            var identity = new SessionIdentity(_site.Origin, info.SiteId, info.AccountId, info.DeviceId);
            var active = new Authorization { Scopes = info.Scopes, Resources = info.Resources };
            if (info.ExpiresAt != lease.ExpiresAt || info.ExpiresAt <= DateTimeOffset.UtcNow ||
                info.SiteId == Guid.Empty || info.AccountId == Guid.Empty || info.DeviceId == Guid.Empty ||
                info.GrantId != Id || _expected != null && identity != _expected ||
                !Permissions.Within(active, _scope) || !Permissions.Within(_scope, active))
                throw new InvalidDataException("The site did not confirm the requested identity or permissions.");
            _expected = identity;
            return new BoundClient(client, info);
        }
        catch
        {
            client.Dispose();
            throw;
        }
    }

    private void Clear() => Interlocked.Exchange(ref _current, null)?.Client.Dispose();

    public void Dispose()
    {
        if (Interlocked.Exchange(ref _closed, 1) != 0) return;
        _stop.Cancel();
        Clear();
        _stop.Dispose();
    }
}

public sealed record SessionIdentity(Uri Origin, Guid Site, Guid Account, Guid Device);
