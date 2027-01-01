using CampusOS.Client.Forum;
using CampusOS.Client.Forum.Editing;
using CampusOS.Client.Plugins;
using CampusOS.PluginPackages;
using CampusOS.Client.Protocol;
using CampusOS.Personal;

namespace CampusOS.Client.Broker;

// All data here belongs to one user gesture. Proposals can never supply a URL,
// a path, an identity, a second plugin's key or a request header.
internal sealed class Invocation(ForumSession session, LocalCatalog catalog, Installation item, ForumGrant? limited,
    Gesture intent)
{
    private readonly Dictionary<Guid, VisiblePost> _observed = [];
    private int _requests;
    private Guid[]? _save;
    private string? _body;
    private long? _observedRevision;
    private bool _pick;
    private bool _done;

    private Approval Demand(string permission)
    {
        var grant = catalog.Require(item);
        if (!grant.Has(permission) || grant.Device != session.Identity.Device ||
            grant.Parent != session.Primary.Id || permission != Manifest.Storage && limited?.Can(permission) != true)
            throw new UnauthorizedAccessException();
        return grant;
    }

    private void Charge()
    {
        if (++_requests > Limits.Calls) throw new InvalidOperationException("Site request budget exhausted.");
    }

    internal async Task<byte[]?> RequestAsync(byte[] action, CancellationToken token)
    {
        token.ThrowIfCancellationRequested();
        if (action.Length is < 1 or > Limits.Message || _done) throw new InvalidDataException();
        switch (action[0])
        {
            case 0 when action.Length == 1:
                break;
            case 1 when action.Length == 1:
                return GuestProtocol.Posts(await SearchAsync(token));
            case 2:
                Demand(Manifest.Storage);
                Demand(Permissions.CampusRead);
                _save = GuestProtocol.References(action, _observed);
                break;
            case 3 when action.Length == 1:
                Demand(Permissions.MineRead);
                var original = await OwnAsync(limited!, token);
                _observedRevision = original.Revision;
                return GuestProtocol.Own(original);
            case 4:
                Demand(Permissions.MineWrite);
                if (intent.MyPost == null || action.Length is < 2 or > 80001) throw new UnauthorizedAccessException();
                _body = GuestProtocol.Utf8.GetString(action, 1, action.Length - 1);
                break;
            case 5 when action.Length == 1:
                Demand(Permissions.FilesWrite);
                _pick = true;
                break;
            case 6 when action.Length == 1:
                return GuestProtocol.Posts(await ReopenAsync(token));
            default:
                throw new UnauthorizedAccessException();
        }
        _done = true;
        return null;
    }

    private async Task<VisiblePost[]> SearchAsync(CancellationToken token)
    {
        var access = Demand(Permissions.CampusRead);
        if (string.IsNullOrWhiteSpace(intent.Tag)) throw new ArgumentException(nameof(intent.Tag));
        Charge();
        var page = await limited!.UseAsync((api, ct) => api.SearchAsync(access.Board, limit: 15,
            keyword: string.IsNullOrWhiteSpace(intent.Keyword) ? null : intent.Keyword,
            tag: intent.Tag, cancellationToken: ct), token);
        Demand(Permissions.CampusRead);
        var result = new List<VisiblePost>();
        foreach (var row in page.Items)
        {
            if (row.Board.Id != access.Board || row.Visibility != "members" || row.Id == Guid.Empty)
                throw new InvalidDataException();
            var post = new VisiblePost(row.Id, row.Revision, row.Title);
            _observed[row.Id] = post;
            result.Add(post);
        }
        return result.ToArray();
    }

    internal async Task<VisiblePost[]> ReopenAsync(CancellationToken token)
    {
        var access = Demand(Permissions.CampusRead);
        Demand(Manifest.Storage);
        List<VisiblePost> rows = [];
        foreach (var id in catalog.References(item))
        {
            Charge();
            try
            {
                var row = await limited!.UseAsync((api, ct) => api.CampusPostAsync(id, ct), token);
                Demand(Permissions.CampusRead);
                if (row.Id != id || row.Board.Id != access.Board || row.Visibility != "members")
                    throw new InvalidDataException();
                var post = new VisiblePost(row.Id, row.Revision, row.Title);
                _observed[row.Id] = post;
                rows.Add(post);
            }
            catch (PersonalApiException e) when (e.Status == 404) { }
        }
        return rows.ToArray();
    }

    private async Task<PostDetail> OwnAsync(ForumGrant authority, CancellationToken token)
    {
        if (intent.MyPost is not Guid target || target == Guid.Empty || !authority.Can(Permissions.MineRead))
            throw new UnauthorizedAccessException();
        Charge();
        var current = await authority.UseAsync((api, ct) => api.MyPostAsync(target, ct), token);
        if (current.Id != target || current.Board.Id != catalog.Require(item).Board || current.Kind != "post" ||
            current.Archived) throw new UnauthorizedAccessException();
        return current;
    }

    internal async Task<PluginResult> CompleteAsync(WorkerMetrics metrics, Confirm confirm,
        Func<CancellationToken, Task<string?>> choose, CancellationToken ct)
    {
        ct.ThrowIfCancellationRequested();
        if (!_done) throw new InvalidDataException();
        catalog.Require(item);

        async Task<bool> ReviewChange(Review review, CancellationToken token)
        {
            catalog.Require(item);
            bool ok = await confirm(review with { Action = $"{item.Id} 申请{review.Action}" }, token);
            token.ThrowIfCancellationRequested();
            catalog.Require(item);
            return ok;
        }

        var cancelled = new PluginResult("本次操作未提交。", [], metrics);
        if (_save != null)
        {
            var rows = _save.Select(id => _observed[id]).ToArray();
            var review = new Review(session.Identity, "替换本机收藏", "只保存当前插件的帖子编号。再次查看时会重新核对访问范围。",
                "", string.Join("\n", rows.Select(x => $"{x.Title}  ·  {x.Id:D}")));
            if (!await ReviewChange(review, ct)) return cancelled;
            catalog.SaveReferences(item, _save);
            return new PluginResult($"已保存 {rows.Length} 条站内引用。", rows, metrics);
        }
        if (_body != null)
        {
            Demand(Permissions.MineWrite);
            // The built-in editor can retrieve the original for a human diff.
            // The worker has already exited and never receives that response.
            var current = await OwnAsync(session.Primary, ct);
            if (_observedRevision != null && current.Revision != _observedRevision)
                throw new InvalidOperationException("Post changed during this invocation.");
            var edit = PostDraft.From(current) with { Body = _body };
            var saved = await PostEditor.SubmitAsync(session, edit, ReviewChange, ct, limited!);
            return saved == null ? cancelled : new PluginResult($"已提交修订 {saved.Revision}。", [], metrics);
        }
        if (_pick)
        {
            Demand(Permissions.FilesWrite);
            string? path = await choose(ct);
            if (path == null) return cancelled;
            Demand(Permissions.FilesWrite);
            var upload = await DocumentEditor.UploadFileAsync(session, path, null, null, ReviewChange, ct, limited!);
            return upload == null ? cancelled : new PluginResult("已上传选定的独立原件。", [], metrics);
        }
        return new PluginResult("命令执行完毕。", _observed.Values.ToArray(), metrics);
    }
}
