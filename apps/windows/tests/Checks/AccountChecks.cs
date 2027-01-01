using CampusOS.Client.Forum;
using CampusOS.Client.Vault;

internal static class AccountChecks
{
    internal static void Verify()
    {
        using var area = new TestArea();
        var identity = new SessionIdentity(new Uri("https://campus.invalid"), Guid.NewGuid(), Guid.NewGuid(), Guid.NewGuid());
        var store = area.Open(AccountStorage.Profile(identity));
        var accounts = new Accounts(_ => throw new InvalidOperationException(), area.Open,
            () => ProfileStore.Discover(area.Root, area));
        var previous = new SavedAccount("旧设备", identity, Guid.NewGuid());
        store.Save(Slot.Device, identity.Device, "initial");
        store.Save(Slot.Connection, identity.Device, previous);
        True(AccountStorage.Key(store, previous) == "initial");
        SavedAccount Import(string key) => AccountStorage.Save(store, "本机", identity, Guid.NewGuid(), key, default);
        foreach (var slot in new[] { Slot.Device, Slot.Connection })
        {
            area.FailNextWrite = slot;
            Throws<IOException>(() => Import("uncommitted"));
            True(accounts.Known().Single() == previous && store.List(Slot.Device).Single() == identity.Device);
            True(AccountStorage.Key(store, previous) == "initial");
        }
        var first = Import("first");
        True(first.KeyRevision != null && first.KeySlot != identity.Device && store.List(Slot.Device).Single() == first.KeySlot);
        Throws<InvalidDataException>(() => accounts.ForgetLocal(previous, false));
        area.FailNextWrite = Slot.Connection;
        Throws<IOException>(() => Import("discard"));
        True(AccountStorage.Key(store, first) == "first" && store.List(Slot.Device).Single() == first.KeySlot);
        var second = Import("second");
        True(first.KeySlot != second.KeySlot && AccountStorage.Key(store, second) == "second");
        True(store.List(Slot.Device).Single() == second.KeySlot);
        Throws<InvalidDataException>(() => AccountStorage.Key(store, first));

        var otherId = identity with { Device = Guid.NewGuid() };
        var other = AccountStorage.Save(store, "本机", otherId, Guid.NewGuid(), "other", default);
        True(other.Display.EndsWith("···" + otherId.Device.ToString("N")[^6..], StringComparison.Ordinal));
        True(other.Display != second.Display && accounts.Known(out var skipped).Count == 2 && skipped == 0);
        // Even individually protected metadata cannot point to another connection's key.
        var changed = second with { KeyRevision = other.KeySlot };
        store.Save(Slot.Connection, identity.Device, changed);
        Throws<InvalidDataException>(() => AccountStorage.Key(store, changed));
        store.Save(Slot.Connection, identity.Device, second);
        var broken = Guid.NewGuid();
        store.Save(Slot.Connection, broken, "not account metadata");
        True(accounts.Known(out skipped).Count == 2 && skipped == 1);
        True(AccountStorage.Key(store, other) == "other");
        accounts.ForgetLocal(second, false);
        True(store.List(Slot.Device).Single() == other.KeySlot && accounts.Known().Single() == other);
        True(AccountStorage.Key(store, other) == "other");
        accounts.ForgetLocal(other, false);
        True(store.List(Slot.Device).Count == 0 && accounts.Known(out skipped).Count == 0 && skipped == 1);
    }
}
