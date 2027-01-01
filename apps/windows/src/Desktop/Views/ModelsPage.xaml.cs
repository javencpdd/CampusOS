using System.Windows;
using System.Windows.Controls;
using CampusOS.Client.Models;

namespace CampusOS.Client.Desktop.Views;

public partial class ModelsPage : ClientPage
{
    private PersonalModels _models = null!;
    private Connection? Selected => Connections.SelectedItem as Connection;
    public ModelsPage() => InitializeComponent();

    protected override Task LoadAsync(CancellationToken ct)
    {
        _models = new PersonalModels(Session.Vault, Session.Identity.Origin, Session.Lifetime);
        Refresh(null);
        return Task.CompletedTask;
    }

    internal override void Detach()
    {
        Secret.Clear();
        base.Detach();
    }

    private void Refresh(Connection? current)
    {
        var saved = _models.List(out int skipped);
        Count.Text = saved.Length + skipped == 0 ? "尚未添加模型" : $"本机连接   {saved.Length + skipped} / 12";
        Unreadable.Text = skipped == 0 ? "" : $"有 {skipped} 条配置无法验证，已跳过并保留原文件。请核对本机账号与备份。";
        Unreadable.Visibility = skipped == 0 ? Visibility.Collapsed : Visibility.Visible;
        Connections.Visibility = saved.Length == 0 ? Visibility.Collapsed : Visibility.Visible;
        Connections.ItemsSource = saved;
        Connections.SelectedItem = current ?? saved.FirstOrDefault();
        ShowFields();
    }

    private void Select(object sender, SelectionChangedEventArgs e) => ShowFields();

    private void ShowFields()
    {
        Secret.Clear();
        var selected = Selected?.Settings;
        Delete.IsEnabled = selected != null;
        FormTitle.Text = selected == null ? "新建连接" : "编辑连接";
        Alias.Text = selected?.Alias ?? "";
        Address.Text = selected?.Endpoint ?? "";
        ModelId.Text = selected?.Model ?? "";
        Summarize.IsChecked = selected?.Uses.HasFlag(ModelUse.Summarize) ?? true;
        Rewrite.IsChecked = selected?.Uses.HasFlag(ModelUse.Rewrite) ?? true;
    }

    private void DestinationChanged(object sender, TextChangedEventArgs e) => Secret?.Clear();

    private void New(object sender, RoutedEventArgs e)
    {
        Connections.SelectedItem = null;
        ShowFields();
        Alias.Focus();
    }

    private void Save(object sender, RoutedEventArgs e) => _ = RunAsync(async ct =>
    {
        var uses = (Summarize.IsChecked == true ? ModelUse.Summarize : 0) |
            (Rewrite.IsChecked == true ? ModelUse.Rewrite : 0);
        var settings = new ModelSettings(Alias.Text.Trim(), Address.Text.Trim(), ModelId.Text.Trim(), uses);
        Task<Connection?> task;
        try { task = _models.ConfigureAsync(Selected, settings, Secret.Password, ConfirmSettings, ct); }
        finally { Secret.Clear(); }
        var saved = await task;
        if (!Active || saved == null) return;
        Refresh(saved);
        Tell("连接已保存。阅读或写作时可选择此模型，每次发送前仍需确认。");
    });

    private Task<bool> ConfirmSettings(Connection connection, CancellationToken ct) => Dispatcher.InvokeAsync(() =>
    {
        var settings = connection.Settings;
        string key = connection.Authenticated ? "仅向以上地址发送个人模型密钥。" : "未使用密钥，仅连接本机服务。";
        return Active && new ReviewWindow(Shell, "保存个人模型", Session.Account.Display,
            "请核对完整地址和模型 ID。保存时不会调用服务。", "",
            $"{settings.Alias}\n{settings.Endpoint}\n模型 ID   {settings.Model}\n场景   {settings.Scenes}\n\n{key}",
            "", "本机连接", "确认保存").Present(ct);
    }).Task;

    private void Remove(object sender, RoutedEventArgs e) => _ = RunAsync(ct =>
    {
        if (Selected is { } item && Ask("删除个人模型", $"从当前账号清除 {item.Display} 的设置和密钥吗？\n不会撤销服务商侧的密钥。"))
        {
            _models.Remove(item);
            Refresh(null);
            Tell("本机连接及密钥已移除。");
        }
        return Task.CompletedTask;
    });
}
