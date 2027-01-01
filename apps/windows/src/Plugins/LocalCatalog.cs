using System.Runtime.CompilerServices;
using CampusOS.Client.Vault;
using CampusOS.PluginPackages;

[assembly: InternalsVisibleTo("CampusOS.Broker")]
[assembly: InternalsVisibleTo("CampusOS.Checks")]

namespace CampusOS.Client.Plugins;

public sealed record Approval(Guid Id, Guid Device, Guid Parent, Guid Board, string Allowed)
{
    public bool Has(string scope) => Allowed.Split(' ').Contains(scope);
}

public sealed record ArchivedState(Guid Grant, string Digest);
public sealed record Installation(Guid Instance, string Id, string Version, string? Publisher, string Digest,
    Approval? Access, ArchivedState[] Retired)
{
    public string Display => $"{Id}   ·   {Version}   ·   {(Access == null ? "未授权" : "已授权")}" +
        (Publisher == null ? "   ·   本地开发包" : "");
}

public sealed record Candidate(Package Package, Installation? Replaces, string[] Added);
internal sealed record PendingRevocation(Guid Id, Guid Instance, Guid Device);
internal sealed record Bookmarks(Guid Instance, string Digest, Guid Grant, Guid[] References);

// A single atomic installation record points to an immutable package. A
// revocation marker is durable before the old authorization can disappear.
public sealed partial class LocalCatalog(ProfileStore vault)
{
    public Installation Current(Guid instance)
    {
        var item = vault.Load<Installation>(Slot.PluginRegistration, instance) ?? throw new InvalidDataException();
        if (item.Instance != instance || !Manifest.ValidIdentity(item.Id, item.Version) ||
            !Hash(item.Digest) || item.Publisher != null && !Hash(item.Publisher) ||
            item.Retired.Any(r => r == null || r.Grant == Guid.Empty || !Hash(r.Digest)))
            throw new InvalidDataException();
        if (item.Access is { } access)
        {
            if (access.Id == Guid.Empty || access.Device == Guid.Empty || access.Parent == Guid.Empty ||
                !Manifest.ValidPermissions(access.Allowed.Split(' '))) throw new InvalidDataException();
            if (vault.Load<PendingRevocation>(Slot.Revocation, access.Id) is { } denial)
            {
                if (denial != new PendingRevocation(access.Id, instance, access.Device)) throw new InvalidDataException();
                item = Retire(item);
            }
        }
        return item;
    }

    private static bool Hash(string text) => text.Length == 64 && text.All(char.IsAsciiHexDigitLower);

    public Package Open(Installation item, bool development)
    {
        var current = Current(item.Instance);
        if (current.Digest != item.Digest || current.Id != item.Id || current.Publisher != item.Publisher)
            throw new InvalidOperationException("Package changed.");
        var bytes = vault.Load<byte[]>(Slot.PluginPackage, item.Instance, item.Digest) ?? throw new InvalidDataException();
        var package = Package.Read(bytes, development);
        if (package.Digest != item.Digest || package.Manifest.Id != item.Id || package.Manifest.Version != item.Version ||
            package.Fingerprint != item.Publisher) throw new InvalidDataException();
        return package;
    }

    public Candidate Inspect(Package package)
    {
        var manifest = package.Manifest;
        var all = ForChanges();
        var existing = all.SingleOrDefault(item => item.Id == manifest.Id);
        if (existing == null)
        {
            if (all.Length >= 32) throw new InvalidOperationException("Local package capacity reached.");
            return new Candidate(package, null, manifest.Permissions);
        }
        if (existing.Publisher != package.Fingerprint) throw new UnauthorizedAccessException("Publisher changed.");
        if (existing.Digest == package.Digest || package.Fingerprint != null &&
            Version.Parse(existing.Version) >= Version.Parse(manifest.Version))
            throw new InvalidOperationException("An upgrade requires a later publisher version.");
        var old = Open(existing, development: existing.Publisher == null);
        return new Candidate(package, existing, manifest.Permissions.Except(old.Manifest.Permissions).ToArray());
    }

    internal Installation Commit(Candidate request)
    {
        var candidate = Inspect(request.Package);
        var old = candidate.Replaces;
        if (old?.Instance != request.Replaces?.Instance || old?.Digest != request.Replaces?.Digest || old?.Access != null)
            throw new InvalidOperationException("Recheck the current installation.");
        var package = candidate.Package;
        var descriptor = package.Manifest;
        var id = old?.Instance ?? Guid.NewGuid();
        var item = new Installation(id, descriptor.Id, descriptor.Version, package.Fingerprint, package.Digest,
            null, old?.Retired ?? []);
        vault.Save(Slot.PluginPackage, id, package.Bytes, item.Digest);
        try { Save(item); }
        catch
        {
            vault.Erase(Slot.PluginPackage, id, item.Digest);
            throw;
        }
        if (old != null) vault.Erase(Slot.PluginPackage, id, old.Digest);
        return item;
    }

    internal Installation PrepareApproval(Installation item, Guid device, Guid parent, Guid board, string[] allowed,
        bool development)
    {
        ForChanges();
        var current = Current(item.Instance);
        var package = Open(item, development);
        if (current.Access != null || device == Guid.Empty || parent == Guid.Empty ||
            allowed.Length == 0 || allowed.Except(package.Manifest.Permissions).Any() ||
            allowed.Distinct().Count() != allowed.Length) throw new UnauthorizedAccessException();
        var approval = new Approval(Guid.NewGuid(), device, parent, board, string.Join(' ', allowed.Order(StringComparer.Ordinal)));
        // Persist a denial marker before requesting a remote grant. A process
        // exit anywhere before activation leaves the plugin disabled and the
        // remote grant eligible for explicit revocation after restart.
        if (approval.Allowed != Manifest.Storage) Remember(current.Instance, approval);
        return current with { Access = approval };
    }

    internal Installation Activate(Installation candidate)
    {
        ForChanges();
        var access = candidate.Access ?? throw new UnauthorizedAccessException();
        var current = Current(candidate.Instance);
        if (current.Access != null || current.Id != candidate.Id || current.Digest != candidate.Digest ||
            current.Publisher != candidate.Publisher) throw new InvalidOperationException();
        bool remote = access.Allowed != Manifest.Storage;
        if (remote && vault.Load<PendingRevocation>(Slot.Revocation, access.Id) !=
            new PendingRevocation(access.Id, candidate.Instance, access.Device))
            throw new UnauthorizedAccessException();
        var active = Save(current with { Access = access });
        if (remote) vault.Erase(Slot.Revocation, access.Id);
        return active;
    }

    internal Approval Require(Installation item)
    {
        var current = Current(item.Instance);
        if (item.Access == null || current.Access != item.Access || current.Digest != item.Digest ||
            current.Publisher != item.Publisher || current.Id != item.Id) throw new UnauthorizedAccessException();
        return item.Access;
    }

    internal PendingRevocation? Disable(Installation item)
    {
        var active = Current(item.Instance);
        if (active.Digest != item.Digest || active.Access != item.Access) throw new InvalidOperationException();
        if (active.Access == null) return null;
        var marker = active.Access.Allowed == Manifest.Storage ? null : Remember(active.Instance, active.Access);
        Retire(active);
        return marker;
    }

    private PendingRevocation Remember(Guid instance, Approval access)
    {
        var marker = new PendingRevocation(access.Id, instance, access.Device);
        vault.Save(Slot.Revocation, marker.Id, marker);
        return marker;
    }

    internal void Acknowledge(PendingRevocation pending)
    {
        VerifyAcknowledgement(pending);
        if (vault.Load<Installation>(Slot.PluginRegistration, pending.Instance)?.Access?.Id == pending.Id)
            Current(pending.Instance);
        vault.Erase(Slot.Revocation, pending.Id);
    }

    internal void Uninstall(Installation item, bool eraseState)
    {
        var current = Current(item.Instance);
        if (current.Access != null || item.Digest != current.Digest) throw new InvalidOperationException();
        if (eraseState)
            foreach (var state in current.Retired)
                vault.Erase(Slot.PluginState, state.Grant, state.Digest);
        vault.Erase(Slot.PluginRegistration, item.Instance);
        vault.Erase(Slot.PluginPackage, item.Instance, item.Digest);
    }

    private Installation Retire(Installation item)
    {
        var archived = new ArchivedState(item.Access!.Id, item.Digest);
        return Save(item with { Access = null, Retired = [.. item.Retired, archived] });
    }

    internal Guid[] References(Installation item)
    {
        var access = Require(item);
        if (!access.Has(Manifest.Storage)) throw new UnauthorizedAccessException();
        var state = vault.Load<Bookmarks>(Slot.PluginState, access.Id, item.Digest);
        if (state == null) return [];
        if (state.Instance != item.Instance || state.Digest != item.Digest || state.Grant != access.Id ||
            state.References.Length > 15) throw new InvalidDataException();
        return state.References;
    }

    internal void SaveReferences(Installation item, Guid[] references)
    {
        var access = Require(item);
        if (!access.Has(Manifest.Storage) || references.Length is < 1 or > 15 || references.Contains(Guid.Empty) ||
            references.Distinct().Count() != references.Length) throw new UnauthorizedAccessException();
        vault.Save(Slot.PluginState, access.Id, new Bookmarks(item.Instance, item.Digest, access.Id, references), item.Digest);
    }

    private Installation Save(Installation item)
    {
        vault.Save(Slot.PluginRegistration, item.Instance, item);
        return item;
    }
}
