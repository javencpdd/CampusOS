using CampusOS.Client.Forum;
using CampusOS.Client.Forum.Editing;
using CampusOS.Personal;
using CampusOS.Client.Models;
using CampusOS.Client.Vault;
using static ReadingFixture;

internal static class ReadingChecks
{
    internal static async Task<int> RunAsync()
    {
        using var timeout = new CancellationTokenSource(TimeSpan.FromSeconds(30));
        var ct = timeout.Token;
        using var area = new TestArea();
        var accounts = new Accounts(PersonalSite.ForLocalTesting, area.Open, () => ProfileStore.Discover(area.Root, area));
        using var session = await SiteSession.Connect(accounts, ct);
        using var provider = new ModelProbe();
        var api = session.Primary;
        var boards = await api.UseAsync((client, t) => client.BoardsAsync(cancellationToken: t), ct);
        var tags = await api.UseAsync((client, t) => client.TagsAsync(cancellationToken: t), ct);
        var posts = await api.UseAsync((client, t) => client.SearchAsync(boards.Items.Single().Id,
            tag: tags.Items.Single(), cancellationToken: t), ct);
        var post = await api.UseAsync((client, t) => client.CampusPostAsync(posts.Items.Single().Id, t), ct);
        True(post.Body == Body);
        var models = new PersonalModels(session.Vault, session.Identity.Origin, session.Lifetime);
        var settings = new ModelSettings("本机演练", provider.Endpoint, "example", ModelUse.Summarize);
        var connection = (await models.ConfigureAsync(null, settings, "", (_, _) => Task.FromResult(true), ct))!;
        var expected = new ModelPreview(connection, ModelUse.Summarize, "帖子 " + post.Id, Instruction, Selection);
        foreach (bool approve in new[] { false, true })
        {
            bool reviewed = false;
            var send = approve ? provider.RespondAsync("", () => expected, ModelProbe.Answer(Summary)) : Task.CompletedTask;
            var result = await models.CompleteAsync(connection, expected.Use, expected.Source, post.Body[2..], (preview, _) =>
            {
                True(preview == expected && !reviewed && !provider.Pending);
                reviewed = true;
                return Task.FromResult(approve);
            }, ct);
            await send;
            True(reviewed && result == (approve ? Summary : null));
            NoDraft(session, provider);
        }
        var copy = DocumentDraft.New("阅读摘要", Edited);
        session.Vault.Save(Slot.DocumentDraft, copy.LocalId, copy);
        await Finish(session, provider, ct);
        var list = accounts.LocalAccounts();
        True(list.Connected.Length == 0 && list.Offline.Length == 1 && list.Unreadable == 0);
        var drafts = new LocalDrafts(list.Offline.Single().Vault);
        var saved = drafts.List(ct).Items.Single();
        True(drafts.Document(saved.Id).Body == Edited && !provider.Pending);
        return 0;
    }
}
