using System.Diagnostics;
using System.Text.Json;
using CampusOS.Client.Forum;
using CampusOS.Client.Forum.Editing;
using CampusOS.Client.Vault;
using CampusOS.Personal;

internal static partial class ForumTests
{
    private static Task<bool> Approve(Review review, CancellationToken ct)
    {
        ct.ThrowIfCancellationRequested();
        True(review.Author.Account != Guid.Empty && review.Target.Length > 0 && review.After.Length > 0);
        return Task.FromResult(true);
    }

    internal static async Task<int> RunAsync(bool declineOnly = false)
    {
        try
        {
            using var data = await JsonDocument.ParseAsync(Console.OpenStandardInput());
            using var area = new TestArea();
            var accounts = new Accounts(PersonalSite.ForLocalTesting, area.Open,
                () => ProfileStore.Discover(area.Root, area));
            var items = data.RootElement.EnumerateArray().ToArray();
            True(items.Length == 4);
            async Task<ForumSession?> Import(int index, bool approve, CancellationTokenSource? cancel = null)
            {
                var origin = new Uri(items[index].GetProperty("origin").GetString()!);
                string key = items[index].GetProperty("key").GetString()!;
                bool shown = false;
                var result = await accounts.ImportAsync(origin, $"账户 {index}", key, (review, ct) =>
                {
                    True(!shown && review.Origin == origin && review.Alias == $"账户 {index}");
                    True(!review.ToString().Contains(key) && !review.ToString().Contains("cosd1_"));
                    True(review.Access.Actions.Contains("浏览校园帖子") && review.Access.Actions.Contains("修改昵称与简介"));
                    True(review.Access.Creation == "新建帖子　允许\n新建独立原件　允许\n新建文档　允许");
                    True(review.Access.Ranges == "版块　指定 1 项\n独立原件　全部\n文档　全部");
                    True(review.Access.Identifiers == "版块编号\n" + items[index].GetProperty("board").GetString());
                    shown = true;
                    cancel?.Cancel();
                    return Task.FromResult(approve);
                }, cancel?.Token ?? default);
                True(shown);
                return result;
            }
            if (declineOnly)
            {
                foreach (int index in new[] { 0, 1, 2, 3 })
                    True(await Import(index, false) == null);
                using var cancel = new CancellationTokenSource();
                await ThrowsAsync<OperationCanceledException>(() => Import(0, true, cancel));
                True(!Directory.EnumerateFileSystemEntries(area.Root).Any());
                Console.WriteLine("DESKTOP_REVIEW_OK");
                return 0;
            }
            async Task<ForumSession> Login(int index) =>
                await Import(index, true) ?? throw new InvalidOperationException();
            using var first = await Login(0);
            var bookmark = first.Account;
            var localId = Guid.NewGuid();
            first.Vault.Save(Slot.PostDraft, localId, "草稿甲");
            var wait = new TaskCompletionSource(TaskCreationOptions.RunContinuationsAsynchronously);
            var late = first.Primary.UseAsync(async (_, token) =>
            {
                wait.SetResult();
                await Task.Delay(Timeout.InfiniteTimeSpan, token);
                return 1;
            }, default);
            await wait.Task;
            first.Dispose();
            await ThrowsAsync<OperationCanceledException>(() => late);
            True(accounts.OpenDrafts(bookmark).Load<string>(Slot.PostDraft, localId) == "草稿甲");
            using var second = await Login(1);
            True(bookmark.Identity.Site == second.Identity.Site && bookmark.Identity.Account != second.Identity.Account);
            True(second.Vault.Load<string>(Slot.PostDraft, localId) == null);
            second.Vault.Save(Slot.PostDraft, localId, "草稿乙");

            using var third = await Login(2);
            True(bookmark.Identity.Site != third.Identity.Site && bookmark.Identity.Origin != third.Identity.Origin);
            True(third.Vault.Load<string>(Slot.PostDraft, localId) == null && accounts.Known().Count == 3);
            True(await Import(0, false) == null);
            True(accounts.Known().Contains(bookmark) && first.Vault.List(Slot.Device).Single() == bookmark.KeyRevision);
            area.FailNextWrite = Slot.Connection;
            await ThrowsAsync<IOException>(() => Login(0));
            True(first.Vault.List(Slot.Device).Count == 1 && accounts.Known().Contains(bookmark));
            using var restored = await accounts.ReopenAsync(accounts.Known().Single(a => a == bookmark), default);
            True(restored.Vault.Load<string>(Slot.PostDraft, localId) == "草稿甲" &&
                second.Vault.Load<string>(Slot.PostDraft, localId) == "草稿乙");
            await Posts(restored, second);
            await Library(restored, area.Root);
            await PluginScenarios.RunAsync(restored, area.Root);
            await PluginScenarios.DevicesAsync(restored, () => Login(3), area);
            await ModelChecks.WithForum(restored, second);
            var profile = await restored.Primary.UseAsync((api, ct) => api.ProfileAsync(ct), default);
            var updated = await ProfileEditor.SaveAsync(restored, profile, profile.DisplayName, "来自本机测试", Approve, default);
            True(updated!.Revision == profile.Revision + 1);
            True((await restored.DisconnectAsync(false, default)).Revoked);
            await ThrowsAsync<InvalidDataException>(() => accounts.ReopenAsync(bookmark, default));
            True(restored.Vault.Load<string>(Slot.PostDraft, localId) == "草稿甲");
            True((await second.DisconnectAsync(true, default)).Revoked);
            True(second.Vault.Load<string>(Slot.PostDraft, localId) == null);
            var offline = await third.DisconnectAsync(false, new CancellationToken(true));
            True(!offline.Revoked && offline.AccountSecurity.AbsolutePath == "/account/devices");
            True(accounts.Known().Count == 0 && third.Vault.List(Slot.Device).Count == 0);
            Console.WriteLine("DESKTOP_FORUM_OK");
            return 0;
        }
        catch (Exception e)
        {
            // Only location and a whitelisted code, never the fixture or returned data.
            Console.Error.WriteLine(e.GetType().Name + " " + (e is PersonalApiException api ? api.Code : "") +
                " lines " + string.Join(',', new StackTrace(e, true).GetFrames().Select(f => f.GetFileLineNumber()).Take(12)));
            return 1;
        }
    }

    private static async Task Posts(ForumSession own, ForumSession second)
    {
        var board = (await own.Primary.UseAsync((api, ct) => api.BoardsAsync(cancellationToken: ct), default)).Items.Single();
        var results = await own.Primary.UseAsync((api, ct) =>
            api.SearchAsync(board.Id, keyword: "自习室", tag: "校园", cancellationToken: ct), default);
        True(results.Items.Length == 1);
        var draft = PostDraft.New(board).Revise("桌面写作", "草稿\n测试", "本地保留的原文", "owner");
        True(await PostEditor.SubmitAsync(own, draft, (_, _) => Task.FromResult(false), default) == null);
        var before = await own.Primary.UseAsync((api, ct) => api.MyPostsAsync(tag: "草稿", cancellationToken: ct), default);
        True(before.Items.Length == 0);
        own.Vault.Save(Slot.PostDraft, draft.LocalId, draft);
        True(own.Vault.Load<PostDraft>(Slot.PostDraft, draft.LocalId) == draft);
        var posted = (await PostEditor.SubmitAsync(own, draft, Approve, default))!;
        var repeat = await PostEditor.SubmitAsync(own, draft, Approve, default);
        True(repeat!.Id == posted.Id && repeat.Revision == posted.Revision);
        await ThrowsAsync<PersonalApiException>(() =>
            second.Primary.UseAsync((api, ct) => api.MyPostAsync(posted.Id, ct), default));
        var original = await own.Primary.UseAsync((api, ct) => api.MyPostAsync(posted.Id, ct), default);
        var edit = PostDraft.From(original).Revise("编辑稿", "更新", "草稿正文", "owner");
        async Task<bool> CompetingSave(Review preview, CancellationToken ct)
        {
            True(preview.Before.Contains(original.Body) && preview.After.Contains(edit.Body));
            await own.Primary.UseAsync((api, token) => api.EditPostAsync(posted.Id, new PostPatch
            {
                CommandId = Guid.NewGuid(), ExpectedRevision = posted.Revision, Body = "先保存的版本"
            }, token), ct);
            return true;
        }
        try { await PostEditor.SubmitAsync(own, edit, CompetingSave, default); throw new InvalidDataException(); }
        catch (RevisionConflict conflict)
        {
            True(conflict.Comparison.Before.Contains("先保存的版本") && conflict.Comparison.After.Contains(edit.Body));
        }
        await ThrowsAsync<RevisionConflict>(() => PostEditor.SubmitAsync(own, edit, Approve, default));
        var separate = (await PostEditor.SubmitAsync(own, edit.SaveAsNew(), Approve, default))!;
        True(separate.Id != posted.Id);
    }

    private static async Task Library(ForumSession owner, string folder)
    {
        var doc = DocumentDraft.New("个人文档", "原件\n");
        doc = await WithReleasedReservation(owner, doc);
        var created = (await DocumentEditor.SaveTextAsync(owner, doc, Approve, default))!;
        var replay = await DocumentEditor.SaveTextAsync(owner, doc, Approve, default);
        True(replay != null && replay.Id == created.Id && replay.Revision == created.Revision);
        Task<DocumentInfo> Current() => owner.Primary.UseAsync((api, token) => api.DocumentAsync(created.Id, token), default);
        var initial = await Current();
        string text = await Downloads.ReadTextAsync(owner.Primary, FileTarget.Of(initial), default);
        True(text == doc.Body);
        var edit = DocumentDraft.From(initial, text).Revise(initial.Title, "版本二\n");
        owner.Vault.Save(Slot.DocumentDraft, edit.LocalId, edit);
        True(owner.Vault.Load<DocumentDraft>(Slot.DocumentDraft, edit.LocalId) == edit);
        edit = await WithReleasedReservation(owner, edit);
        True((await Current()).Revision == initial.Revision);
        var two = (await DocumentEditor.SaveTextAsync(owner, edit, Approve, default))!;
        True(two.Revision > created.Revision);
        await ThrowsAsync<RevisionConflict>(() => DocumentEditor.SaveTextAsync(owner, edit, Approve, default));
        var destination = Path.Combine(folder, "download.txt");
        File.WriteAllText(destination, "保持旧内容");
        await ThrowsAsync<PersonalApiException>(() =>
            Downloads.SaveAsync(owner, FileTarget.Of(initial), destination, true, default));
        True(File.ReadAllText(destination) == "保持旧内容" && Directory.GetFiles(folder, "*.part").Length == 0);
        var second = await Current();
        var target = FileTarget.Of(second);
        await ThrowsAsync<InvalidDataException>(() =>
            Downloads.SaveAsync(owner, target with { Size = target.Size + 1 }, destination, true, default));
        True(File.ReadAllText(destination) == "保持旧内容" && Directory.GetFiles(folder, "*.part").Length == 0);
        await Downloads.SaveAsync(owner, target, destination, true, default);
        True(File.ReadAllText(destination) == edit.Body);
        var renamed = (await DocumentEditor.RenameAsync(owner, second, "新标题", Approve, default))!;
        True((await Current()).Revision == renamed.Revision);
        File.WriteAllText(destination, "独立文件");
        var single = (await DocumentEditor.UploadFileAsync(owner, destination, null, null, Approve, default))!;
        var original = await owner.Primary.UseAsync((api, ct) => api.FileAsync(single.Id, ct), default);
        True(await Downloads.ReadTextAsync(owner.Primary, FileTarget.Of(original), default) == "独立文件");
        File.WriteAllText(destination, "完整替换");
        await DocumentEditor.UploadFileAsync(owner, destination, await Current(), null, Approve, default);
        True(await Downloads.ReadTextAsync(owner.Primary, FileTarget.Of(await Current()), default) == "完整替换");
    }
}
