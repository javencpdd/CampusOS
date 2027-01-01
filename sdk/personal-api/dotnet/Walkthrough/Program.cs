using CampusOS.Personal;
using System.Security.Cryptography;
using System.Text;
using System.Text.Json;

// This executable exercises destructive operations only on a disposable
// loopback site. A test harness sends a short-lived fixture over stdin.
if (args is not (["--fixture"] or ["--transport"])) return 2;
try
{
    using var fixture = await JsonDocument.ParseAsync(Console.OpenStandardInput());
    var data = fixture.RootElement;
    using var site = PersonalSite.ForLocalTesting(new Uri(data.GetProperty("origin").GetString()!));
    using var device = site.Device(data.GetProperty("key").GetString()!);
    if (args is ["--transport"])
    {
        await TransportProbe.Check(site, data.GetProperty("key").GetString()!);
        Console.WriteLine("PERSONAL_TRANSPORT_OK");
        return 0;
    }
    var auth = await device.DescribeAsync();
    var grantId = Guid.NewGuid();
    var token = await device.ExchangeAsync(new TokenRequest
    {
        CommandId = Guid.NewGuid(), GrantId = grantId, Scopes = auth.Scopes, Resources = auth.Resources
    });
    using var client = site.Access(token.AccessToken);
    var session = await client.SessionAsync();
    Require(session.Version == "v1" && session.GrantId == grantId && session.ExpiresAt == token.ExpiresAt);
    var board = (await client.BoardsAsync()).Items.Single();
    Require((await client.TagsAsync(board.Id)).Items.Contains("校园"));
    var posts = await client.SearchAsync(board.Id, keyword: "自习室", tag: "校园");
    var found = posts.Items.Single();
    var detail = await client.CampusPostAsync(found.Id);
    var updated = await client.EditPostAsync(detail.Id, new PostPatch
    {
        CommandId = Guid.NewGuid(), ExpectedRevision = detail.Revision, Title = "新的自习安排"
    });
    Require(updated.Revision > detail.Revision && (await client.MyPostAsync(detail.Id)).Title == "新的自习安排");
    var post = await client.PublishAsync(new NewPost
    {
        Title = "个人草稿", Body = "仅自己可读", Visibility = "owner", Tags = ["练习"],
        CommandId = Guid.NewGuid(), BoardId = board.Id
    });
    Require((await client.MyPostsAsync(tag: "练习")).Items.Any(item => item.Id == post.Id));
    await Rejected(404, () => client.CampusPostAsync(post.Id));

    await CheckFiles(client);
    var profile = await client.ProfileAsync();
    var changed = await client.EditProfileAsync(new ProfilePatch
    {
        CommandId = Guid.NewGuid(), ExpectedRevision = profile.Revision, Bio = "个人接口演练"
    });
    Require(changed.Revision == profile.Revision + 1);
    var narrow = await device.ExchangeAsync(new TokenRequest
    {
        CommandId = Guid.NewGuid(), GrantId = Guid.NewGuid(), Scopes = ["posts.campus.read"],
        Resources = new Resources
        {
            Boards = new ResourceSet { All = false, Ids = [board.Id] }, Files = Empty(), Documents = Empty(),
            CreateDocuments = false, CreateFiles = false, CreatePosts = false
        }
    });
    using var limited = site.Access(narrow.AccessToken);
    await Rejected(403, () => limited.DocumentsAsync());
    await Rejected(403, () => limited.MyPostAsync(post.Id));
    await device.RevokeGrantAsync(grantId);
    await Rejected(401, () => client.SessionAsync());
    await device.DisconnectAsync();
    await Rejected(401, () => limited.SessionAsync());
    Console.WriteLine("PERSONAL_V1_OK");
    return 0;
}
catch (PersonalApiException e)
{
    // The response body, authorization, query and personal data stay private.
    Console.Error.WriteLine($"Personal API failure {e.Status} {e.Code} {e.RequestId}");
    return 1;
}
catch (Exception e)
{
    Console.Error.WriteLine(e.GetType().Name);
    return 1;
}

static ResourceSet Empty() => new() { Ids = [], All = false };
static void Require(bool ok)
{
    if (!ok) throw new InvalidDataException();
}
static async Task Rejected(int expected, Func<Task> operation)
{
    try { await operation(); }
    catch (PersonalApiException e) when (e.Status == expected && e.RequestId is not null) { return; }
    throw new InvalidOperationException();
}
static async Task CheckFiles(AccessClient client)
{
    var text = Encoding.UTF8.GetBytes("自习计划\n");
    UploadRequest Request(string purpose, string? document = null) => new()
    {
        Purpose = purpose, DocumentId = document, Size = text.Length, Name = "plan.txt", CommandId = Guid.NewGuid(),
        Sha256 = Convert.ToHexStringLower(SHA256.HashData(text))
    };
    var cancelled = await client.ReserveUploadAsync(Request("file"));
    await client.CancelUploadAsync(cancelled.Id);
    var reserved = await client.ReserveUploadAsync(Request("file"));
    var original = await client.UploadAsync(reserved.Id, new MemoryStream(text), text.Length);
    Require((await client.FilesAsync()).Items.Any(f => f.Id == original.Id));
    var metadata = await client.FileAsync(original.Id);
    using var first = new MemoryStream();
    await client.DownloadFileAsync(original.Id, metadata.Revision, first);
    Require(first.ToArray().SequenceEqual(text));
    var doc = await client.CreateDocumentAsync(new NewDocument
    {
        CommandId = Guid.NewGuid(), File = original, Title = "计划"
    });
    Require((await client.DocumentsAsync()).Items.Any(d => d.Id == doc.Id));
    var renamed = await client.RenameDocumentAsync(doc.Id, new RenameRequest
    {
        CommandId = Guid.NewGuid(), ExpectedRevision = doc.Revision, Title = "周末计划"
    });
    text = Encoding.UTF8.GetBytes("新版自习计划\n");
    var slot = await client.ReserveUploadAsync(Request("version", doc.Id.ToString()));
    var next = await client.UploadAsync(slot.Id, new MemoryStream(text), text.Length);
    var appended = await client.AppendVersionAsync(doc.Id, new VersionRequest
    {
        CommandId = Guid.NewGuid(), ExpectedRevision = renamed.Revision, File = next
    });
    var details = await client.DocumentAsync(doc.Id);
    Require(details.Current.Number == 2 && details.Revision == appended.Revision);
    using var content = new MemoryStream();
    await client.DownloadDocumentAsync(doc.Id, appended.Revision, content);
    Require(content.ToArray().SequenceEqual(text));
}
