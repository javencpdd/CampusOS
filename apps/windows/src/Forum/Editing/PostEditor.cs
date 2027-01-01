using CampusOS.Client.Vault;
using CampusOS.Personal;

namespace CampusOS.Client.Forum.Editing;

// Source text stays in the local vault. Every change gets a new command ID.
// An explicit retry of an unchanged draft keeps its original command ID.
public sealed record PostDraft(Guid LocalId, Guid CommandId, Guid? PostId, long Revision, Guid BoardId,
    string BoardName, string Visibility, string Title, string TagLines, string Body)
{
    public static PostDraft New(Board board) =>
        new(Guid.NewGuid(), Guid.NewGuid(), null, 0, board.Id, board.Name, "owner", "", "", "");

    public static PostDraft From(PostDetail post)
    {
        if (post.Kind != "post" || post.Archived) throw new InvalidOperationException("Read-only post.");
        return new PostDraft(Guid.NewGuid(), Guid.NewGuid(), post.Id, post.Revision, post.Board.Id, post.Board.Name,
            post.Visibility, post.Title, string.Join('\n', post.Tags), post.Body);
    }

    public PostDraft Revise(string title, string tags, string body, string visibility)
    {
        if (PostId != null && visibility != Visibility) throw new InvalidOperationException();
        var next = this with { Title = title, TagLines = tags, Body = body, Visibility = visibility };
        return next == this ? this : next with { CommandId = Guid.NewGuid() };
    }

    public PostDraft SaveAsNew() => this with
    {
        LocalId = Guid.NewGuid(), CommandId = Guid.NewGuid(), PostId = null, Revision = 0, Visibility = "owner"
    };

    public string[] Tags() => TagLines.Split(['\n', '\r'], StringSplitOptions.RemoveEmptyEntries | StringSplitOptions.TrimEntries);
    public string Description() => $"{Title}\n{string.Join("   ", Tags().Select(t => "#" + t))}\n\n{Body}";
}

public static class PostEditor
{
    public static async Task<ResourceVersion?> SubmitAsync(ForumSession session, PostDraft draft, Confirm confirm,
        CancellationToken ct, ForumGrant? writer = null)
    {
        writer ??= session.Primary;
        if (writer.Identity != session.Identity || !writer.Can(Permissions.MineWrite) ||
            draft.PostId == null && !writer.Scope.Resources.CreatePosts) throw new UnauthorizedAccessException();
        string[] tags = draft.Tags();
        if (draft.BoardId == Guid.Empty || draft.CommandId == Guid.Empty || string.IsNullOrWhiteSpace(draft.Title) ||
            draft.Title.Length > 160 || string.IsNullOrWhiteSpace(draft.Body) || draft.Body.Length > 20000 ||
            draft.Visibility is not ("owner" or "members") || tags.Length > 5 ||
            tags.Any(tag => tag.Length > 24)) throw new ArgumentException("Check title, text and tags.");
        using var stop = CancellationTokenSource.CreateLinkedTokenSource(session.Lifetime, ct);
        string visibility = draft.Visibility == "owner" ? "仅本人" : "全站成员";
        var review = new Review(session.Identity, draft.PostId == null ? "发布普通帖" : "修改本人普通帖",
            $"{draft.BoardName}  ·  {visibility}  ·  {draft.BoardId:D}", "", draft.Description());
        if (draft.PostId is Guid id)
        {
            var current = await ReadCurrent(session, id, stop.Token);
            review = review with
            {
                Target = $"{current.Board.Name}  ·  {visibility}  ·  帖子 {id:D}  ·  修订 {current.Revision}",
                Before = PostDraft.From(current).Description()
            };
            if (current.Board.Id != draft.BoardId || current.Visibility != draft.Visibility)
                throw new UnauthorizedAccessException();
            if (current.Revision != draft.Revision) throw new RevisionConflict(review, current.Revision);
        }
        if (!await confirm(review, stop.Token)) return null;
        stop.Token.ThrowIfCancellationRequested();
        try
        {
            return await writer.UseAsync((api, token) => draft.PostId is Guid target
                ? api.EditPostAsync(target, new PostPatch
                {
                    CommandId = draft.CommandId, ExpectedRevision = draft.Revision,
                    Title = draft.Title, Tags = tags, Body = draft.Body
                }, token)
                : api.PublishAsync(new NewPost
                {
                    CommandId = draft.CommandId, BoardId = draft.BoardId, Visibility = draft.Visibility,
                    Title = draft.Title, Tags = tags, Body = draft.Body
                }, token), stop.Token);
        }
        catch (PersonalApiException error) when (error.Status == 409 && draft.PostId.HasValue)
        {
            var latest = await ReadCurrent(session, draft.PostId.Value, stop.Token);
            if (latest.Revision == draft.Revision) throw;
            throw new RevisionConflict(review with
            {
                Before = PostDraft.From(latest).Description(),
                Target = $"帖子 {latest.Id:D}  ·  当前修订 {latest.Revision}"
            }, latest.Revision);
        }
    }

    private static Task<PostDetail> ReadCurrent(ForumSession session, Guid id, CancellationToken ct)
    {
        if (!session.Primary.Can(Permissions.MineRead)) throw new UnauthorizedAccessException();
        return session.Primary.UseAsync((api, token) => api.MyPostAsync(id, token), ct);
    }
}
