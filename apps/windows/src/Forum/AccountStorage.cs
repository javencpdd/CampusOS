using System.Security.Cryptography;
using System.Text.Json;
using System.Text.Json.Serialization;
using CampusOS.Client.Forum.Editing;
using CampusOS.Client.Vault;

namespace CampusOS.Client.Forum;

public sealed record SavedAccount(string Alias, SessionIdentity Identity, Guid GrantId)
{
    // Older profiles stored the key under the device ID. New imports never
    // overwrite a live credential while the connection is still pointing at it.
    public Guid? KeyRevision { get; init; }
    internal Guid KeySlot => KeyRevision ?? Identity.Device;
    [JsonIgnore]
    public string Display => $"{Alias}  ·  {Identity.Origin.Authority}  ·  {Identity.Account.ToString("N")[..8]}" +
        $"  ·  设备 ···{Identity.Device.ToString("N")[^6..]}";
}

internal static class AccountStorage
{
    private sealed class Secret
    {
        public required SavedAccount Owner { get; init; }
        public required string Value { get; init; }
    }

    internal static ProfileId Profile(SessionIdentity id) => new(id.Origin, id.Site, id.Account);

    internal static SavedAccount? Read(ProfileStore store, Guid id)
    {
        var saved = store.Load<SavedAccount>(Slot.Connection, id);
        if (saved == null) return null;
        if (saved.Identity.Device != id || saved.GrantId == Guid.Empty || saved.KeyRevision == Guid.Empty ||
            saved.Alias.Length is 0 or > 60 || saved.Alias.Any(char.IsControl) || Profile(saved.Identity) != store.Profile)
            throw new InvalidDataException();
        return saved;
    }

    internal static bool Unreadable(Exception error) =>
        error is InvalidDataException or CryptographicException or JsonException or ArgumentException or UriFormatException;

    internal static void Require(ProfileStore store, SavedAccount saved)
    {
        if (Read(store, saved.Identity.Device) != saved) throw new InvalidDataException();
    }

    internal static string Key(ProfileStore store, SavedAccount saved)
    {
        Require(store, saved);
        if (saved.KeyRevision == null)
            return store.Load<string>(Slot.Device, saved.KeySlot) ?? throw new InvalidDataException();
        var secret = store.Load<Secret>(Slot.Device, saved.KeySlot);
        if (secret == null || secret.Owner != saved) throw new InvalidDataException();
        return secret.Value;
    }

    internal static SavedAccount Save(ProfileStore store, string alias, SessionIdentity identity, Guid grant, string key,
        CancellationToken ct)
    {
        if (Profile(identity) != store.Profile) throw new InvalidDataException();
        var previous = Read(store, identity.Device);
        var next = new SavedAccount(alias, identity, grant) { KeyRevision = Guid.NewGuid() };
        ct.ThrowIfCancellationRequested();
        store.Save(Slot.Device, next.KeySlot, new Secret { Owner = next, Value = key });
        try
        {
            ct.ThrowIfCancellationRequested();
            store.Save(Slot.Connection, identity.Device, next);
        }
        catch
        {
            store.Erase(Slot.Device, next.KeySlot);
            throw;
        }
        if (previous != null) store.Erase(Slot.Device, previous.KeySlot);
        return next;
    }

    internal static void Erase(ProfileStore store, SavedAccount saved, bool eraseDrafts)
    {
        Require(store, saved);
        store.Erase(Slot.Device, saved.KeySlot);
        store.Erase(Slot.Connection, saved.Identity.Device);
        new LocalDrafts(store).OnDisconnect(saved.Identity, eraseDrafts);
    }
}
