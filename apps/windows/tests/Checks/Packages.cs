using System.Security.Cryptography;
using System.Text;
using System.Text.Json;
using CampusOS.Client.Plugins;
using CampusOS.PluginPackages;
using CampusOS.Client.Vault;

internal static class Packages
{
    private const string Json = """
        {"format":1,"target":"windows-user","id":"local.tests","version":"1.0.0","hostApi":1,"entry":"plugin.wasm",
        "commands":[{"id":"collect","label":"查找"}],"permissions":["posts.campus.read","storage.private"]}
        """;
    private static readonly byte[] Bytes = "\0asm\u0001\0\0\0"u8.ToArray();

    internal static Package Fixture(ECDsa publisher, string version = "1.0.0", string? extra = null)
    {
        string manifest = Json.Replace("1.0.0", version);
        if (extra != null) manifest = manifest.Replace("\"storage.private\"", "\"storage.private\"," + extra);
        return Package.Read(Package.Build(Encoding.UTF8.GetBytes(manifest), Bytes, publisher), false);
    }

    internal static void Verify()
    {
        static byte[] Text(string s) => Encoding.UTF8.GetBytes(s);
        using var publisher = ECDsa.Create(ECCurve.NamedCurves.nistP256);
        using var other = ECDsa.Create(ECCurve.NamedCurves.nistP256);
        var local = Package.Build(Text(Json), Bytes);
        True(Package.Read(local, true).Fingerprint == null);
        Throws<UnauthorizedAccessException>(() => Package.Read(local, false));
        Throws<InvalidDataException>(() => Package.Read([.. local, 0], true));
        Throws<InvalidDataException>(() => Package.Read("not a plugin"u8, true));
        Throws<InvalidDataException>(() => Package.Read(new byte[Package.Maximum + 1], true));
        Throws<InvalidDataException>(() => Package.Build(Text(Json.Replace("windows-user", "admin")), Bytes));
        Throws<InvalidDataException>(() => Package.Build(Text(Json.Replace("windows-user", "v5")), Bytes));
        Throws<InvalidDataException>(() => Package.Build(Text(Json.Replace("plugin.wasm", "../plugin.dll")), Bytes));
        Throws<InvalidDataException>(() => Package.Build(Text(Json.Replace("storage.private", "models.ask")), Bytes));
        Throws<InvalidDataException>(() => Package.Build(Text(Json.Replace("storage.private", "posts.campus.read")), Bytes));
        Throws<InvalidDataException>(() => Package.Build(Text(Json.Replace("local.tests", "local../x")), Bytes));
        Throws<InvalidDataException>(() => Package.Build(Text(Json), "MZpayload"u8.ToArray()));
        Throws<JsonException>(() => Package.Build(Text(Json.Replace("\"format\":", "\"format\":1,\"format\":")), Bytes));
        Throws<JsonException>(() => Package.Build(Text(Json.Replace("\"format\":", "\"network\":true,\"format\":")), Bytes));
        var signed = Fixture(publisher);
        True(signed.Fingerprint == Package.Hash(publisher.ExportSubjectPublicKeyInfo()));
        var parts = Envelope.Read(signed.Bytes);
        parts[0] = Text(Json.Replace("1.0.0", "1.0.1"));
        Throws<CryptographicException>(() => Package.Read(Envelope.Write(parts), true));
        parts[0] = Text(Json);
        parts[1] = [.. Bytes, 0];
        Throws<CryptographicException>(() => Package.Read(Envelope.Write(parts), true));
        var zip = signed.Bytes.ToArray();
        zip[30] = (byte)'/';
        Throws<InvalidDataException>(() => Package.Read(zip, false));
        zip = signed.Bytes.ToArray();
        zip[8] = 8;
        Throws<InvalidDataException>(() => Package.Read(zip, false));

        using var area = new TestArea();
        var profile = area.Open(new ProfileId(new Uri("https://campus.invalid"), Guid.NewGuid(), Guid.NewGuid()));
        var catalog = new LocalCatalog(profile);
        var item = catalog.Commit(catalog.Inspect(signed));
        Throws<UnauthorizedAccessException>(() => catalog.Inspect(Fixture(other, "1.0.1")));
        Throws<InvalidOperationException>(() => catalog.Inspect(Fixture(publisher, "1.0.0")));
        var device = Guid.NewGuid();
        Installation Prepare() => catalog.PrepareApproval(item, device, Guid.NewGuid(), Guid.NewGuid(),
            signed.Manifest.Permissions, false);
        // A crash or I/O failure before activation never grants local access.
        var uncommitted = Prepare();
        var another = new LocalCatalog(profile);
        True(another.Current(item.Instance).Access == null && another.Pending(device).Single().Id == uncommitted.Access!.Id);
        Throws<UnauthorizedAccessException>(() => another.Require(uncommitted));
        area.FailNextWrite = Slot.PluginRegistration;
        Throws<IOException>(() => catalog.Activate(uncommitted));
        True(another.Current(item.Instance).Access == null);
        another.Acknowledge(another.Pending(device).Single());
        Throws<UnauthorizedAccessException>(() => catalog.Activate(uncommitted));
        var localOnly = catalog.Activate(catalog.PrepareApproval(item, device, Guid.NewGuid(), Guid.Empty,
            [Manifest.Storage], false));
        True(catalog.Disable(localOnly) == null && !catalog.Pending().Any());
        var active = catalog.Activate(Prepare());
        True(!catalog.Pending().Any());
        Guid reference = Guid.NewGuid();
        catalog.SaveReferences(active, [reference]);
        True(catalog.References(active).Single() == reference);
        // Simulate process exit between durable denial and pointer update.
        var marker = new PendingRevocation(active.Access!.Id, item.Instance, device);
        profile.Save(Slot.Revocation, marker.Id, marker);
        var restart = new LocalCatalog(profile);
        True(restart.Current(item.Instance).Access == null);
        Throws<UnauthorizedAccessException>(() => restart.References(active));
        True(!restart.Pending(Guid.NewGuid()).Any());
        restart.Acknowledge(restart.Pending(device).Single());
        var next = restart.Inspect(Fixture(publisher, "1.0.1", "\"posts.mine.write\""));
        True(next.Added is ["posts.mine.write"]);
        var upgraded = restart.Commit(next);
        True(upgraded.Access == null && upgraded.Digest != signed.Digest && upgraded.Instance == item.Instance);
        var enabled = restart.Activate(restart.PrepareApproval(upgraded, device, Guid.NewGuid(), Guid.NewGuid(),
            signed.Manifest.Permissions, false));
        True(restart.References(enabled).Length == 0);
        restart.DeviceRemoved(Guid.NewGuid(), revoked: true);
        True(restart.Require(enabled) == enabled.Access);
        var damaged = Guid.NewGuid();
        profile.Save(Slot.PluginRegistration, damaged, new { invalid = true });
        Throws<InvalidDataException>(() => restart.DeviceRemoved(device, revoked: false));
        True(restart.Registrations() is { Unreadable: 1, Readable.Length: 1 });
        True(profile.List(Slot.PluginRegistration).Contains(damaged));
        Throws<InvalidDataException>(() => restart.Inspect(Fixture(publisher, "1.0.2")));
        Throws<InvalidDataException>(() => restart.PrepareApproval(upgraded, device, Guid.NewGuid(), Guid.NewGuid(),
            signed.Manifest.Permissions, false));
        True(restart.Current(upgraded.Instance).Access == null && restart.Pending(device).Single().Id == enabled.Access!.Id);
        profile.Erase(Slot.PluginRegistration, damaged);
        var remoteId = Guid.NewGuid();
        var replacement = restart.Activate(restart.PrepareApproval(upgraded, remoteId, Guid.NewGuid(), Guid.NewGuid(),
            signed.Manifest.Permissions, false));
        profile.Save(Slot.Revocation, damaged, new PendingRevocation(Guid.NewGuid(), upgraded.Instance, device));
        Throws<InvalidDataException>(() => restart.DeviceRemoved(device, revoked: true));
        True(restart.Revocations() is { Unreadable: 1, Readable.Length: 0 });
        True(profile.List(Slot.Revocation).Single() == damaged && restart.Require(replacement) == replacement.Access);
        Throws<InvalidDataException>(() => restart.Inspect(Fixture(publisher, "1.0.2")));
        profile.Erase(Slot.Revocation, damaged);

        // A damaged marker belonging to the active grant cannot be ignored,
        // interpreted as permission, or retired under another device.
        var grant = replacement.Access!.Id;
        profile.Save(Slot.Revocation, grant, new PendingRevocation(grant, upgraded.Instance, device));
        Throws<InvalidDataException>(() => restart.Require(replacement));
        True(restart.Registrations() is { Unreadable: 1, Readable.Length: 0 });
        Throws<InvalidDataException>(() => restart.DeviceRemoved(device, revoked: true));
        True(profile.List(Slot.Revocation).Single() == grant);
        profile.Save(Slot.Revocation, grant, new PendingRevocation(grant, Guid.NewGuid(), device));
        Throws<InvalidDataException>(() => restart.DeviceRemoved(device, revoked: true));
        True(profile.List(Slot.Revocation).Single() == grant);
        Throws<InvalidDataException>(() => restart.Require(replacement));
        True(restart.Revocations() is { Unreadable: 1, Readable.Length: 0 });
        profile.Save(Slot.Revocation, grant, new PendingRevocation(grant, upgraded.Instance, remoteId));
        restart.DeviceRemoved(remoteId, revoked: true);
        True(!restart.Pending().Any() && restart.Current(upgraded.Instance).Access == null);
        restart.Uninstall(upgraded, true);
        True(!restart.ForChanges().Any() && profile.Load<Bookmarks>(Slot.PluginState, marker.Id, signed.Digest) == null);
        Console.WriteLine("Personal package validation, publisher binding, durable denial and upgrade checks passed");
    }
}
