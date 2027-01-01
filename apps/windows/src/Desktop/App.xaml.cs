using System.Runtime.InteropServices;
using System.Security.Principal;
using System.Windows;
using Microsoft.Win32;

namespace CampusOS.Client.Desktop;

public partial class App : Application
{
    private Mutex? _lock;
    protected override void OnStartup(StartupEventArgs e)
    {
        base.OnStartup(e);
        // Dispatcher startup also runs when the native acceptance harness
        // pumps its own preview window. Never create a second, live client.
        if (MainWindow is MainWindow { PreviewOnly: true })
        {
            RefreshColors();
            return;
        }
        if (!OperatingSystem.IsWindowsVersionAtLeast(10, 0, 22000) ||
            RuntimeInformation.OSArchitecture != Architecture.X64 || RuntimeInformation.ProcessArchitecture != Architecture.X64)
        {
            MessageBox.Show("请在 Windows 11 x64 上运行校园论坛客户端。", "CampusOS");
            Shutdown(78);
            return;
        }
        using var identity = WindowsIdentity.GetCurrent();
        _lock = new Mutex(false, @"Local\CampusOS.Desktop." + identity.User!.Value, out bool first);
        if (!first)
        {
            MessageBox.Show("客户端已经打开，请回到现有窗口。", "CampusOS");
            Shutdown();
            return;
        }
        RefreshColors();
        SystemEvents.UserPreferenceChanged += OnWindowsColors;
        SystemParameters.StaticPropertyChanged += OnSystemParameters;
        MainWindow = new MainWindow();
        MainWindow.Show();
    }

    protected override void OnExit(ExitEventArgs e)
    {
        SystemEvents.UserPreferenceChanged -= OnWindowsColors;
        SystemParameters.StaticPropertyChanged -= OnSystemParameters;
        _lock?.Dispose();
        base.OnExit(e);
    }
}
