using System.Security.Cryptography;
using System.Windows;
using System.Windows.Controls;
using CampusOS.Client.Forum;
using CampusOS.Client.Forum.Editing;
using CampusOS.Personal;

namespace CampusOS.Client.Desktop.Views;

public class ClientPage : UserControl
{
    public ClientPage() => SetResourceReference(ForegroundProperty, "Ink");

    private CancellationTokenSource? _request;
    private bool _detached;
    protected MainWindow Shell { get; private set; } = null!;
    protected ForumSession Session { get; private set; } = null!;
    protected bool Active => !_detached;

    internal void Attach(MainWindow window, ForumSession? session)
    {
        Shell = window;
        Session = session!;
        _ = RunAsync(LoadAsync);
    }

    internal virtual bool CanLeave() => true;
    internal virtual void Detach()
    {
        _detached = true;
        Stop();
    }
    internal void Stop() => _request?.Cancel();

    protected virtual Task LoadAsync(CancellationToken ct) => Task.CompletedTask;

    protected void Tell(string text)
    {
        if (Active) Shell.SetStatus(text);
    }

    protected async Task RunAsync(Func<CancellationToken, Task> action)
    {
        if (!Active || _request != null) return;
        using var request = new CancellationTokenSource();
        _request = request;
        IsEnabled = false;
        Shell.SetWorking(true);
        try { await action(request.Token); }
        catch (OperationCanceledException)
        {
            Tell("操作已取消。如果已提交，请刷新核对结果。");
        }
        catch (Exception e)
        {
            Tell(UserMessage(e));
        }
        finally
        {
            _request = null;
            if (Active)
            {
                Shell.SetWorking(false);
                IsEnabled = true;
            }
        }
    }

    internal static string UserMessage(Exception error) => error switch
    {
        Models.ModelException problem => problem.Failure switch
        {
            Models.ModelFailure.Settings => "请检查别名、模型 ID 和使用场景。最多保存 12 个不同别名的连接。",
            Models.ModelFailure.Destination => "请填写完整、规范的 HTTPS 聊天接口地址或带端口的本机回环地址。不能使用本站接口。",
            Models.ModelFailure.Credential => "请检查服务商密钥。论坛密钥不能用于个人模型。",
            Models.ModelFailure.Stale => "模型配置已变化，请重新选择连接。",
            Models.ModelFailure.Input => "每次发送 1 至 20000 个字符，请移除控制字符和论坛密钥。",
            Models.ModelFailure.Redirect => "已拒绝模型服务的重定向，未向新地址转发内容。",
            Models.ModelFailure.Rejected => "模型服务拒绝了请求。请检查模型 ID、密钥和服务配额。",
            Models.ModelFailure.Timeout => "模型请求超时，已保留原文。",
            Models.ModelFailure.InvalidResponse => "模型未返回完整的纯文本回答，已保留原文。请检查角色和结束原因。",
            _ => "无法连接个人模型或响应过大，已保留原文。"
        },
        PersonalApiException { Code: "unsupported_version" } => "站点接口版本与当前客户端不匹配，请更新客户端。",
        PersonalApiException { Code: "redirect_refused" } => "已拒绝页面跳转，请检查站点地址。",
        PersonalApiException e => (e.Status switch
        {
            400 => "站点未接受输入，请检查长度、标签和目标信息。",
            401 => "凭据已失效，请返回账号与设备重新连接。",
            403 => "授权范围不足。请在浏览器核对已授权设备。",
            404 => "内容不存在或已不可见。",
            409 => "内容或修订已变化，请重新读取后核对。保留了本地修改。",
            413 => "内容超过站点限制。",
            429 => $"请求过于频繁。请稍候再试{(e.RetryAfter.HasValue ? $"（约 {Math.Ceiling(e.RetryAfter.Value.TotalSeconds)} 秒）" : "")}。",
            _ => "站点暂时不可用或响应异常。请先核对写入结果，再决定是否重试。"
        }) + (e.RequestId.HasValue ? $"  请求编号 {e.RequestId:D}" : ""),
        UnauthorizedAccessException => "权限不足，请核对设备授权和本机目录权限。",
        CryptographicException => "无法读取当前 Windows 用户的本地保护数据。",
        InvalidDataException => "数据校验失败，请确认来源、格式与版本。",
        ArgumentException or FormatException => "请检查输入内容和格式。",
        TimeoutException => "操作超时，已停止本次请求。",
        System.IO.IOException => "文件读写未完成。请检查文件类型、位置和可用空间。",
        _ => "操作没有完成。请保留本地内容并核对当前状态。"
    };

    protected Task<bool> ConfirmAsync(Review review, CancellationToken token) =>
        Dispatcher.InvokeAsync(() => Active && new ReviewWindow(Shell, review, false).Present(token)).Task;

    protected bool Ask(string title, string question) =>
        MessageBox.Show(Shell, question, title, MessageBoxButton.YesNo, MessageBoxImage.Question,
            MessageBoxResult.No) == MessageBoxResult.Yes;
}
