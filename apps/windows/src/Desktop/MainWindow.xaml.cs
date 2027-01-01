using System.ComponentModel;
using System.Windows;
using System.Windows.Controls;
using CampusOS.Client.Desktop.Views;
using CampusOS.Client.Forum;

namespace CampusOS.Client.Desktop;

public partial class MainWindow : Window
{
    private ForumSession? _current;
    private ClientPage? _page;
    private bool _selecting;
    internal bool PreviewOnly { get; }
    internal Accounts Accounts { get; }

    public MainWindow() : this(null) { }

    internal MainWindow(Accounts? preview)
    {
        PreviewOnly = preview != null;
        Accounts = preview ?? new Accounts();
        InitializeComponent();
        Loaded += (_, _) => { if (_page == null) Locked(); };
        Closing += CloseWindow;
    }

    private void ShowAccount(object sender, RoutedEventArgs e)
    {
        if (_current != null) ShowPage(new AccountPage(), null);
        else Locked();
    }

    private void Navigate(object sender, SelectionChangedEventArgs e)
    {
        if (_selecting || _current == null || Navigation.SelectedItem is not string route) return;
        if (!Go(route)) Select(e.RemovedItems.Count > 0 ? (string)e.RemovedItems[0]! : null);
    }

    private void Select(string? label)
    {
        _selecting = true;
        Navigation.SelectedItem = label;
        _selecting = false;
    }

    internal bool Go(string route)
    {
        if (_current == null) return false;
        ClientPage next = route switch
        {
            "发现" => new PostsPage(false),
            "我的帖子" => new PostsPage(true),
            "文件" => new FilesPage(),
            "本地草稿" => new DraftsPage(_current.Vault),
            "插件" => new PluginPage(),
            "模型" => new ModelsPage(),
            _ => new AccountPage()
        };
        return ShowPage(next, route);
    }

    internal bool ShowPage(ClientPage page, string? route = null)
    {
        if (_page is { } active && !active.CanLeave()) return false;
        _page?.Detach();
        _page = page;
        Select(route);
        SetWorking(false);
        SetStatus(_current?.Account.Display ?? "个人 API 密钥只发往你核对过的站点。");
        Workspace.Content = page;
        page.Attach(this, _current);
        return true;
    }

    internal void Connected(ForumSession session)
    {
        _current?.Dispose();
        _current = session;
        BindAppearance(session.Vault);
        SiteLabel.Text = session.Identity.Origin.Authority;
        AccountLabel.Text = session.Account.Alias;
        Navigation.ItemsSource = new[] { "发现", "我的帖子", "文件", "本地草稿", "插件", "模型" };
        Go(session.Primary.Can(Permissions.CampusRead) ? "发现" :
            session.Primary.Can(Permissions.MineRead) ? "我的帖子" :
            session.Primary.Can(Permissions.List) ? "文件" : "账号与设备");
    }

    internal void Locked(string? message = null)
    {
        if (_page?.CanLeave() == false) return;
        _page?.Detach();
        _page = null;
        _current?.Dispose();
        _current = null;
        BindAppearance(null);
        Navigation.ItemsSource = null;
        SiteLabel.Text = "Windows 客户端";
        AccountLabel.Text = "尚未连接";
        ShowPage(new ConnectionPage());
        if (message != null) SetStatus(message);
    }

    internal void SetStatus(string message) => Status.Text = message;
    internal void SetWorking(bool working) => StopRequest.Visibility = working ? Visibility.Visible : Visibility.Collapsed;
    private void Stop(object sender, RoutedEventArgs e) => _page?.Stop();

    private void CloseWindow(object? sender, CancelEventArgs e)
    {
        if (_page?.CanLeave() == false) { e.Cancel = true; return; }
        _page?.Detach();
        _current?.Dispose();
        _current = null;
        Workspace.Content = null;
    }
}
