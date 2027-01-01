using System.Windows;
using System.Windows.Controls;
using System.Windows.Automation;
using CampusOS.Client.Broker;

namespace CampusOS.Client.Desktop.Views;

public partial class IsolationNotice : UserControl
{
    private CancellationTokenSource? _pending;
    internal event Action? Changed;
    internal PluginExecutor? Executor { get; private set; }

    public IsolationNotice() => InitializeComponent();

    private async void Check(object sender, RoutedEventArgs e)
    {
        using var source = new CancellationTokenSource();
        _pending = source;
        Verify.IsEnabled = false;
        AutomationProperties.SetItemStatus(Outcome, "checking");
        Outcome.Text = "正在核对受限进程…";
        Executor = null;
        Changed?.Invoke();
        try
        {
            var result = await PluginExecutor.VerifyAsync(source.Token);
            if (source.IsCancellationRequested) return;
            Executor = result;
            Changed?.Invoke();
            AutomationProperties.SetItemStatus(Outcome, "passed");
            Outcome.Text = "检查通过，可按授权运行本地插件";
        }
        catch (OperationCanceledException) when (source.IsCancellationRequested) { }
        catch (Exception)
        {
            AutomationProperties.SetItemStatus(Outcome, "failed");
            Outcome.Text = "隔离检查未通过，已禁止插件运行。请使用标准用户检查客户端安装。";
        }
        finally
        {
            _pending = null;
            Verify.IsEnabled = true;
        }
    }

    private void Cancel(object sender, RoutedEventArgs e)
    {
        AutomationProperties.SetItemStatus(Outcome, "idle");
        Outcome.Text = "未检查，插件已停用";
        Executor = null;
        _pending?.Cancel();
        Changed?.Invoke();
    }
}
