using System.Globalization;
using System.Runtime.CompilerServices;
using CampusOS.Client.Forum.Editing;
using CampusOS.Client.Vault;
using CampusOS.Personal;

[assembly: InternalsVisibleTo("CampusOS.Checks")]
[assembly: InternalsVisibleTo("CampusOS.WindowChecks")]
[assembly: InternalsVisibleTo("CampusOS.Isolation")]

namespace CampusOS.Client.Forum;

public sealed record AccountList(SavedAccount[] Connected, DraftFolder[] Offline, int Unreadable);

public sealed class Accounts
{
    private readonly Func<Uri, PersonalSite> _site;
    private readonly Func<ProfileId, ProfileStore> _open;
    private readonly Func<IReadOnlyList<ProfileStore>> _profiles;

    public Accounts() : this(uri => new PersonalSite(uri), ProfileStore.Open, ProfileStore.Profiles) { }

    internal Accounts(Func<Uri, PersonalSite> site, Func<ProfileId, ProfileStore> open,
        Func<IReadOnlyList<ProfileStore>> profiles)
    {
        _site = site;
        _open = open;
        _profiles = profiles;
    }

    public IReadOnlyList<SavedAccount> Known() => Known(out _);

    public IReadOnlyList<SavedAccount> Known(out int unreadable)
    {
        var list = LocalAccounts();
        unreadable = list.Unreadable;
        return list.Connected;
    }

    public AccountList LocalAccounts()
    {
        int unreadable = 0;
        var offline = new List<DraftFolder>();
        var accounts = new List<SavedAccount>();
        foreach (var vault in _profiles())
        {
            var keys = vault.List(Slot.Connection);
            if (keys.Count == 0)
            {
                try
                {
                    if (new LocalDrafts(vault).Disconnected() is { } folder) offline.Add(folder);
                }
                catch (Exception e) when (AccountStorage.Unreadable(e) || e is IOException or UnauthorizedAccessException)
                {
                    unreadable++;
                }
                continue;
            }
            foreach (var id in keys)
            {
                try
                {
                    if (AccountStorage.Read(vault, id) is { } saved) accounts.Add(saved);
                }
                catch (Exception e) when (AccountStorage.Unreadable(e)) { unreadable++; }
            }
        }
        return new AccountList(accounts.OrderBy(item => item.Display, StringComparer.Ordinal).ToArray(),
            offline.OrderBy(item => item.Display, StringComparer.Ordinal).ToArray(), unreadable);
    }

    public Task<ForumSession?> ImportAsync(Uri origin, string alias, string deviceKey,
        Func<DevicePreview, CancellationToken, Task<bool>> confirm, CancellationToken ct)
    {
        ArgumentNullException.ThrowIfNull(confirm);
        alias = alias.Trim();
        if (alias.Length is 0 or > 60 || alias.Any(c => char.GetUnicodeCategory(c) is
                UnicodeCategory.Control or UnicodeCategory.Format or UnicodeCategory.LineSeparator or UnicodeCategory.ParagraphSeparator)
            || alias.Contains("cosd1_", StringComparison.OrdinalIgnoreCase) || alias.Contains("cosa1_", StringComparison.OrdinalIgnoreCase))
            throw new ArgumentException(nameof(alias));
        return ConnectAsync(origin, alias, deviceKey.Trim(), null, confirm, ct);
    }

    public async Task<ForumSession> ReopenAsync(SavedAccount saved, CancellationToken ct)
    {
        var store = _open(AccountStorage.Profile(saved.Identity));
        string key = AccountStorage.Key(store, saved);
        return await ConnectAsync(saved.Identity.Origin, saved.Alias, key, saved, null, ct).ConfigureAwait(false)
            ?? throw new InvalidOperationException();
    }

    public ProfileStore OpenDrafts(SavedAccount saved)
    {
        var store = _open(AccountStorage.Profile(saved.Identity));
        AccountStorage.Require(store, saved);
        return store;
    }

    public ProfileStore ForgetLocal(SavedAccount saved, bool eraseDrafts)
    {
        var store = _open(AccountStorage.Profile(saved.Identity));
        AccountStorage.Erase(store, saved, eraseDrafts);
        return store;
    }

    private async Task<ForumSession?> ConnectAsync(Uri origin, string alias, string key, SavedAccount? expected,
        Func<DevicePreview, CancellationToken, Task<bool>>? confirm, CancellationToken ct)
    {
        ct.ThrowIfCancellationRequested();
        var site = _site(origin);
        DeviceClient? device = null;
        ForumGrant? access = null;
        var lifetime = new CancellationTokenSource();
        bool connected = false;
        try
        {
            device = site.Device(key);
            var ceiling = await device.DescribeAsync(ct).ConfigureAwait(false);
            if (expected == null)
            {
                ArgumentNullException.ThrowIfNull(confirm);
                ct.ThrowIfCancellationRequested();
                var review = new DevicePreview(site.Origin, alias, DeviceAccess.Describe(ceiling));
                if (!await confirm(review, ct).ConfigureAwait(false)) return null;
                ct.ThrowIfCancellationRequested();
            }
            access = new ForumGrant(site, device, ceiling, expected?.GrantId ?? Guid.NewGuid(), expected?.Identity, lifetime.Token);
            await access.ConnectAsync(ct).ConfigureAwait(false);
            var identity = access.Identity;
            var vault = _open(AccountStorage.Profile(identity));
            ct.ThrowIfCancellationRequested();
            var saved = expected ?? AccountStorage.Save(vault, alias, identity, access.Id, key, ct);
            if (expected != null) AccountStorage.Require(vault, expected);
            var session = new ForumSession(saved, vault, site, device, access, lifetime);
            connected = true;
            return session;
        }
        finally
        {
            if (!connected)
            {
                lifetime.Cancel();
                lifetime.Dispose();
                access?.Dispose();
                device?.Dispose();
                site.Dispose();
            }
        }
    }
}
