using System.Diagnostics;
using System.Windows;
using System.Windows.Controls;
using CampusOS.Client.Forum;
using CampusOS.Client.Forum.Editing;
using CampusOS.Client.Plugins;
using CampusOS.Personal;

namespace CampusOS.Client.Desktop.Views;

public partial class ConnectionPage : ClientPage
{
    private Uri? _origin;
    public ConnectionPage() => InitializeComponent();

    protected override Task LoadAsync(CancellationToken ct)
    {
        var list = Shell.Accounts.LocalAccounts();
        LocalWarning.Visibility = list.Unreadable > 0 ? Visibility.Visible : Visibility.Collapsed;
        LocalWarning.Text = $"有 {list.Unreadable} 条本机记录无法验证，已跳过。请核对 Windows 账号和本机备份。";
        Recent.Visibility = list.Connected.Length > 0 ? Visibility.Visible : Visibility.Collapsed;
        Saved.ItemsSource = list.Connected;
        Saved.SelectedIndex = list.Connected.Length > 0 ? 0 : -1;
        Retained.Visibility = list.Offline.Length > 0 ? Visibility.Visible : Visibility.Collapsed;
        Folders.ItemsSource = list.Offline;
        Folders.SelectedIndex = list.Offline.Length == 1 ? 0 : -1;
        return Task.CompletedTask;
    }

    private void AddressChanged(object sender, TextChangedEventArgs e)
    {
        _origin = null;
        Key?.Clear();
        if (ImportPane != null) ImportPane.Visibility = Visibility.Collapsed;
    }

    private void CheckOrigin(object sender, RoutedEventArgs e) => Inspect(false);
    private void OpenSecurity(object sender, RoutedEventArgs e) => Inspect(true);

    private void Inspect(bool browser) => _ = RunAsync(ct =>
    {
        using var site = new PersonalSite(new Uri(Address.Text.Trim(), UriKind.Absolute));
        _origin = new UriBuilder(site.Origin) { Host = site.Origin.IdnHost }.Uri;
        string destination = _origin.GetLeftPart(UriPartial.Authority);
        Receiver.Text = "设备密钥将仅发往  " + destination;
        ImportPane.Visibility = Visibility.Visible;
        if (browser) OpenBrowser(site.AccountSecurity);
        Tell("在浏览器选择设备有效期、权限和资源，复制一次性显示的密钥。");
        return Task.CompletedTask;
    });

    internal static void OpenBrowser(Uri uri)
    {
        using var site = new PersonalSite(new Uri(uri.GetLeftPart(UriPartial.Authority)));
        if (uri != site.AccountSecurity) throw new ArgumentException(nameof(uri));
        using var browser = Process.Start(new ProcessStartInfo(site.AccountSecurity.AbsoluteUri) { UseShellExecute = true });
    }

    private void Import(object sender, RoutedEventArgs e) => _ = RunAsync(async ct =>
    {
        if (_origin == null) throw new InvalidOperationException();
        Tell("正在读取设备权限…");
        Task<ForumSession?> login;
        try { login = Shell.Accounts.ImportAsync(_origin, Alias.Text, Key.Password, ConfirmImport, ct); }
        finally { Key.Clear(); }
        var current = await login;
        if (current == null)
        {
            Tell("已取消导入，未保存密钥。已签发的设备仍可在浏览器中撤销。");
            return;
        }
        Finish(current, ct);
    });

    private Task<bool> ConfirmImport(DevicePreview preview, CancellationToken ct) =>
        Dispatcher.InvokeAsync(() =>
        {
            if (!Active || !ReviewDevice(Shell, preview).Present(ct)) return false;
            Tell("正在核对站点和账号…");
            return true;
        }).Task;

    internal static ReviewWindow ReviewDevice(MainWindow owner, DevicePreview preview)
    {
        var access = preview.Access;
        return new ReviewWindow(owner, "核对设备权限", preview.Origin.GetLeftPart(UriPartial.Authority),
            $"本机名称　{preview.Alias}\n确认后会换取短期令牌并在本机保存密钥。同一设备重新导入后需要重新批准插件。取消不会撤销浏览器中已签发的设备。",
            access.Actions + "\n\n" + access.Creation,
            access.Ranges + "\n\n“全部”受当前账号的可见范围和站点策略限制。" +
                (access.Identifiers.Length == 0 ? "" : "\n\n" + access.Identifiers),
            "允许的操作", "资源范围", "导入并连接");
    }

    private void Reopen(object sender, RoutedEventArgs e) => _ = RunAsync(async ct =>
    {
        if (Saved.SelectedItem is not SavedAccount saved) return;
        Tell("正在核对站点、账号与权限…");
        Finish(await Shell.Accounts.ReopenAsync(saved, ct), ct);
    });

    private void Finish(ForumSession current, CancellationToken ct)
    {
        if (ct.IsCancellationRequested || !Active) { current.Dispose(); return; }
        Shell.Connected(current);
    }

    private void Drafts(object sender, RoutedEventArgs e) => _ = RunAsync(ct =>
    {
        if (Saved.SelectedItem is SavedAccount saved)
        {
            var profile = Shell.Accounts.OpenDrafts(saved);
            if (Shell.ShowPage(new DraftsPage(profile, saved.Display))) Shell.BindAppearance(profile);
        }
        return Task.CompletedTask;
    });

    private void ContinueOffline(object sender, RoutedEventArgs e) => _ = RunAsync(ct =>
    {
        if (Folders.SelectedItem is not DraftFolder folder)
            Tell("请先核对并选择保留草稿的站点和账号。");
        else if (Shell.ShowPage(new DraftsPage(folder.Vault, folder.Display)))
            Shell.BindAppearance(folder.Vault);
        return Task.CompletedTask;
    });

    private void Forget(object sender, RoutedEventArgs e) => _ = RunAsync(async ct =>
    {
        if (Saved.SelectedItem is not SavedAccount saved ||
            !Ask("清除本机凭据", $"是否清除 {saved.Display} 的本机密钥？\n站点授权仍需在浏览器中撤销。")) return;
        bool erase = Ask("本地草稿", "还要删除这个站点账号下的全部本地帖子和文档草稿吗？\n选“否”会保留草稿和站点标识，可从连接页离线打开。");
        var store = Shell.Accounts.ForgetLocal(saved, erase);
        string message = $"本机凭证已清除，站点授权仍需撤销。{new Uri(saved.Identity.Origin, "/account/devices")}";
        try { new LocalCatalog(store).DeviceRemoved(saved.Identity.Device, revoked: false); }
        catch (Exception) { message += " 本机插件记录清理未完成。"; }
        await LoadAsync(ct);
        Tell(message);
    });

    internal override void Detach()
    {
        Key.Clear();
        _origin = null;
        base.Detach();
    }
}
