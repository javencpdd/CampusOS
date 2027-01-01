using System.Windows;
using System.Windows.Input;
using CampusOS.Client.Forum;
using CampusOS.Client.Forum.Editing;
using CampusOS.Personal;

namespace CampusOS.Client.Desktop.Views;

public partial class PostsPage : ClientPage
{
    private readonly bool _mine;
    private sealed record Filter(Guid? Board, string? Tag, string? Keyword);
    private sealed record Row(Guid Id, string Title, string Excerpt, string Context)
    {
        public override string ToString() => Title;
    }

    private readonly List<Board> _boards = [];
    private readonly List<string?> _cursors = [null];
    private Filter? _filter;
    private string? _next;
    private int _page;

    public PostsPage(bool mine)
    {
        _mine = mine;
        InitializeComponent();
        Heading.Text = mine ? "我的帖子" : "发现校园";
        SearchPane.Visibility = mine ? Visibility.Collapsed : Visibility.Visible;
        Previous.IsEnabled = Next.IsEnabled = false;
    }

    protected override async Task LoadAsync(CancellationToken ct)
    {
        var access = Session.Primary;
        bool discover = access.Can(Permissions.CampusRead) || access.Can(Permissions.MineWrite);
        Write.IsEnabled = access.Can(Permissions.MineWrite) && access.Scope.Resources.CreatePosts;
        var browse = access.Can(_mine ? Permissions.MineRead : Permissions.CampusRead);
        if (discover)
        {
            string? after = null;
            do
            {
                var page = await access.UseAsync((api, token) => api.BoardsAsync(after, 50, token), ct);
                _boards.AddRange(page.Items);
                after = page.NextCursor;
            } while (after != null && _boards.Count < 1000);
            if (after != null) Tell("版块过多。当前显示前 1000 个，仍可筛选全部版块。");
            var tags = await access.UseAsync((api, token) => api.TagsAsync(limit: 50, cancellationToken: token), ct);
            TagInput.ItemsSource = tags.Items;
        }
        Boards.ItemsSource = new[] { new Board { Id = Guid.Empty, Name = "全部授权版块" } }.Concat(_boards);
        Boards.SelectedIndex = 0;
        Boards.IsEnabled = _boards.Count > 0;
        if (!browse)
        {
            Tell("本设备未开通当前列表的读取权限，请在账号与设备中核对。");
            return;
        }
        await PageAsync(0, ct);
    }

    private Filter Current()
    {
        static string? Text(string value) => string.IsNullOrWhiteSpace(value) ? null : value.Trim();
        Guid? board = (Boards.SelectedItem as Board)?.Id;
        return new Filter(board == Guid.Empty ? null : board, Text(TagInput.Text), _mine ? null : Text(Keyword.Text));
    }

    private async Task PageAsync(int index, CancellationToken ct)
    {
        var filter = Current();
        if (filter != _filter) index = 0;
        if (index < 0 || index > _page + 1) return;
        var cursor = index > _page ? _next : _cursors[index];
        if (index > 0 && cursor == null) return;
        var result = await Session.Primary.UseAsync((api, token) => _mine
            ? api.MyPostsAsync(filter.Board, cursor, 20, filter.Tag, token)
            : api.SearchAsync(filter.Board, cursor, 20, filter.Keyword, filter.Tag, token), ct);
        ct.ThrowIfCancellationRequested();
        if (index >= _cursors.Count) _cursors.Add(cursor);
        else _cursors[index] = cursor;
        _filter = filter;
        _page = index;
        _next = result.NextCursor;
        Previous.IsEnabled = index > 0;
        Next.IsEnabled = _next != null;
        Results.ItemsSource = result.Items.Select(item =>
        {
            string tags = string.Join("  ", item.Tags.Select(t => "#" + t));
            string visibility = item.Visibility == "owner" ? "仅本人" : "校园";
            return new Row(item.Id, item.Title, item.Excerpt, $"{item.Board.Name}   ·   {visibility}   ·   {item.UpdatedAt.LocalDateTime:g}   {tags}");
        }).ToArray();
        if (result.Items.Length > 0) Results.SelectedIndex = 0;
        Count.Text = result.Items.Length == 0 ? (_next == null ? "没有符合条件的帖子" : "本页无可见内容，可继续翻页") :
            $"第 {index + 1} 页   ·   {result.Items.Length} 条";
    }

    private void Search(object sender, RoutedEventArgs e) => _ = RunAsync(ct => PageAsync(0, ct));
    private void NextPage(object sender, RoutedEventArgs e) => _ = RunAsync(ct => PageAsync(_page + 1, ct));
    private void PreviousPage(object sender, RoutedEventArgs e) => _ = RunAsync(ct => PageAsync(_page - 1, ct));
    private void OpenWithKey(object sender, KeyEventArgs e)
    {
        if (e.Key == Key.Enter) { e.Handled = true; Read(sender, e); }
    }

    private void Read(object sender, RoutedEventArgs e) => _ = RunAsync(async ct =>
    {
        if (Results.SelectedItem is not Row row) { Tell("请先选择一篇帖子。"); return; }
        var detail = await Session.Primary.UseAsync((api, token) => _mine ? api.MyPostAsync(row.Id, token) :
            api.CampusPostAsync(row.Id, token), ct);
        if (Active) Shell.ShowPage(new ReaderPage(detail, _mine), _mine ? "我的帖子" : "发现");
    });

    private void New(object sender, RoutedEventArgs e)
    {
        if (_boards.Count == 0) { Tell("没有可发布的版块。"); return; }
        var choice = Boards.SelectedItem is Board selected && selected.Id != Guid.Empty ? selected : _boards[0];
        Shell.ShowPage(new WritingPage(Session.Vault, PostDraft.New(choice), _boards.ToArray()), "我的帖子");
    }
}
