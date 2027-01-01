using CampusOS.Client.Forum;
using CampusOS.Client.Models;
using CampusOS.Client.Vault;

internal static partial class ModelChecks
{
    private const string Key = "fake-local-secret";
    private const string Content = "只发送选中文字。\n第二行 👩‍💻。";
    private const string Source = "本地来源 123";
    private static Task<bool> Accept<T>(T _, CancellationToken ct) => Task.FromResult(true);
    private static Task<bool> Decline<T>(T _, CancellationToken ct) => Task.FromResult(false);

    private static async Task Reject(ModelFailure reason, Func<Task> action)
    {
        try { await action(); }
        catch (ModelException ex)
        {
            True(ex.Failure == reason && ex.InnerException == null && ex.Message == reason.ToString());
            return;
        }
        throw new InvalidOperationException($"Expected model error {reason}");
    }

    internal static async Task RunAsync()
    {
        using var area = new TestArea();
        using var forum = new ModelProbe();
        using var provider = new ModelProbe();
        using var session = new CancellationTokenSource();
        var origin = new Uri(forum.Origin);
        var id = new ProfileId(origin, Guid.NewGuid(), Guid.NewGuid());
        var vault = area.Open(id);
        var models = new PersonalModels(vault, origin, session.Token);
        var initial = new ModelSettings("本机", provider.Endpoint, "my-model:2", ModelUse.Summarize | ModelUse.Rewrite);
        Task<Connection?> Save(ModelSettings settings, string key = Key) =>
            models.ConfigureAsync(null, settings, key, Accept, default);

        foreach (string endpoint in new[] {
            "http://model.invalid/v1/chat/completions", "http://localhost:8080/v1/chat/completions",
            "http://127.1:80/chat/completions", "http://127.0.0.1/chat/completions",
            "http://[::1%251]:9090/v1/chat/completions", "https://user:pass@model.invalid/v1/chat/completions",
            "https://model.invalid/%2F/chat/completions", "https://model.invalid/../chat/completions",
            "https://model.invalid./v1/chat/completions", "ftp://model.invalid/v1/chat/completions",
            "https://model.invalid/api/personal/v1", "file:///v1/chat/completions", forum.Endpoint,
            provider.Endpoint + "?secret=bad", provider.Endpoint + "#bad", provider.Endpoint + "\n"
        })
            await Reject(ModelFailure.Destination, () => Save(initial with { Endpoint = endpoint }));
        True(Rules.Validate(initial with { Endpoint = "http://[::1]:9000/v1/chat/completions" }, origin).IsLoopback);
        var remote = initial with { Endpoint = "https://model.invalid/service/v1/chat/completions" };
        await Reject(ModelFailure.Credential, () => Save(remote, ""));
        foreach (string invalid in new[] { "cosd1_test", "cosa1_test", "secret\r\nX-Key: unsafe", "Bearer fake", new string('a', 2049) })
            await Reject(ModelFailure.Credential, () => Save(initial, invalid));
        await Reject(ModelFailure.Settings, () => Save(initial with { Uses = 0 }));
        await Reject(ModelFailure.Settings, () => Save(initial with { Model = "new\nmodel" }));
        await Reject(ModelFailure.Settings, () => Save(initial with { Alias = "name\u202ename" }));
        True(await models.ConfigureAsync(null, remote, Key, Decline, default) == null);
        True(vault.List(Slot.ModelSettings).Count == 0 && vault.List(Slot.ModelSecret).Count == 0);
        var selected = (await Save(initial))!;
        True(selected.Authenticated && !selected.ToString().Contains(Key) && models.List().Single() == selected);
        await Reject(ModelFailure.Settings, () => Save(initial));
        var other = new PersonalModels(area.Open(new ProfileId(origin, Guid.NewGuid(), id.Member)), origin, default);
        True(other.List().Length == 0);
        await Reject(ModelFailure.Stale, () => other.CompleteAsync(selected, ModelUse.Summarize, Source, Content, Accept, default));
        foreach (var text in new[] { "", "\t", "a\0b", "a\ud800b", "cosd1_example", "example cosa1_key", new string('x', 20001) })
            await Reject(ModelFailure.Input, () => models.CompleteAsync(selected, ModelUse.Rewrite, Source, text, Accept, default));
        True(await models.CompleteAsync(selected, ModelUse.Summarize, Source, Content, Decline, default) == null);
        True(!provider.Pending && !forum.Pending);
        await RoundTrip(models, provider, selected, Key, ModelUse.Summarize);
        await Errors(models, selected, provider, forum, vault, origin);
        await CheckStorage(area, models, vault, selected, provider);

        Connection? changed = null;
        await Reject(ModelFailure.Stale, () => models.CompleteAsync(selected, ModelUse.Rewrite, Source, Content, async (_, ct) =>
        {
            changed = await models.ConfigureAsync(selected, initial with { Uses = ModelUse.Rewrite }, "", Accept, ct);
            return true;
        }, default));
        True(!provider.Pending && vault.List(Slot.ModelSecret).Count == 0 && !changed!.Authenticated);
        await Reject(ModelFailure.Settings, () => models.CompleteAsync(changed!, ModelUse.Summarize, Source, Content, Accept, default));
        await RoundTrip(models, provider, changed!, "", ModelUse.Rewrite);
        var savedRemote = (await models.ConfigureAsync(changed, remote, Key, Accept, default))!;
        True(vault.List(Slot.ModelSecret).Single() == savedRemote.Revision);
        models.Remove(savedRemote);
        True(vault.List(Slot.ModelSecret).Count == 0 && models.List().Length == 0);
        var live = (await Save(initial))!;
        await Interrupt(models, live, provider, session);
        True(!forum.Pending && !provider.Pending);
        Throws<OperationCanceledException>(() => models.List());
        Console.WriteLine("Model preview, credential separation, partial record failure, cancellation and response bounds passed");
    }

    private static async Task RoundTrip(PersonalModels models, ModelProbe provider, Connection current,
        string key, ModelUse use)
    {
        ModelPreview? consent = null;
        var result = ModelProbe.Answer("仅为草稿 <b>保留纯文字</b>")
            .Replace("\"choices\":", "\"usage\":{\"total_tokens\":27},\"choices\":")
            .Replace("\"role\":", "\"tool_calls\":[],\"function_call\":null,\"role\":");
        var serve = provider.RespondAsync(key, () => consent!, result);
        var response = await models.CompleteAsync(current, use, Source, Content, (preview, ct) =>
        {
            True(!provider.Pending && consent == null && preview.Target == current && preview.Text == Content &&
                preview.Source == Source && preview.Use == use && !preview.ToString().Contains(Key));
            consent = preview;
            return Task.FromResult(true);
        }, default);
        await serve;
        True(response == "仅为草稿 <b>保留纯文字</b>" && consent != null);
    }

    private static async Task Errors(PersonalModels models, Connection saved, ModelProbe provider, ModelProbe forum,
        ProfileStore store, Uri origin)
    {
        const string duplicate = """{"choices":[{"message":{"role":"assistant","content":"x","content":"y"},"finish_reason":"stop"}]}""";
        const string unsafeTool = """{"choices":[{"message":{"role":"assistant","content":"run","tool_calls":[{}]},"finish_reason":"stop"}]}""";
        const string noRole = """{"choices":[{"message":{"content":"unknown author"},"finish_reason":"stop"}]}""";
        const string noFinish = """{"choices":[{"message":{"role":"assistant","content":"partial"}}]}""";
        foreach (var (status, response, failure) in new[] {
            (307, Key, ModelFailure.Redirect), (401, Key, ModelFailure.Rejected), (429, Key, ModelFailure.Rejected),
            (200, Key, ModelFailure.InvalidResponse), (200, "{}", ModelFailure.InvalidResponse),
            (200, duplicate, ModelFailure.InvalidResponse), (200, unsafeTool, ModelFailure.InvalidResponse),
            (200, noRole, ModelFailure.InvalidResponse), (200, noFinish, ModelFailure.InvalidResponse),
            (200, unsafeTool.Replace("tool_calls", "Tool_Calls"), ModelFailure.InvalidResponse),
            (200, ModelProbe.Answer("hidden\u061cmark"), ModelFailure.InvalidResponse),
            (200, ModelProbe.Answer("Bearer CoSa1_marker"), ModelFailure.InvalidResponse),
            (200, ModelProbe.Answer(Key), ModelFailure.InvalidResponse),
            (200, ModelProbe.Answer(new string('b', 20001)), ModelFailure.InvalidResponse),
            (200, new string('x', 512 * 1024 + 1), ModelFailure.InvalidResponse)
        })
        {
            ModelPreview? consent = null;
            var serve = provider.RespondAsync(Key, () => consent!, response, status, $"Location: {forum.Endpoint}\r\n",
                partialBody: response.Length > 512 * 1024);
            await Reject(failure, () => models.CompleteAsync(saved, ModelUse.Rewrite, Source, Content,
                (p, ct) => { consent = p; return Task.FromResult(true); }, default));
            await serve;
            True(!forum.Pending && !provider.Pending);
        }
        await Interrupt(new PersonalModels(store, origin, default, TimeSpan.FromMilliseconds(850)), saved, provider, null);
        using var stop = new CancellationTokenSource();
        await Interrupt(models, saved, provider, stop, stop.Token);
    }

    private static async Task Interrupt(PersonalModels models, Connection saved, ModelProbe provider,
        CancellationTokenSource? cancel, CancellationToken ct = default)
    {
        ModelPreview? preview = null;
        var headers = new TaskCompletionSource(TaskCreationOptions.RunContinuationsAsynchronously);
        var release = new TaskCompletionSource(TaskCreationOptions.RunContinuationsAsynchronously);
        var serve = provider.RespondAsync(Key, () => preview!, ModelProbe.Answer("迟到结果"),
            arrived: headers, hold: release.Task, partialBody: true);
        try
        {
            var request = models.CompleteAsync(saved, ModelUse.Summarize, Source, Content,
                (p, t) => { preview = p; return Task.FromResult(true); }, ct);
            await headers.Task.WaitAsync(TimeSpan.FromSeconds(5));
            if (cancel == null) await Reject(ModelFailure.Timeout, () => request);
            else
            {
                cancel.Cancel();
                await ThrowsAsync<OperationCanceledException>(() => request);
            }
        }
        finally { release.TrySetResult(); await serve; }
    }

    internal static async Task WithForum(ForumSession session, ForumSession other)
    {
        using var provider = new ModelProbe();
        var models = new PersonalModels(session.Vault, session.Identity.Origin, session.Lifetime);
        var current = await models.ConfigureAsync(null, new ModelSettings("本站账号私有", provider.Endpoint,
            "mock", ModelUse.Rewrite), Key, Accept, default);
        True(current != null && other.Vault.List(Slot.ModelSettings).Count == 0);
        await RoundTrip(models, provider, current!, Key, ModelUse.Rewrite);
        models.Remove(current!);
    }
}
