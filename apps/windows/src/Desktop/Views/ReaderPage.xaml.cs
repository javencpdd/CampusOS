using System.Diagnostics;
using System.Windows;
using CampusOS.Client.Forum;
using CampusOS.Client.Forum.Editing;
using CampusOS.Personal;

namespace CampusOS.Client.Desktop.Views;

public partial class ReaderPage : ClientPage
{
    private readonly PostDetail _post;
    private readonly bool _mine;

    public ReaderPage(PostDetail post, bool mine)
    {
        _post = post;
        _mine = mine;
        InitializeComponent();
        Title.Text = post.Title;
        string audience = post.Visibility == "owner" ? "仅本人" : "全站成员";
        Description.Text = $"{post.Board.Name}   ·   {audience}   ·   修订 {post.Revision}   ·   {post.UpdatedAt.LocalDateTime:g}\n" +
            string.Join("  ", post.Tags.Select(tag => "#" + tag));
        Body.Text = post.Body;
    }

    protected override Task LoadAsync(CancellationToken ct)
    {
        Assistant.Bind(Shell, Session, Body, Models.ModelUse.Summarize, $"帖子 {_post.Id:D}  ·  修订 {_post.Revision}", RunAsync);
        Edit.Visibility = _mine && _post.Kind == "post" && !_post.Archived &&
            Session.Primary.Can(Permissions.MineWrite) ? Visibility.Visible : Visibility.Collapsed;
        return Task.CompletedTask;
    }

    private void Back(object sender, RoutedEventArgs e) => Shell.Go(_mine ? "我的帖子" : "发现");
    private void Revise(object sender, RoutedEventArgs e) =>
        Shell.ShowPage(new WritingPage(Session.Vault, PostDraft.From(_post), [_post.Board]), "我的帖子");

    private void Web(object sender, RoutedEventArgs e) => _ = RunAsync(ct =>
    {
        // Never pass a server-provided URL or shell arguments to the OS.
        var link = new Uri(Session.Identity.Origin, "/threads/" + _post.Id.ToString("D"));
        if (link.Scheme != Uri.UriSchemeHttps) throw new InvalidDataException();
        using var browser = Process.Start(new ProcessStartInfo(link.AbsoluteUri) { UseShellExecute = true });
        return Task.CompletedTask;
    });
}
