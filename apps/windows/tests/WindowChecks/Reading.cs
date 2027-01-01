using System.IO;
using System.Windows;
using System.Windows.Automation.Peers;
using System.Windows.Automation.Provider;
using System.Windows.Controls;
using System.Windows.Threading;
using CampusOS.Client.Desktop;
using CampusOS.Client.Desktop.Views;
using CampusOS.Client.Models;
using CampusOS.Client.Vault;
using static ReadingFixture;

internal static partial class Program
{
    // UI Automation calls Button.OnClick including the built-in IsCancel command.
    // Raising a routed Click event directly bypasses that command.
    private static void InvokeButton(Button button)
    {
        if (!button.IsVisible || !button.IsEnabled) throw new InvalidOperationException("Button unavailable");
        var peer = UIElementAutomationPeer.CreatePeerForElement(button);
        if (peer?.GetPattern(PatternInterface.Invoke) is not IInvokeProvider invoke)
            throw new InvalidOperationException("Missing button invocation");
        invoke.Invoke();
    }

    private sealed record ReadingCounts(int Declined, int Approved, int LocalDrafts);

    private static ReadingCounts CheckReading(MainWindow window, string directory)
    {
        var frame = new DispatcherFrame();
        var run = window.Dispatcher.InvokeAsync(async () =>
        {
            using var limit = new CancellationTokenSource(TimeSpan.FromSeconds(60));
            try { return await ReadAndSave(window, directory, limit.Token); }
            finally
            {
                foreach (var dialog in window.OwnedWindows.OfType<ReviewWindow>().ToArray()) dialog.Close();
                frame.Continue = false;
            }
        }).Task.Unwrap();
        Dispatcher.PushFrame(frame);
        return run.GetAwaiter().GetResult();
    }

    private static async Task WaitFor(Func<bool> condition, CancellationToken token)
    {
        while (!condition()) await Task.Delay(20, token);
        await Dispatcher.Yield(DispatcherPriority.ApplicationIdle);
        token.ThrowIfCancellationRequested();
    }

    private static async Task<ReviewWindow> Review(MainWindow window, string title, CancellationToken ct)
    {
        ReviewWindow? Current() => window.OwnedWindows.OfType<ReviewWindow>().SingleOrDefault(d => d.IsVisible);
        await WaitFor(() => Current()?.IsLoaded == true, ct);
        var dialog = Current()!;
        if (dialog.Title != title || !dialog.Decline.IsKeyboardFocusWithin)
            throw new InvalidOperationException("Unexpected review or default action");
        return dialog;
    }

    private static async Task CheckPartialInventory(MainWindow window, ProfileStore vault, string directory, CancellationToken ct)
    {
        var damaged = Guid.NewGuid();
        vault.Save(Slot.PluginRegistration, damaged, new { invalid = true });
        vault.Save(Slot.Revocation, damaged, new { invalid = true });
        if (!window.Go("插件") || window.Workspace.Content is not PluginPage plugins)
            throw new InvalidOperationException();
        await WaitFor(() => plugins.IsLoaded && plugins.IsEnabled, ct);
        if (!plugins.PendingNotice.IsVisible || !plugins.PendingNotice.Text.Contains("1 条安装记录、1 条撤销记录") ||
            plugins.Installed.IsVisible || plugins.ImportButton.IsEnabled)
            throw new InvalidOperationException("Unverified plugin records treated as an empty library");
        Capture(window, directory, "plugin-recovery");
        vault.Erase(Slot.PluginRegistration, damaged);
        vault.Erase(Slot.Revocation, damaged);
    }

    private static async Task<ReadingCounts> ReadAndSave(MainWindow window, string directory, CancellationToken ct)
    {
        using var provider = new ModelProbe();
        using var session = await SiteSession.Connect(window.Accounts, ct);
        window.Connected(session);
        await WaitFor(() => window.Workspace.Content is PostsPage { IsEnabled: true, IsLoaded: true }, ct);
        await CheckPartialInventory(window, session.Vault, directory, ct);
        if (!window.Go("模型") || window.Workspace.Content is not ModelsPage settings)
            throw new InvalidOperationException();
        await WaitFor(() => settings.IsLoaded && settings.IsEnabled, ct);
        settings.Alias.Text = "本机演练";
        settings.Address.Text = provider.Endpoint;
        settings.ModelId.Text = "example";
        InvokeButton(settings.SaveConnection);
        var save = await Review(window, "保存个人模型", ct);
        if (!save.After.Text.Contains(provider.Endpoint) || !save.After.IsReadOnly) throw new InvalidOperationException();
        NoDraft(session, provider);
        InvokeButton(save.Accept);
        await WaitFor(() => settings.IsEnabled && !save.IsVisible, ct);
        if (settings.Connections.SelectedItem is not Connection target || target.Authenticated ||
            target.Settings.Endpoint != provider.Endpoint || target.Settings.Model != "example")
            throw new InvalidOperationException("Missing local model");

        if (!window.Go("发现") || window.Workspace.Content is not PostsPage posts) throw new InvalidOperationException();
        await WaitFor(() => posts.IsEnabled && posts.IsLoaded, ct);
        if (posts.Results.Items.Count != 1) throw new InvalidOperationException("Expected the fixture post");
        InvokeButton(posts.ReadSelected);
        await WaitFor(() => window.Workspace.Content is ReaderPage { IsLoaded: true }, ct);
        var reader = (ReaderPage)window.Workspace.Content;
        if (reader.Body.Text != Body || !reader.Body.IsReadOnly || !Equals(reader.Assistant.Targets.SelectedItem, target) ||
            reader.Assistant.UseDraft.IsVisible) throw new InvalidOperationException("Unexpected article or model");
        reader.Body.Focus();
        reader.Body.Select(2, 3);
        Capture(window, directory, "reading");
        int declined = -1;
        foreach (bool approve in new[] { false, true })
        {
            InvokeButton(reader.Assistant.UseSelection);
            var confirm = await Review(window, "仅发送以下两段文字", ct);
            if (confirm.Destination.Text != provider.Endpoint || confirm.Before.Text != Instruction ||
                confirm.After.Text != Selection || !confirm.After.IsReadOnly || !confirm.Before.IsReadOnly)
                throw new InvalidOperationException("Incorrect selection preview");
            NoDraft(session, provider);
            if (!approve)
            {
                InvokeButton(confirm.Decline);
                await WaitFor(() => reader.IsEnabled && !confirm.IsVisible, ct);
                NoDraft(session, provider);
                declined = provider.Accepted;
                continue;
            }
            Capture(confirm, directory, "model-confirm");
            var preview = new ModelPreview(target, ModelUse.Summarize, confirm.Target.Text,
                confirm.Before.Text, confirm.After.Text);
            var reply = provider.RespondAsync("", () => preview, ModelProbe.Answer(Summary));
            InvokeButton(confirm.Accept);
            await reply;
            var draft = await Review(window, "检查模型草稿", ct);
            NoDraft(session, provider);
            if (draft.After.IsReadOnly || draft.Before.Text != Selection || draft.After.Text != Summary)
                throw new InvalidOperationException("Expected an editable plain text result");
            draft.After.Text = Edited;
            Capture(draft, directory, "summary");
            InvokeButton(draft.Accept);
            await WaitFor(() => reader.IsEnabled && !draft.IsVisible, ct);
        }
        if (reader.Body.Text != Body || reader.Body.SelectedText != Selection)
            throw new InvalidOperationException("Changed article or selection");
        await Finish(session, provider, ct);
        window.Locked();
        await WaitFor(() => window.Workspace.Content is ConnectionPage { IsLoaded: true }, ct);
        var locked = (ConnectionPage)window.Workspace.Content;
        if (locked.Recent.IsVisible || !locked.Retained.IsVisible || locked.Folders.Items.Count != 1)
            throw new InvalidOperationException("Expected only the offline draft folder");
        InvokeButton(locked.OpenRetained);
        await WaitFor(() => window.Workspace.Content is DraftsPage { IsEnabled: true, IsLoaded: true }, ct);
        var drafts = (DraftsPage)window.Workspace.Content;
        if (drafts.Drafts.Items.Count != 1) throw new InvalidOperationException();
        InvokeButton(drafts.OpenSelected);
        await WaitFor(() => window.Workspace.Content is WritingPage { IsEnabled: true, IsLoaded: true }, ct);
        var offline = (WritingPage)window.Workspace.Content;
        if (offline.Body.Text != Edited || offline.Submit.IsVisible || offline.Assistant.IsVisible)
            throw new InvalidOperationException("Offline editor offered remote actions");
        Capture(window, directory, "offline");
        var evidence = new ReadingCounts(declined, provider.Accepted - declined, drafts.Drafts.Items.Count);
        if (evidence is not (0, 1, 1)) throw new InvalidOperationException("Model traffic or draft count changed");
        window.Locked();
        return evidence;
    }
}
