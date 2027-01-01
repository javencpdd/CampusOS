using System.Security.Cryptography;
using System.Text;
using CampusOS.Personal;

namespace CampusOS.Client.Forum.Editing;

public sealed record DocumentDraft(Guid LocalId, Guid UploadId, Guid CommandId, Guid? DocumentId, long Revision,
    string Title, string Name, string Body)
{
    public static DocumentDraft New(string title, string body = "") =>
        new(Guid.NewGuid(), Guid.NewGuid(), Guid.NewGuid(), null, 0, title, "document.txt", body);

    public static DocumentDraft From(DocumentInfo file, string body) =>
        new(Guid.NewGuid(), Guid.NewGuid(), Guid.NewGuid(), file.Id, file.Revision, file.Title, file.Current.Name, body);

    public DocumentDraft Revise(string title, string body)
    {
        if (DocumentId != null && title != Title) throw new InvalidOperationException("Rename separately.");
        if (title == Title && body == Body) return this;
        return this with { Title = title, Body = body, UploadId = Guid.NewGuid(), CommandId = Guid.NewGuid() };
    }

    public DocumentDraft SaveAsNew() => New(Title, Body);
}

// Only a confirmed release authorizes replacing the upload reservation.
// Keep the document command unchanged even if an earlier reply was lost.
public sealed class ReleasedTextUpload : Exception
{
    private readonly Guid _old;
    private readonly Guid _next = Guid.NewGuid();

    internal ReleasedTextUpload(Guid old, Exception cause) : base("Text upload reservation was released.", cause) =>
        _old = old;

    public DocumentDraft Renew(DocumentDraft draft) => draft.UploadId == _old
        ? draft with { UploadId = _next } : throw new InvalidOperationException("Draft changed.");
}

public static class DocumentEditor
{
    private static readonly UTF8Encoding Utf8 = new(false, true);

    public static async Task<ResourceVersion?> SaveTextAsync(ForumSession session, DocumentDraft draft,
        Confirm confirm, CancellationToken ct)
    {
        if (draft.Body.Contains('\0') || Utf8.GetByteCount(draft.Body) is < 1 or > Downloads.Maximum)
            throw new ArgumentException("Text exceeds the file limit.");
        using var memory = new MemoryStream(Utf8.GetBytes(draft.Body), writable: false);
        return await SubmitAsync(session, draft, memory, false, true, confirm, ct, session.Primary);
    }

    public static async Task<ResourceVersion?> UploadFileAsync(ForumSession session, string selectedPath,
        DocumentInfo? versionOf, string? newDocumentTitle, Confirm confirm, CancellationToken ct, ForumGrant? writer = null)
    {
        if (versionOf != null && newDocumentTitle != null) throw new ArgumentException();
        if (writer != null && (writer.Identity != session.Identity || versionOf != null || newDocumentTitle != null))
            throw new UnauthorizedAccessException();
        string name = Path.GetFileName(selectedPath);
        if (!Path.IsPathFullyQualified(selectedPath) ||
            Path.GetExtension(name).ToLowerInvariant() is not (".pdf" or ".txt" or ".jpg" or ".jpeg" or ".png"))
            throw new InvalidDataException();
        var ticket = (versionOf != null ? DocumentDraft.From(versionOf, "") : DocumentDraft.New(newDocumentTitle ?? name))
            with { Name = name };
        await using var file = new FileStream(selectedPath, FileMode.Open, FileAccess.Read, FileShare.Read, 65536,
            FileOptions.Asynchronous | FileOptions.SequentialScan);
        return await SubmitAsync(session, ticket, file, versionOf == null && newDocumentTitle == null, false, confirm, ct, writer ?? session.Primary);
    }

    private static async Task<ResourceVersion?> SubmitAsync(ForumSession session, DocumentDraft draft, Stream file,
        bool standalone, bool text, Confirm confirm, CancellationToken ct, ForumGrant grant)
    {
        if (!grant.Can(Permissions.FilesWrite) || standalone && !grant.Scope.Resources.CreateFiles ||
            !standalone && draft.DocumentId == null && !grant.Scope.Resources.CreateDocuments)
            throw new UnauthorizedAccessException();
        if (file.Length is <= 0 or > Downloads.Maximum || string.IsNullOrWhiteSpace(draft.Title) ||
            !standalone && draft.Title.Length > 100) throw new ArgumentException("Check document title or size.");
        using var linked = CancellationTokenSource.CreateLinkedTokenSource(session.Lifetime, ct);
        string hash = Convert.ToHexStringLower(await SHA256.HashDataAsync(file, linked.Token));
        file.Position = 0;
        long length = file.Length;
        string target = draft.DocumentId == null ? draft.Title : $"{draft.Title}  ·  {draft.DocumentId:D}  ·  修订 {draft.Revision}";
        var review = new Review(session.Identity, standalone ? "上传独立原件" :
            draft.DocumentId == null ? "新建文档" : "追加文档版本", target, "",
            $"{draft.Name}  ·  {length:N0} 字节\nSHA-256  {hash}" + (text ? "\n\n" + draft.Body : ""));
        if (draft.DocumentId is Guid id)
        {
            var (before, revision) = await DescribeAsync(grant, id, text, linked.Token);
            review = review with { Before = before };
            if (revision != draft.Revision) throw new RevisionConflict(review, revision);
        }
        if (!await confirm(review, linked.Token)) return null;
        linked.Token.ThrowIfCancellationRequested();
        try
        {
            return await grant.UseAsync(async (api, token) =>
            {
                var slot = await api.ReserveUploadAsync(new UploadRequest
                {
                    Name = draft.Name, CommandId = draft.UploadId, Sha256 = hash, Size = length,
                    Purpose = standalone ? "file" : draft.DocumentId == null ? "new-document" : "version",
                    DocumentId = draft.DocumentId?.ToString("D")
                }, token);
                ResourceVersion source;
                try { source = await api.UploadAsync(slot.Id, file, length, token); }
                catch (Exception failure)
                {
                    bool released = await ReleaseFailedUpload(api, slot.Id, session.Lifetime);
                    if (text && released) throw new ReleasedTextUpload(draft.UploadId, failure);
                    throw;
                }
                if (standalone) return source;
                if (draft.DocumentId is Guid document)
                    return await api.AppendVersionAsync(document, new VersionRequest
                    {
                        CommandId = draft.CommandId, ExpectedRevision = draft.Revision, File = source
                    }, token);
                return await api.CreateDocumentAsync(new NewDocument
                {
                    CommandId = draft.CommandId, File = source, Title = draft.Title
                }, token);
            }, linked.Token);
        }
        catch (PersonalApiException e) when (e.Status == 409 && draft.DocumentId.HasValue)
        {
            var (current, revision) = await DescribeAsync(grant, draft.DocumentId.Value, text, linked.Token);
            if (revision == draft.Revision) throw;
            throw new RevisionConflict(review with { Before = current }, revision);
        }
    }

    private static async Task<bool> ReleaseFailedUpload(AccessClient api, Guid id, CancellationToken lifetime)
    {
        // An HTTP conflict can mean the file is already sealed. If cancellation
        // fails or the session is closed, keep both IDs for explicit reconciliation.
        using var cleanup = CancellationTokenSource.CreateLinkedTokenSource(lifetime);
        cleanup.CancelAfter(TimeSpan.FromSeconds(3));
        try
        {
            await api.CancelUploadAsync(id, cleanup.Token);
            return true;
        }
        catch (Exception e) when (e is PersonalApiException or OperationCanceledException or ObjectDisposedException)
        {
            return false;
        }
    }

    private static async Task<(string, long)> DescribeAsync(ForumGrant grant, Guid id, bool text, CancellationToken ct)
    {
        var current = await grant.UseAsync((api, token) => api.DocumentAsync(id, token), ct);
        string summary = $"{current.Title}  ·  修订 {current.Revision}\n{current.Current.Name}  ·  {current.Current.Size:N0} 字节";
        if (text && current.Current.MediaType == "text/plain")
            summary += "\n\n" + await Downloads.ReadTextAsync(grant, FileTarget.Of(current), ct);
        return (summary, current.Revision);
    }

    public static async Task<ResourceVersion?> RenameAsync(ForumSession session, DocumentInfo item, string title,
        Confirm confirm, CancellationToken ct)
    {
        if (string.IsNullOrWhiteSpace(title) || title.Length > 100) throw new ArgumentException(nameof(title));
        using var linked = CancellationTokenSource.CreateLinkedTokenSource(ct, session.Lifetime);
        if (!await confirm(new Review(session.Identity, "重命名文档", $"{item.Id:D}  ·  修订 {item.Revision}",
            item.Title, title), linked.Token)) return null;
        return await session.Primary.UseAsync((api, token) => api.RenameDocumentAsync(item.Id, new RenameRequest
        {
            CommandId = Guid.NewGuid(), ExpectedRevision = item.Revision, Title = title
        }, token), linked.Token);
    }
}
