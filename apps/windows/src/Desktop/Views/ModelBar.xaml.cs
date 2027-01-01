using System.Windows;
using System.Windows.Controls;
using CampusOS.Client.Forum;
using CampusOS.Client.Forum.Editing;
using CampusOS.Client.Models;
using CampusOS.Client.Vault;

namespace CampusOS.Client.Desktop.Views;

public partial class ModelBar : UserControl
{
    private MainWindow _shell = null!;
    private ForumSession _session = null!;
    private PersonalModels _models = null!;
    private TextBox _body = null!;
    private ModelUse _use;
    private string _source = "";
    private Func<Func<CancellationToken, Task>, Task> _run = null!;

    public ModelBar() => InitializeComponent();

    internal void Bind(MainWindow shell, ForumSession session, TextBox body, ModelUse use, string source,
        Func<Func<CancellationToken, Task>, Task> run)
    {
        _shell = shell;
        _session = session;
        _models = new PersonalModels(session.Vault, session.Identity.Origin, session.Lifetime);
        _body = body;
        _source = source;
        _use = use;
        _run = run;
        try
        {
            var choices = _models.List(out int skipped).Where(c => c.Settings.Uses.HasFlag(use)).ToArray();
            if (skipped != 0) shell.SetStatus("部分模型设置无法读取，请在「模型」中核对。");
            if (choices.Length == 0) { Visibility = Visibility.Collapsed; return; }
            Guide.Text = skipped == 0 ? "个人模型" : "部分配置已跳过，请重新选择模型";
            Targets.ItemsSource = choices;
            Targets.SelectedIndex = skipped == 0 ? 0 : -1;
        }
        catch (Exception)
        {
            // A damaged optional model profile must not block reading or editing.
            Visibility = Visibility.Collapsed;
            shell.SetStatus("无法加载个人模型配置，仍可使用论坛功能。");
            return;
        }
        bool summary = _use == ModelUse.Summarize;
        UseSelection.Content = summary ? "概括选区" : "改写选区";
        UseDraft.Visibility = summary ? Visibility.Collapsed : Visibility.Visible;
        Configure.Visibility = summary ? Visibility.Visible : Visibility.Collapsed;
    }

    private void Settings(object sender, RoutedEventArgs e) => _shell.Go("模型");

    private void Request(object sender, RoutedEventArgs e) => _ = _run(async ct =>
    {
        if (Targets.SelectedItem is not Connection target)
        {
            _shell.SetStatus("请先选择一个可用的个人模型。");
            Targets.Focus();
            return;
        }
        bool entire = sender == UseDraft && _use == ModelUse.Rewrite;
        string original = _body.Text;
        int start = entire ? 0 : _body.SelectionStart;
        int length = entire ? original.Length : _body.SelectionLength;
        if (length == 0)
        {
            _shell.SetStatus(entire ? "请先输入正文。" : "请先选中需要发送的文字。");
            return;
        }
        string selected = original.Substring(start, length);
        string source = _source + (entire ? "  ·  全部正文" : $"  ·  选区 {start + 1}–{start + length}");
        var result = await _models.CompleteAsync(target, _use, source, selected, ConfirmSend, ct);
        ct.ThrowIfCancellationRequested();
        _session.Lifetime.ThrowIfCancellationRequested();
        if (result == null || !IsLoaded) return;
        var summary = _use == ModelUse.Summarize;
        var confirm = new ReviewWindow(_shell, "检查模型草稿", target.Display,
            "右侧可以直接编辑。请核对内容，客户端不会自动提交。", selected, result, "原文", "个人模型草稿",
            summary ? "保存为本地文档草稿" : "替换编辑器中的原文", editable: true);
        if (!confirm.Present(ct)) return;
        ct.ThrowIfCancellationRequested();
        _session.Lifetime.ThrowIfCancellationRequested();
        if (string.IsNullOrWhiteSpace(confirm.EditedText)) { _shell.SetStatus("没有可应用的文字，已保留原文。"); return; }
        if (summary)
        {
            var copy = DocumentDraft.New($"阅读摘要 {DateTime.Now:yyyy-MM-dd HH-mm}", confirm.EditedText);
            _session.Vault.Save(Slot.DocumentDraft, copy.LocalId, copy);
            _shell.SetStatus("摘要已另存到「本地草稿」，未上传到站点。");
            return;
        }
        if (_body.Text != original || original.Length - length + confirm.EditedText.Length > _body.MaxLength)
        {
            _shell.SetStatus("正文已变化或替换后超长，已保留原文。");
            return;
        }
        _body.Select(start, length);
        _body.SelectedText = confirm.EditedText;
        _body.Select(start, confirm.EditedText.Length);
        _shell.SetStatus("已替换编辑器选区，可以撤销。提交到站点前还会单独核对。");
    });

    private Task<bool> ConfirmSend(ModelPreview preview, CancellationToken ct) => Dispatcher.InvokeAsync(() =>
    {
        var model = preview.Target.Settings;
        return IsLoaded && new ReviewWindow(_shell, "仅发送以下两段文字", model.Endpoint,
            $"模型   {model.Model}    ·    {model.Alias}\n来源   {_session.Account.Display}   ·   {preview.Source}\n" +
            "来源仅供核对。请确认接收方可信，服务商可能保留所发内容。",
            preview.Instruction, preview.Text, "系统提示", "你的文字", "同意本次发送").Present(ct);
    }).Task;
}
