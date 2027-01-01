using System.Text;
using CampusOS.Personal;

namespace CampusOS.Client.Forum.Editing;

public sealed record FileTarget(Guid Id, long Revision, bool IsDocument, string Name, string MediaType, long Size)
{
    public static FileTarget Of(Original item) => new(item.Id, item.Revision, false, item.Name, item.MediaType, item.Size);
    public static FileTarget Of(DocumentInfo item) =>
        new(item.Id, item.Revision, true, item.Current.Name, item.Current.MediaType, item.Current.Size);

    public string SuggestedName
    {
        get
        {
            var ext = MediaType switch
            {
                "text/plain" => ".txt", "application/pdf" => ".pdf", "image/png" => ".png", "image/jpeg" => ".jpg",
                _ => throw new InvalidDataException()
            };
            return "CampusOS-" + Id.ToString("N")[..12] + ext;
        }
    }
}

public static class Downloads
{
    private static readonly UTF8Encoding Utf8 = new(false, true);
    public const int Maximum = 8 << 20;

    public static async Task<string> ReadTextAsync(ForumGrant grant, FileTarget item, CancellationToken ct)
    {
        if (item.MediaType != "text/plain") throw new InvalidOperationException();
        using var memory = new MemoryStream();
        await CopyAsync(grant, item, memory, ct);
        string text = Utf8.GetString(memory.GetBuffer(), 0, checked((int)memory.Length));
        if (text.Contains('\0')) throw new InvalidDataException();
        return text;
    }

    public static async Task SaveAsync(ForumSession session, FileTarget item, string destination, bool overwrite, CancellationToken ct)
    {
        // Only the native file picker provides this path. Never interpret the
        // remote name or Content-Disposition as a local path or command.
        if (!Path.IsPathFullyQualified(destination)) throw new ArgumentException(nameof(destination));
        var path = Path.GetFullPath(destination);
        string parent = Path.GetDirectoryName(path) ?? throw new ArgumentException(nameof(destination));
        string ext = Path.GetExtension(path).ToLowerInvariant();
        if (ext != Path.GetExtension(item.SuggestedName) && !(ext == ".jpeg" && item.MediaType == "image/jpeg") ||
            Path.GetFileName(path).Contains(':') || File.Exists(path) && !overwrite)
            throw new IOException("Invalid destination.");
        string partial = Path.Combine(parent, "." + Guid.NewGuid().ToString("N") + ".part");
        using var linked = CancellationTokenSource.CreateLinkedTokenSource(ct, session.Lifetime);
        bool created = false;
        try
        {
            await using (var destinationStream = new FileStream(partial, FileMode.CreateNew, FileAccess.Write, FileShare.None,
                65536, FileOptions.Asynchronous | FileOptions.SequentialScan))
            {
                created = true;
                await CopyAsync(session.Primary, item, destinationStream, linked.Token);
                await destinationStream.FlushAsync(linked.Token);
            }
            linked.Token.ThrowIfCancellationRequested();
            File.Move(partial, path, overwrite);
            created = false;
        }
        finally { if (created) File.Delete(partial); }
    }

    private static Task CopyAsync(ForumGrant grant, FileTarget item, Stream output, CancellationToken ct)
    {
        if (item.Size is <= 0 or > Maximum || item.Revision <= 0 || item.Id == Guid.Empty) throw new InvalidDataException();
        return grant.UseAsync(async (api, token) =>
        {
            if (item.IsDocument) await api.DownloadDocumentAsync(item.Id, item.Revision, output, token);
            else await api.DownloadFileAsync(item.Id, item.Revision, output, token);
            if (output.Position != item.Size) throw new InvalidDataException("Wrong download size.");
            return true;
        }, ct);
    }
}
