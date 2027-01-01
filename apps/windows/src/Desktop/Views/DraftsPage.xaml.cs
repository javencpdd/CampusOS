using System.Windows;
using CampusOS.Client.Forum;
using CampusOS.Client.Forum.Editing;
using CampusOS.Client.Vault;
using CampusOS.Personal;

namespace CampusOS.Client.Desktop.Views;

public partial class DraftsPage : ClientPage
{
    private readonly LocalDrafts _local;
    private readonly ProfileStore _vault;
    private readonly string? _offline;

    public DraftsPage(ProfileStore vault, string? offline = null)
    {
        _vault = vault;
        _local = new LocalDrafts(vault);
        _offline = offline;
        InitializeComponent();
        Connect.Visibility = offline != null ? Visibility.Visible : Visibility.Collapsed;
    }

    protected override async Task LoadAsync(CancellationToken ct)
    {
        Info.Text = (_offline == null ? Session.Account.Display : $"离线  ·  {_offline}") +
            "\n保存在当前 Windows 用户下。连接后不会自动提交。";
        var list = await Task.Run(() => _local.List(ct), ct);
        if (!Active) return;
        Drafts.ItemsSource = list.Items;
        if (list.Unreadable > 0)
            Info.Text += $"\n有 {list.Unreadable} 份草稿无法验证，已保留原文件。请核对本机账号与备份。";
        else if (list.Items.Length == 0) Info.Text += "\n当前账号还没有本地草稿。";
        Drafts.SelectedIndex = list.Items.Length > 0 ? 0 : -1;
    }

    private void Open(object sender, RoutedEventArgs e) => _ = RunAsync(ct =>
    {
        if (Drafts.SelectedItem is not DraftRow entry) return Task.CompletedTask;
        if (entry.Slot == Slot.PostDraft)
        {
            var post = _local.Post(entry.Id);
            Shell.ShowPage(new WritingPage(_vault, post, [new Board { Id = post.BoardId, Name = post.BoardName }], _offline));
        }
        else
        {
            var doc = _local.Document(entry.Id);
            Shell.ShowPage(new WritingPage(_vault, doc, _offline));
        }
        return Task.CompletedTask;
    });

    private void Remove(object sender, RoutedEventArgs e) => _ = RunAsync(async ct =>
    {
        if (Drafts.SelectedItem is not DraftRow entry ||
            !Ask("删除本机草稿", $"是否删除「{entry.Label}」？站点上的内容不受影响。")) return;
        _local.Remove(entry);
        await LoadAsync(ct);
    });

    private void Create(object sender, RoutedEventArgs e) =>
        Shell.ShowPage(new WritingPage(_vault, DocumentDraft.New(""), _offline));

    private void Back(object sender, RoutedEventArgs e) => Shell.Locked();
}
