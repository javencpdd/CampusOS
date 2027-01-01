using System.Windows;
using CampusOS.Client.Forum;
using CampusOS.Client.Forum.Editing;
using CampusOS.Client.Vault;
using CampusOS.Personal;

namespace CampusOS.Client.Desktop.Views;

public partial class WritingPage : ClientPage
{
    private readonly ProfileStore _vault;
    private readonly string? _offline;
    private PostDraft? _post;
    private DocumentDraft? _document;
    private bool _completed;

    public WritingPage(ProfileStore vault, PostDraft post, Board[] boards, string? offline = null)
    {
        _vault = vault;
        _offline = offline;
        _post = post;
        InitializeComponent();
        Heading.Text = post.PostId == null ? "写帖子" : "编辑本人帖子";
        Context.Text = post.PostId == null ? "新帖默认仅本人可见。" : $"基于站点修订 {post.Revision}，版块和可见范围不可更改。";
        BoardChoice.ItemsSource = boards;
        BoardChoice.SelectedValue = post.BoardId;
        Audience.SelectedIndex = post.Visibility == "owner" ? 0 : 1;
        BoardChoice.IsEnabled = Audience.IsEnabled = post.PostId == null;
        TitleField.Text = post.Title;
        Tags.Text = post.TagLines;
        Body.Text = post.Body;
    }

    public WritingPage(ProfileStore vault, DocumentDraft doc, string? offline = null)
    {
        _vault = vault;
        _offline = offline;
        _document = doc;
        InitializeComponent();
        Heading.Text = doc.DocumentId == null ? "新建文档" : "编辑个人文档";
        Context.Text = doc.DocumentId == null ? "保存时将创建 UTF-8 文本文档。" :
            $"基于站点修订 {doc.Revision}，提交后保留旧版本。重命名请返回文件页。";
        TitleField.MaxLength = 100;
        TitleField.Text = doc.Title;
        TitleField.IsReadOnly = doc.DocumentId != null;
        PostOptions.Visibility = Visibility.Collapsed;
        Body.MaxLength = Downloads.Maximum;
        Body.Text = doc.Body;
    }

    protected override Task LoadAsync(CancellationToken ct)
    {
        if (_offline != null)
        {
            Context.Text = "离线编辑  ·  " + _offline + "  ·  仅保存到本机";
            Submit.Visibility = Visibility.Collapsed;
        }
        else
        {
            Submit.IsEnabled = Session.Primary.Can(_post == null ? Permissions.FilesWrite : Permissions.MineWrite);
            Assistant.Visibility = Visibility.Visible;
            Assistant.Bind(Shell, Session, Body, Models.ModelUse.Rewrite, _post == null ? "文档草稿" : "帖子草稿", RunAsync);
        }
        return Task.CompletedTask;
    }

    private PostDraft CurrentPost()
    {
        var post = _post!.Revise(TitleField.Text, Tags.Text, Body.Text, Audience.SelectedIndex == 0 ? "owner" : "members");
        if (BoardChoice.SelectedItem is Board board && board.Id != post.BoardId)
            post = post with { BoardId = board.Id, BoardName = board.Name, CommandId = Guid.NewGuid() };
        return post;
    }

    private DocumentDraft CurrentDocument() => _document!.Revise(TitleField.Text, Body.Text);

    private void SaveLocal()
    {
        if (_post != null)
        {
            var next = CurrentPost();
            _vault.Save(Slot.PostDraft, next.LocalId, next);
            _post = next;
        }
        else
        {
            var next = CurrentDocument();
            _vault.Save(Slot.DocumentDraft, next.LocalId, next);
            _document = next;
        }
        Tell("草稿已保存到当前站点和账号的本机目录。");
    }

    internal override bool CanLeave()
    {
        if (_completed) return true;
        try
        {
            if (_post != null ? _post != CurrentPost() : _document != CurrentDocument()) SaveLocal();
            return true;
        }
        catch (Exception)
        {
            return Ask("保存失败", "本地草稿未能保存。是否仍要离开并丢弃未保存的修改？");
        }
    }

    private void Save(object sender, RoutedEventArgs e) => _ = RunAsync(ct =>
    {
        SaveLocal();
        return Task.CompletedTask;
    });

    private void Back(object sender, RoutedEventArgs e) =>
        Shell.ShowPage(new DraftsPage(_vault, _offline), _offline == null ? "本地草稿" : null);

    private void SaveCopy(object sender, RoutedEventArgs e) => _ = RunAsync(ct =>
    {
        CopyAsNew();
        return Task.CompletedTask;
    });

    private void CopyAsNew()
    {
        WritingPage copy;
        if (_post != null)
        {
            var next = CurrentPost().SaveAsNew();
            _vault.Save(Slot.PostDraft, next.LocalId, next);
            var board = new Board { Id = next.BoardId, Name = next.BoardName };
            copy = new WritingPage(_vault, next, [board], _offline);
        }
        else
        {
            var next = CurrentDocument().SaveAsNew();
            _vault.Save(Slot.DocumentDraft, next.LocalId, next);
            copy = new WritingPage(_vault, next, _offline);
        }
        // The copy already owns the edits. Suppress navigation autosave on
        // this page so the original local draft keeps its previous contents.
        _completed = true;
        Shell.ShowPage(copy);
        Shell.SetStatus("本机已另存一份新草稿。原内容不会被覆盖。");
    }

    private void Send(object sender, RoutedEventArgs e) => _ = RunAsync(async ct =>
    {
        if (_offline != null) return;
        SaveLocal();
        try
        {
            var result = _post != null
                ? await PostEditor.SubmitAsync(Session, _post, ConfirmAsync, ct)
                : await DocumentEditor.SaveTextAsync(Session, _document!, ConfirmAsync, ct);
            if (result == null || !Active) return;
            _completed = true;
            Submit.IsEnabled = false;
            string outcome = $"站点已保存修订 {result.Revision}。";
            try { _vault.Erase(_post != null ? Slot.PostDraft : Slot.DocumentDraft, _post?.LocalId ?? _document!.LocalId); }
            catch (Exception e) when (e is IOException or UnauthorizedAccessException or InvalidDataException or System.Security.SecurityException)
            {
                outcome += " 未能清除本机副本。请先核对站点结果，不要重复提交。";
            }
            Shell.Go(_post != null ? "我的帖子" : "文件");
            Shell.SetStatus(outcome);
        }
        catch (ReleasedTextUpload released) when (Active && _document != null)
        {
            _document = new LocalDrafts(_vault).AfterRelease(_document, released);
            Tell("本次上传未完成，预留已释放。草稿仍在本机，请核对后重新提交。");
        }
        catch (RevisionConflict e) when (Active)
        {
            Tell($"当前修订为 {e.ServerRevision}，已保留本地草稿。");
            if (new ReviewWindow(Shell, e.Comparison, true).Present(ct)) CopyAsNew();
        }
    });
}
