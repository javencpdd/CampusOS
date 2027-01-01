using CampusOS.Client.Vault;

namespace CampusOS.Client.Forum.Editing;

// A label for a disconnected profile never contains a device, grant or key.
// Its origin must still match the profile's site partition before display.
public sealed record DraftFolder(ProfileStore Vault, string Display);
public sealed record DraftRow(Slot Slot, Guid Id, string Label);
public sealed record DraftList(DraftRow[] Items, int Unreadable);

public sealed class LocalDrafts(ProfileStore vault)
{
    private sealed record Source(Uri Origin, Guid Site);
    private static readonly Slot[] Kinds = [Slot.PostDraft, Slot.DocumentDraft];
    private Guid Member => vault.Profile.Member;
    private int Count => Kinds.Sum(slot => vault.List(slot).Count);
    private static bool Unreadable(Exception error) => AccountStorage.Unreadable(error) ||
        error is IOException or UnauthorizedAccessException or System.Security.SecurityException;

    internal void OnDisconnect(SessionIdentity identity, bool erase)
    {
        if (AccountStorage.Profile(identity) != vault.Profile) throw new InvalidDataException();
        if (erase)
        {
            foreach (var slot in Kinds)
                foreach (var id in vault.List(slot)) vault.Erase(slot, id);
            vault.Erase(Slot.DraftOwner, Member);
            return;
        }
        // Credentials are already gone. Never make their removal depend on
        // the optional display label. Older vaults also work without one.
        try
        {
            if (vault.List(Slot.Connection).Count == 0 && Count > 0)
                vault.Save(Slot.DraftOwner, Member, new Source(identity.Origin, identity.Site));
        }
        catch (Exception e) when (Unreadable(e)) { }
    }

    internal DraftFolder? Disconnected()
    {
        if (vault.List(Slot.Connection).Count != 0) return null;
        int count = Count;
        if (count == 0) return null;
        string site = $"本机分区 {vault.Profile.SiteKey[..10]}";
        try
        {
            if (vault.Load<Source>(Slot.DraftOwner, Member) is { } source &&
                source.Origin.IsAbsoluteUri && source.Origin.Scheme is "https" or "http" &&
                new ProfileId(source.Origin, source.Site, Member) == vault.Profile)
                site = source.Origin.GetLeftPart(UriPartial.Authority);
        }
        catch (Exception e) when (Unreadable(e)) { }
        return new DraftFolder(vault, $"{site}  ·  账号 {Member.ToString("N")[..8]}  ·  {count} 份本机草稿");
    }

    public DraftList List(CancellationToken ct)
    {
        var rows = new List<DraftRow>();
        int failed = 0;
        foreach (var slot in Kinds)
        foreach (var id in vault.List(slot))
        {
            ct.ThrowIfCancellationRequested();
            try
            {
                string title = slot == Slot.PostDraft ? Post(id).Title : Document(id).Title;
                string kind = slot == Slot.PostDraft ? "帖子" : "文档";
                rows.Add(new DraftRow(slot, id, kind + "　·　" + (string.IsNullOrWhiteSpace(title) ? "未命名草稿" : title)));
            }
            catch (Exception e) when (Unreadable(e)) { failed++; }
        }
        ct.ThrowIfCancellationRequested();
        return new DraftList(rows.OrderBy(row => row.Label).ToArray(), failed);
    }

    public PostDraft Post(Guid id) =>
        vault.Load<PostDraft>(Slot.PostDraft, id) is { } draft && draft.LocalId == id ? draft : throw new InvalidDataException();

    public DocumentDraft Document(Guid id) =>
        vault.Load<DocumentDraft>(Slot.DocumentDraft, id) is { } draft && draft.LocalId == id ? draft : throw new InvalidDataException();

    public DocumentDraft AfterRelease(DocumentDraft draft, ReleasedTextUpload failure)
    {
        // Only the active editor may replace a previously saved retry ticket.
        var next = failure.Renew(draft);
        if (Document(draft.LocalId) != draft) throw new InvalidOperationException("Newer local draft exists.");
        vault.Save(Slot.DocumentDraft, draft.LocalId, next);
        return next;
    }

    public void Remove(DraftRow entry)
    {
        if (entry.Slot == Slot.PostDraft) Post(entry.Id);
        else if (entry.Slot == Slot.DocumentDraft) Document(entry.Id);
        else throw new InvalidDataException();
        vault.Erase(entry.Slot, entry.Id);
        if (Count == 0) vault.Erase(Slot.DraftOwner, Member);
    }
}
