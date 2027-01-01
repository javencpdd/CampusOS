using System.Windows;
using CampusOS.Client.Forum;
using CampusOS.Client.Plugins;
using CampusOS.Client.Forum.Editing;
using CampusOS.Personal;

namespace CampusOS.Client.Desktop.Views;

public partial class AccountPage : ClientPage
{
    private ProfileInfo? _profile;
    private bool _unbinding;
    public AccountPage() => InitializeComponent();

    protected override async Task LoadAsync(CancellationToken ct)
    {
        var id = Session.Identity;
        Current.Text = Session.Account.Display;
        Identifiers.Text = $"站点 {id.Site:D}\n账号 {id.Account:D}\n设备 {id.Device:D}";
        var scope = Session.Primary.Scope;
        var access = DeviceAccess.Describe(scope);
        Grants.Text = $"{access.Actions}\n\n{access.Creation}\n\n{access.Ranges}";
        Objects.Text = access.Identifiers;
        ObjectDetails.Visibility = access.Identifiers.Length == 0 ? Visibility.Collapsed : Visibility.Visible;
        if (!Session.Primary.Can(Permissions.ProfileRead)) return;
        var profile = await Session.Primary.UseAsync((api, token) => api.ProfileAsync(token), ct);
        if (!Active) return;
        _profile = profile;
        ProfilePane.Visibility = Visibility.Visible;
        Bio.Text = profile.Bio;
        Nickname.Text = profile.DisplayName;
        Save.IsEnabled = Session.Primary.Can(Permissions.ProfileWrite);
        Nickname.IsReadOnly = Bio.IsReadOnly = !Save.IsEnabled;
    }

    private void Manage(object sender, RoutedEventArgs e) => _ = RunAsync(ct =>
    {
        ConnectionPage.OpenBrowser(Session.SecurityPage);
        return Task.CompletedTask;
    });

    private void Submit(object sender, RoutedEventArgs e) => _ = RunAsync(async ct =>
    {
        if (_profile == null) return;
        if (await ProfileEditor.SaveAsync(Session, _profile, Nickname.Text, Bio.Text, ConfirmAsync, ct) == null) return;
        await LoadAsync(ct);
        Tell("个人资料已更新。");
    });

    private void Refresh(object sender, RoutedEventArgs e) => _ = RunAsync(LoadAsync);
    private void Switch(object sender, RoutedEventArgs e) => Shell.Locked();
    internal override bool CanLeave() => !_unbinding;

    private void Revoke(object sender, RoutedEventArgs e) => _ = RunAsync(async ct =>
    {
        if (!Ask("解除设备", $"是否撤销 {Session.Account.Display} 的设备密钥及其全部子授权？\n本机将清除这枚密钥。")) return;
        bool erase = Ask("本地草稿", "是否同时删除该站点账号的全部本地帖子和文档草稿？\n选“否”会保留草稿和站点标识，可从连接页离线打开。");
        _unbinding = true;
        Tell("正在撤销设备授权…");
        string outcome;
        try
        {
            var result = await Session.DisconnectAsync(erase, ct);
            outcome = result.Revoked ? "站点授权已撤销，本机凭据已清除。" :
                "本机凭证已清除，站点授权仍需撤销。请访问 " + result.AccountSecurity;
            try { new LocalCatalog(Session.Vault).DeviceRemoved(Session.Identity.Device, result.Revoked); }
            catch (Exception) { outcome += " 本机插件记录清理未完成。"; }
        }
        catch (Exception) { outcome = "清除未完整，请核对本机账号并在浏览器撤销设备。"; }
        finally { _unbinding = false; }
        Shell.Locked(outcome);
    });
}
