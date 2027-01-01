using System.Windows;
using System.Windows.Controls;
using CampusOS.Client.Broker;
using CampusOS.Client.Forum;
using CampusOS.Client.Plugins;
using CampusOS.PluginPackages;
using Microsoft.Win32;

namespace CampusOS.Client.Desktop.Views;

public partial class PluginPage
{
    private sealed record BoardOption(Guid Id, string Display);

    private string[] SelectedScopes() => Choices.Children.OfType<CheckBox>().Where(c => c.IsChecked == true)
        .Select(c => (string)c.Tag).ToArray();

    private void UpdateOptions()
    {
        var scopes = SelectedScopes();
        BoardFields.Visibility = scopes.Any(p => p is Permissions.CampusRead or Permissions.MineRead or Permissions.MineWrite)
            ? Visibility.Visible : Visibility.Collapsed;
        ApproveButton.IsEnabled = _complete && scopes.Length > 0 && Verified;
    }

    private Guid BoardId() => Boards.SelectedItem is BoardOption option && Boards.Text == option.Display
        ? option.Id : Guid.TryParseExact(Boards.Text.Trim(), "D", out var parsed) ? parsed : Guid.Empty;

    private void FetchBoards(object sender, RoutedEventArgs e) => _ = RunAsync(async ct =>
    {
        List<BoardOption> choices = [];
        string? after = null;
        do
        {
            var page = await Session.Primary.UseAsync((api, token) => api.BoardsAsync(after, 50, token), ct);
            choices.AddRange(page.Items.Select(row => new BoardOption(row.Id, $"{row.Name}  ·  {row.Id:D}")));
            after = page.NextCursor;
        } while (after != null && choices.Count < 1000);
        ct.ThrowIfCancellationRequested();
        var previous = BoardId();
        Boards.ItemsSource = choices;
        Boards.SelectedItem = choices.Find(choice => choice.Id == previous);
        if (Boards.SelectedItem == null) Boards.Text = previous != Guid.Empty ? previous.ToString("D") : "";
        Tell(choices.Count == 0 ? "当前设备没有可读版块。" : "请选择一个版块，也可手动输入完整编号。");
    });

    private void Authorize(object sender, RoutedEventArgs e) => _ = RunAsync(async ct =>
    {
        if (!_complete || !Verified || Selected is not { } item) return;
        bool posts = BoardFields.Visibility == Visibility.Visible;
        Guid board = posts ? BoardId() : Guid.Empty;
        if (posts && board == Guid.Empty) { Tell("请选择一个版块或填写完整的版块编号。"); return; }
        try
        {
            if (await _host.AuthorizeAsync(item, board, SelectedScopes(), ConfirmAsync, ct) != null)
                Tell("授权已更新。只会执行你主动运行的命令。");
        }
        catch (InvalidOperationException) { Tell("授权未完成。请先重试服务器撤销。"); }
        finally { Reload(item.Instance); }
    });

    private Task<string?> ChooseFile(CancellationToken token) => Dispatcher.InvokeAsync(() =>
    {
        token.ThrowIfCancellationRequested();
        if (!Active) return null;
        var picker = new OpenFileDialog { Title = "为本次插件请求选择上传原件" };
        var path = picker.ShowDialog(Shell) == true ? picker.FileName : null;
        token.ThrowIfCancellationRequested();
        return path;
    }).Task;

    private void RunCommand(object sender, RoutedEventArgs e) => _ = RunAsync(async ct =>
    {
        ClearResult();
        if (!Verified || Selected is not { } item || Commands.SelectedItem is not PluginCommand command) return;
        Guid? target = null;
        if (!string.IsNullOrWhiteSpace(TargetPost.Text))
        {
            if (!Guid.TryParseExact(TargetPost.Text.Trim(), "D", out var id) || id == Guid.Empty)
            { Tell("请输入完整的帖子编号。"); return; }
            target = id;
        }
        var gesture = new Gesture(command.Id, TagInput.Text.Trim(), Keyword.Text.Trim(), target);
        ShowResult(await _host.RunAsync(item, gesture, ConfirmAsync, ChooseFile, ct));
    });

    private void Demo(object sender, RoutedEventArgs e) => _ = RunAsync(async ct =>
    {
        ClearResult();
        if (Verified && Selected is { } item && Commands.SelectedItem is PluginCommand command)
            ShowResult(await _host.DemoAsync(item, command.Id, ct));
    });

    private void Reopen(object sender, RoutedEventArgs e) => _ = RunAsync(async ct =>
    {
        ClearResult();
        if (!Verified || Selected is not { } item) return;
        var posts = await _host.ReopenReferencesAsync(item, ct);
        if (!Active) return;
        Results.ItemsSource = posts;
        Outcome.Text = $"当前可见 {posts.Length} 条。已隐藏撤回或不再可读的帖子。";
    });

    private void ShowResult(PluginResult result)
    {
        if (!Active) return;
        var metrics = result.Metrics;
        Outcome.Text = $"{result.Summary}   ·   交互 {metrics.Rounds} 次   ·   进程峰值提交量 {metrics.PeakCommitBytes / 1048576.0:F1} MiB";
        Results.ItemsSource = result.Posts;
        Tell(result.Summary);
    }

    private void ClearResult()
    {
        Results.ItemsSource = null;
        Outcome.Text = "";
    }
}
