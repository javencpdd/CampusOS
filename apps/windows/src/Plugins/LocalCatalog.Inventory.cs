using System.Security.Cryptography;
using System.Text.Json;
using CampusOS.Client.Vault;

namespace CampusOS.Client.Plugins;

internal sealed record CatalogEntries<T>(T[] Readable, int Unreadable)
{
    internal T[] RequireComplete() => Unreadable == 0 ? Readable :
        throw new InvalidDataException("Some local plugin records could not be verified.");
}

public sealed partial class LocalCatalog
{
    // Partial lists are only for showing the damage, using existing verified
    // records and reducing access. Never infer an available ID or unused grant
    // from such a list.
    internal static bool RecordFailure(Exception error) => error is CryptographicException or JsonException
        or InvalidDataException or ArgumentException or IOException or UnauthorizedAccessException;

    private CatalogEntries<T> ReadEntries<T>(Slot slot, Func<Guid, T> read)
    {
        List<T> valid = [];
        int failed = 0;
        foreach (var id in vault.List(slot))
        {
            try { valid.Add(read(id)); }
            catch (Exception e) when (RecordFailure(e)) { failed++; }
        }
        return new CatalogEntries<T>(valid.ToArray(), failed);
    }

    internal CatalogEntries<Installation> Registrations() => ReadEntries(Slot.PluginRegistration, Current);

    private PendingRevocation[] ActiveOwners() =>
        ReadEntries(Slot.PluginRegistration, id =>
        {
            var item = vault.Load<Installation>(Slot.PluginRegistration, id) ?? throw new InvalidDataException();
            return item.Access is { } grant ? new PendingRevocation(grant.Id, id, grant.Device) : null;
        }).Readable.OfType<PendingRevocation>().ToArray();

    internal CatalogEntries<PendingRevocation> Revocations()
    {
        PendingRevocation[]? owners = null;
        return ReadEntries(Slot.Revocation, id =>
        {
            var marker = vault.Load<PendingRevocation>(Slot.Revocation, id);
            if (marker == null || marker.Id != id || marker.Instance == Guid.Empty || marker.Device == Guid.Empty)
                throw new InvalidDataException();
            // A retired package may no longer exist. If a live grant still
            // references this denial, the device AND instance must match.
            owners ??= ActiveOwners();
            if (owners.Any(o => o.Id == id && o != marker)) throw new InvalidDataException();
            return marker;
        });
    }

    private void VerifyAcknowledgement(PendingRevocation pending)
    {
        if (vault.Load<PendingRevocation>(Slot.Revocation, pending.Id) != pending ||
            ActiveOwners().Any(o => o.Id == pending.Id && o != pending)) throw new InvalidDataException();
    }

    internal Installation[] ForChanges()
    {
        var items = Registrations().RequireComplete();
        Revocations().RequireComplete();
        return items;
    }

    internal IEnumerable<PendingRevocation> Pending(Guid? device = null) =>
        Revocations().RequireComplete().Where(marker => device == null || marker.Device == device);

    public void DeviceRemoved(Guid device, bool revoked)
    {
        if (device == Guid.Empty) throw new ArgumentException(nameof(device));
        var registrations = Registrations();
        bool incomplete = registrations.Unreadable != 0;
        foreach (var item in registrations.Readable.Where(i => i.Access?.Device == device))
        {
            try
            {
                if (revoked) Retire(item);
                else Disable(item);
            }
            catch (Exception e) when (RecordFailure(e)) { incomplete = true; }
        }
        if (revoked)
        {
            var markers = Revocations();
            incomplete |= markers.Unreadable != 0;
            foreach (var pending in markers.Readable.Where(m => m.Device == device))
            {
                try { Acknowledge(pending); }
                catch (Exception e) when (RecordFailure(e)) { incomplete = true; }
            }
        }
        if (incomplete) throw new InvalidDataException("Local plugin cleanup incomplete.");
    }
}
