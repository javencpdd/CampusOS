using Microsoft.Win32;
using System.Windows;
using System.Windows.Controls;
using CampusOS.Client.Forum;
using CampusOS.Client.Forum.Editing;
using CampusOS.Personal;

namespace CampusOS.Client.Desktop.Views;

public partial class FilesPage : ClientPage
{
    private sealed record Row(string Title, string Description, FileTarget Target, DocumentInfo? Document)
    {
        public override string ToString() => Title;
    }

    private readonly List<string?> _cursors = [null];
    private int _index;
    private string? _next;
    private bool _originals;
    public FilesPage() => InitializeComponent();

    protected override Task LoadAsync(CancellationToken ct)
    {
        var primary = Session.Primary;
        Write.IsEnabled = primary.Can(Permissions.FilesWrite) && primary.Scope.Resources.CreateDocuments;
        Upload.IsEnabled = primary.Can(Permissions.FilesWrite) && primary.Scope.Resources.CreateFiles;
        Selection();
        return ShowAsync(false, 0, ct);
    }

    private async Task ShowAsync(bool originals, int page, CancellationToken ct)
    {
        if (!Session.Primary.Can(Permissions.List))
        {
            Next.IsEnabled = Previous.IsEnabled = false;
            Tell("设备没有查看文件清单的权限。");
            return;
        }
        if (page < 0 || page > _index + 1) return;
        var cursor = page == 0 ? null : page > _index ? _next : _cursors[page];
        if (page > 0 && cursor == null) return;
        Row[] rows;
        if (originals)
        {
            var files = await Session.Primary.UseAsync((api, token) => api.FilesAsync(cursor, 25, token), ct);
            _next = files.NextCursor;
            rows = files.Items.Select(file => new Row(file.Name,
                $"{file.MediaType}    ·    {file.Size:N0} 字节    ·    {file.CreatedAt.LocalDateTime:g}",
                FileTarget.Of(file), null)).ToArray();
        }
        else
        {
            var docs = await Session.Primary.UseAsync((api, token) => api.DocumentsAsync(cursor, 25, token), ct);
            _next = docs.NextCursor;
            rows = docs.Items.Select(doc => new Row(doc.Title,
                $"{doc.Current.Name}    ·    第 {doc.Current.Number} 版    ·    {doc.Current.Size:N0} 字节    ·    {doc.UpdatedAt.LocalDateTime:g}",
                FileTarget.Of(doc), doc)).ToArray();
        }
        ct.ThrowIfCancellationRequested();
        if (page >= _cursors.Count) _cursors.Add(cursor);
        else _cursors[page] = cursor;
        _index = page;
        _originals = originals;
        PageInfo.Text = $"{(originals ? "原件" : "文档")}  ·  第 {page + 1} 页  ·  {rows.Length} 项";
        Library.ItemsSource = rows;
        Previous.IsEnabled = page > 0;
        Next.IsEnabled = _next != null;
        if (rows.Length != 0) Library.SelectedIndex = 0;
        Selection();
    }

    private void Selection()
    {
        var row = Library.SelectedItem as Row;
        var primary = Session.Primary;
        Details.Text = row == null ? "选择一项文件进行操作" : $"{row.Title}   ·   修订 {row.Target.Revision}";
        Download.IsEnabled = row != null && primary.Can(Permissions.Download);
        OpenText.IsEnabled = row?.Target.MediaType == "text/plain" && Download.IsEnabled;
        OpenText.Content = row?.Document == null ? "复制到文档草稿" : "编辑文本";
        ReplaceFile.IsEnabled = row?.Document != null && primary.Can(Permissions.FilesWrite);
        RenameBar.Visibility = ReplaceFile.IsEnabled ? Visibility.Visible : Visibility.Collapsed;
        ProposedTitle.Text = row?.Document?.Title ?? "";
    }

    private void Selected(object sender, SelectionChangedEventArgs e) => Selection();
    private void Documents(object sender, RoutedEventArgs e) => _ = RunAsync(ct => ShowAsync(false, 0, ct));
    private void Originals(object sender, RoutedEventArgs e) => _ = RunAsync(ct => ShowAsync(true, 0, ct));
    private void NextPage(object sender, RoutedEventArgs e) => _ = RunAsync(ct => ShowAsync(_originals, _index + 1, ct));
    private void PreviousPage(object sender, RoutedEventArgs e) => _ = RunAsync(ct => ShowAsync(_originals, _index - 1, ct));

    private void Save(object sender, RoutedEventArgs e) => _ = RunAsync(async ct =>
    {
        if (Library.SelectedItem is not Row row) return;
        var name = row.Target.SuggestedName;
        var ext = Path.GetExtension(name);
        var dialog = new SaveFileDialog
        {
            Title = "保存到本机", FileName = name, DefaultExt = ext, OverwritePrompt = true,
            AddExtension = true, CheckPathExists = true, Filter = $"文件 (*{ext})|*{ext}"
        };
        if (dialog.ShowDialog(Shell) != true) return;
        await Downloads.SaveAsync(Session, row.Target, dialog.FileName, File.Exists(dialog.FileName), ct);
        Tell("下载完成。文件不会自动打开。");
    });

    private void New(object sender, RoutedEventArgs e) =>
        Shell.ShowPage(new WritingPage(Session.Vault, DocumentDraft.New("")), "文件");

    private void Edit(object sender, RoutedEventArgs e) => _ = RunAsync(async ct =>
    {
        if (Library.SelectedItem is not Row row) return;
        string body = await Downloads.ReadTextAsync(Session.Primary, row.Target, ct);
        var draft = row.Document == null ? DocumentDraft.New(Path.GetFileNameWithoutExtension(row.Target.Name), body) :
            DocumentDraft.From(row.Document, body);
        if (Active) Shell.ShowPage(new WritingPage(Session.Vault, draft), "文件");
    });

    private void Rename(object sender, RoutedEventArgs e) => _ = RunAsync(async ct =>
    {
        if (Library.SelectedItem is not Row { Document: { } doc }) return;
        if (await DocumentEditor.RenameAsync(Session, doc, ProposedTitle.Text.Trim(), ConfirmAsync, ct) == null) return;
        await ShowAsync(false, 0, ct);
        Tell("文档已重命名。");
    });

    private void Send(object sender, RoutedEventArgs e) => _ = RunAsync(ct => UploadAsync(null, ct));
    private void Replace(object sender, RoutedEventArgs e)
    {
        if (Library.SelectedItem is Row { Document: { } doc }) _ = RunAsync(ct => UploadAsync(doc, ct));
    }

    private async Task UploadAsync(DocumentInfo? target, CancellationToken ct)
    {
        var dialog = new OpenFileDialog
        {
            CheckFileExists = true, Multiselect = false, Title = target == null ? "上传原件" : "选择新版本",
            Filter = "支持的文件|*.txt;*.pdf;*.png;*.jpg;*.jpeg"
        };
        if (dialog.ShowDialog(Shell) != true) return;
        try
        {
            var upload = await DocumentEditor.UploadFileAsync(Session, dialog.FileName, target, null, ConfirmAsync, ct);
            if (upload == null) return;
            await ShowAsync(target == null, 0, ct);
            Tell(target == null ? "已上传独立原件。" : $"已追加新版本。当前修订 {upload.Revision}。");
        }
        catch (RevisionConflict e)
        {
            await ShowAsync(false, 0, ct);
            Tell($"站点已更新到修订 {e.ServerRevision}，未覆盖。请核对后重新选择文件。");
        }
    }
}
