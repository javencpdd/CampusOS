using System.Security.Cryptography;
using System.Text.Json;
using System.Windows;
using System.Windows.Controls;
using CampusOS.Client.Broker;
using CampusOS.Client.Forum;
using CampusOS.Client.Plugins;
using CampusOS.PluginPackages;
using Microsoft.Win32;

namespace CampusOS.Client.Desktop.Views;

public partial class PluginPage : ClientPage
{
    private PluginHost _host = null!;
    private Installation? Selected => Installed.SelectedItem as Installation;
    private bool _complete;
    private bool Verified => EnvironmentCheck.Executor != null;

    public PluginPage() => InitializeComponent();

    protected override Task LoadAsync(CancellationToken ct)
    {
        _host = new PluginHost(Session);
        EnvironmentCheck.Changed += CheckEnvironment;
        ReadBoards.IsEnabled = Session.Primary.Can(Permissions.CampusRead) || Session.Primary.Can(Permissions.MineWrite);
        Reload();
        return Task.CompletedTask;
    }

    internal override void Detach()
    {
        base.Detach();
        EnvironmentCheck.Changed -= CheckEnvironment;
        _host?.Dispose();
        ClearResult();
    }

    private void CheckEnvironment()
    {
        if (!Active) return;
        if (EnvironmentCheck.Executor is { } executor) _host.Enable(executor);
        else _host.BlockExecution();
        ImportButton.IsEnabled = _complete && Verified;
        RenderSelection();
    }

    private void ToggleDevelopment(object sender, RoutedEventArgs e)
    {
        if (Development.IsChecked == true && !Ask("本机开发模式",
            "未签名包无法核对发布者。仅运行自己编写、检查过的代码，离开插件页会关闭此模式。要继续吗？"))
            Development.IsChecked = false;
        _host.Development = Development.IsChecked == true;
        RenderSelection();
    }

    private void Reload(Guid? select = null)
    {
        if (!Active) return;
        var inventory = _host.Inventory();
        var all = inventory.Items;
        _complete = inventory.Complete;
        ImportButton.IsEnabled = _complete && Verified;
        RevocationNotice(inventory);
        int count = all.Length + inventory.UnreadableInstallations;
        Inventory.Text = count == 0 ? "当前账号尚未安装插件" : $"已安装   {count} / 32";
        Installed.Visibility = all.Length > 0 ? Visibility.Visible : Visibility.Collapsed;
        Installed.ItemsSource = all;
        Installed.SelectedItem = all.FirstOrDefault(i => i.Instance == select) ?? all.FirstOrDefault();
        if (all.Length == 0) RenderSelection();
    }

    private void Selection(object sender, SelectionChangedEventArgs e) => RenderSelection();

    private void RenderSelection()
    {
        ClearResult();
        Choices.Children.Clear();
        Details.Visibility = AccessCard.Visibility = CommandCard.Visibility = Visibility.Collapsed;
        EraseState.IsChecked = false;
        Commands.ItemsSource = null;
        TagInput.Clear();
        Keyword.Clear();
        TargetPost.Clear();
        Boards.ItemsSource = null;
        Boards.Text = "";
        if (Selected is not { } item) return;
        Details.Visibility = Visibility.Visible;
        var access = item.Access;
        DisableButton.IsEnabled = access != null;
        bool current = access != null && access.Device == Session.Identity.Device && access.Parent == Session.Primary.Id;
        string state = access == null ? "尚未授权" : !current ? "设备已更换，请重新授权" :
            string.Join("、", access.Allowed.Split(' ').Select(PluginHost.CapabilityName));
        Identity.Text = $"{state}\n发布者指纹  {item.Publisher ?? "未签名，请先开启本机开发模式"}\n包摘要  {item.Digest}";
        if (access != null && access.Board != Guid.Empty)
        {
            Identity.Text += $"\n版块  {access.Board:D}";
            Boards.Text = access.Board.ToString("D");
        }
        if (item.Publisher == null && !_host.Development) return;
        Manifest manifest;
        try { manifest = _host.Describe(item); }
        catch (Exception)
        {
            Identity.Text += "\n此包无法通过本地校验。请停用并重新安装可信版本。";
            return;
        }
        foreach (var scope in manifest.Permissions)
        {
            var primary = Session.Primary;
            bool available = scope == Manifest.Storage || primary.Can(scope) &&
                (scope != Permissions.FilesWrite || primary.Scope.Resources.CreateFiles) &&
                (scope != Permissions.MineWrite || primary.Can(Permissions.MineRead));
            var option = new CheckBox
            {
                Content = PluginHost.CapabilityName(scope), Tag = scope, Margin = new Thickness(0, 4, 0, 5),
                IsEnabled = available, IsChecked = available && current && access!.Has(scope)
            };
            option.Click += (_, _) => UpdateOptions();
            Choices.Children.Add(option);
        }
        UpdateOptions();
        Commands.ItemsSource = manifest.Commands;
        Commands.SelectedIndex = 0;
        AccessCard.Visibility = CommandCard.Visibility = Visibility.Visible;
        bool search = current && access!.Has(Permissions.CampusRead);
        SearchFields.Visibility = search ? Visibility.Visible : Visibility.Collapsed;
        PostFields.Visibility = current && (access!.Has(Permissions.MineRead) || access.Has(Permissions.MineWrite))
            ? Visibility.Visible : Visibility.Collapsed;
        RunButton.IsEnabled = Verified && current;
        TryButton.IsEnabled = Verified;
        ReopenButton.IsEnabled = Verified && search && access!.Has(Manifest.Storage);
    }

    private void Import(object sender, RoutedEventArgs e) => _ = RunAsync(async ct =>
    {
        if (!_complete || !Verified) return;
        var picker = new OpenFileDialog { Filter = "个人插件 (*.cosuser)|*.cosuser", Title = "选择本地插件" };
        if (picker.ShowDialog(Shell) != true) return;
        Guid? selected = Selected?.Instance;
        try
        {
            Package package;
            try { package = await Package.ReadFileAsync(picker.FileName, _host.Development, ct); }
            catch (UnauthorizedAccessException) { Tell("未签名包只允许在本机开发模式下导入，请核对文件来源与权限。"); return; }
            catch (Exception error) when (error is CryptographicException or JsonException or InvalidDataException)
            {
                Tell("已拒绝导入。请核对个人插件格式、清单与发布者签名。");
                return;
            }
            var installed = await _host.InstallAsync(package, ConfirmAsync, ct);
            if (installed == null) return;
            selected = installed.Instance;
            Tell("插件已安装。可先离线体验，访问站点前请单独授权。");
        }
        catch (InvalidOperationException) { Tell("未安装。请检查版本、插件数量和未完成的撤销。"); }
        finally { Reload(selected); }
    });

    private void Disable(object sender, RoutedEventArgs e) => _ = RunAsync(async ct =>
    {
        if (Selected is not { } item || !Ask("停用插件", $"要停用 {item.Id} 并封存当前收藏吗？")) return;
        try { ReportRevocation("已停用", await _host.DisableAsync(item, ct)); }
        finally { Reload(item.Instance); }
    });

    private void Uninstall(object sender, RoutedEventArgs e) => _ = RunAsync(async ct =>
    {
        bool clear = EraseState.IsChecked == true;
        if (Selected is not { } item || !Ask("卸载插件", $"确认卸载 {item.Id} 吗？\n" +
            (clear ? "同时清除本实例的所有私有收藏，无法撤销。" : "保留已封存的私有收藏。重新安装不会继承旧数据。"))) return;
        try { ReportRevocation("已卸载", await _host.UninstallAsync(item, clear, ct)); }
        finally { Reload(); }
    });

    private void ReportRevocation(string action, bool revoked) =>
        Tell(revoked ? $"{action}。" : $"本机{action}，服务器撤销未完成。联网后请重试，或在原设备的账号安全页撤销。");

    private void RevocationNotice(PluginInventory inventory)
    {
        int here = inventory.Here, other = inventory.Other;
        PendingNotice.Visibility = !_complete || here + other > 0 ? Visibility.Visible : Visibility.Collapsed;
        string damage = _complete ? "" :
            $"无法核对 {inventory.UnreadableInstallations} 条安装记录、{inventory.UnreadableRevocations} 条撤销记录。已保留原文件。" +
            "请先在网页核对设备授权，再检查本机账号与备份。修复前暂停安装、升级和授权。\n";
        PendingNotice.Text = damage + (here > 0 ? $"本设备有 {here} 项授权待撤销。联网后请重试。 " : "") +
            (other > 0 ? $"其他设备有 {other} 项待处理。请切换至原设备重试，或在浏览器中确认该设备已撤销。" : "");
    }

    private void Retry(object sender, RoutedEventArgs e) => _ = RunAsync(async ct =>
    {
        int pending = await _host.RetryRevocationsAsync(ct);
        if (!Active) return;
        Reload(Selected?.Instance);
        if (!_complete) { Tell("已处理可核对的记录。请在浏览器中核对设备授权。"); return; }
        Tell(pending == 0 ? "本设备已无待撤销授权。" : $"本设备还有 {pending} 项待撤销。请检查站点连接后重试。");
    });
}
