using System.Text.Json;
using CampusOS.Client.Forum;
using CampusOS.Client.Forum.Editing;
using CampusOS.Client.Vault;
using CampusOS.Personal;

internal static class DraftChecks
{
    internal static void Verify()
    {
        using var area = new TestArea();
        // The entire scenario, including discovery, is forbidden to use HTTP.
        var accounts = new Accounts(_ => throw new InvalidOperationException("Offline"),
            area.Open, () => ProfileStore.Discover(area.Root, area));
        var id = new SessionIdentity(new Uri("https://campus.invalid/"), Guid.NewGuid(), Guid.NewGuid(), Guid.NewGuid());
        var first = area.Open(AccountStorage.Profile(id));
        var secondId = id with { Device = Guid.NewGuid() };
        var elsewhere = id with { Origin = new Uri("https://other.invalid/") };
        var other = area.Open(AccountStorage.Profile(elsewhere));
        SavedAccount Save(ProfileStore vault, SessionIdentity identity) =>
            AccountStorage.Save(vault, "本机设备", identity, Guid.NewGuid(), "temporary", default);
        var main = Save(first, id);
        var second = Save(first, secondId);
        var external = Save(other, elsewhere);
        var doc = DocumentDraft.New("摘要", "仅本站点");
        var post = PostDraft.New(new Board { Id = Guid.NewGuid(), Name = "校园" });
        first.Save(Slot.DocumentDraft, doc.LocalId, doc);
        first.Save(Slot.PostDraft, post.LocalId, post);
        other.Save(Slot.DocumentDraft, doc.LocalId, doc with { Body = "其他站点" });
        accounts.ForgetLocal(second, false);
        True(accounts.LocalAccounts() is { Connected.Length: 2, Offline.Length: 0 });
        True(first.List(Slot.DraftOwner).Count == 0);
        accounts.ForgetLocal(main, false);
        True(accounts.LocalAccounts() is { Connected.Length: 1, Offline.Length: 1 });
        True(first.List(Slot.Device).Count == 0 && first.List(Slot.Connection).Count == 0);
        Throws<InvalidDataException>(() => accounts.OpenDrafts(main));
        var folder = accounts.LocalAccounts().Offline.Single();
        True(folder.Display.Contains("https://campus.invalid") && !folder.Display.Contains("本机设备"));
        using var label = first.Load<JsonDocument>(Slot.DraftOwner, id.Account)!;
        True(label.RootElement.EnumerateObject().Select(p => p.Name).Order().SequenceEqual(["Origin", "Site"]));

        var local = new LocalDrafts(folder.Vault);
        True(local.Document(doc.LocalId) == doc && local.Post(post.LocalId) == post);
        True(local.List(default) is { Items.Length: 2, Unreadable: 0 });
        var bad = Guid.NewGuid();
        first.Save(Slot.DocumentDraft, bad, new { damaged = true });
        first.Save(Slot.PostDraft, bad, post);
        True(local.List(default) is { Items.Length: 2, Unreadable: 2 });
        Throws<InvalidDataException>(() => local.Post(bad));
        Throws<InvalidDataException>(() => local.Remove(new DraftRow(Slot.PostDraft, bad, "")));
        Throws<InvalidDataException>(() => local.Remove(new DraftRow(Slot.DraftOwner, id.Account, "")));
        Throws<OperationCanceledException>(() => local.List(new CancellationToken(true)));
        True(first.List(Slot.PostDraft).Count == 2 && first.List(Slot.DocumentDraft).Count == 2);
        first.Erase(Slot.DocumentDraft, bad);
        first.Erase(Slot.PostDraft, bad);

        // A forged label from a distinct origin cannot name this folder. A
        // failed optional write must still leave a discoverable offline copy.
        first.Save(Slot.DraftOwner, id.Account, new { elsewhere.Origin, elsewhere.Site });
        True(accounts.LocalAccounts().Offline.Single().Display.StartsWith("本机分区", StringComparison.Ordinal));
        area.FailNextWrite = Slot.DraftOwner;
        accounts.ForgetLocal(external, false);
        var folders = accounts.LocalAccounts().Offline;
        True(folders.Length == 2 && folders.All(f => f.Display.StartsWith("本机分区", StringComparison.Ordinal)));
        True(other.List(Slot.Device).Count == 0 && other.List(Slot.Connection).Count == 0);
        True(new LocalDrafts(folders.Single(f => f.Vault.Profile == other.Profile).Vault).Document(doc.LocalId).Body == "其他站点");
        var reconnect = Save(first, id);
        True(accounts.LocalAccounts() is { Connected.Length: 1, Offline.Length: 1 });
        True(new LocalDrafts(accounts.OpenDrafts(reconnect)).Document(doc.LocalId) == doc);
        accounts.ForgetLocal(reconnect, false);
        foreach (var row in local.List(default).Items) local.Remove(row);
        True(first.List(Slot.DraftOwner).Count == 0 && accounts.LocalAccounts().Offline.Length == 1);
        accounts.ForgetLocal(Save(other, elsewhere), true);
        True(other.List(Slot.DocumentDraft).Count == 0 && accounts.LocalAccounts().Offline.Length == 0);
        Console.WriteLine("Offline drafts, damaged siblings, source binding, reconnect and explicit erasure passed");
    }
}
