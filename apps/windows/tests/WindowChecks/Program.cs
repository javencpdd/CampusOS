using System.IO;
using System.Text.Json;
using System.Windows;
using System.Windows.Controls;
using System.Windows.Media;
using System.Windows.Media.Imaging;
using System.Windows.Threading;
using CampusOS.Client.Desktop;
using CampusOS.Client.Desktop.Views;
using CampusOS.Client.Forum;
using CampusOS.Client.Vault;
using CampusOS.Personal;

internal static partial class Program
{
    [STAThread]
    private static int Main(string[] args)
    {
        if (args is not ["--native-reading", string directory, string run] || !Guid.TryParseExact(run, "N", out _) ||
            !OperatingSystem.IsWindowsVersionAtLeast(10, 0, 22000) ||
            !Environment.UserInteractive || !Path.IsPathFullyQualified(directory)) return 78;
        var app = new App { ShutdownMode = ShutdownMode.OnExplicitShutdown };
        app.InitializeComponent();
        // Never discover or open the actual Windows user’s saved profiles.
        // Account and draft scenarios use separate temporary stores.
        var temp = Directory.CreateTempSubdirectory("campusos-windows-");
        var protection = new UserProtection();
        var accounts = new Accounts(PersonalSite.ForLocalTesting,
            id => new ProfileStore(temp.FullName, id, protection),
            () => ProfileStore.Discover(temp.FullName, protection));
        var window = new MainWindow(accounts);
        app.MainWindow = window;
        ReadingCounts counts;
        try
        {
            window.Show();
            window.Dispatcher.Invoke(() => { }, DispatcherPriority.ApplicationIdle);
            if (app.Windows.Count != 1 || app.MainWindow != window)
                throw new InvalidOperationException("Unexpected production window");
            var locked = window.Workspace.Content;
            if (locked is not ConnectionPage connection) throw new InvalidOperationException();
            connection.Address.Text = "https://[::1]:9443";
            connection.CheckAddress.RaiseEvent(new RoutedEventArgs(Button.ClickEvent));
            if (!connection.Receiver.Text.EndsWith("https://[::1]:9443", StringComparison.Ordinal) ||
                connection.ImportPane.Visibility != Visibility.Visible) throw new InvalidOperationException();
            connection.Key.Password = "temporary";
            connection.Address.Text = "https://forum.invalid";
            if (connection.Key.Password.Length != 0 || connection.ImportPane.Visibility != Visibility.Collapsed)
                throw new InvalidOperationException();
            connection.Address.Clear();
            foreach (var (width, height) in new[] { (860, 620), (1180, 800) })
            foreach (var mode in new[] { ColorPreference.Light, ColorPreference.Dark })
            {
                string suffix = mode == ColorPreference.Dark ? "-dark" : "";
                CheckColors(window, mode);
                window.Width = width;
                window.Height = height;
                window.Workspace.Content = locked;
                Capture(window, directory, $"desktop-{width}{suffix}");
                var plugins = new PluginPage();
                plugins.Inventory.Text = "当前账号尚未安装插件";
                plugins.Installed.Visibility = Visibility.Collapsed;
                window.Workspace.Content = plugins;
                Capture(window, directory, $"plugins-{width}{suffix}");
                if (plugins.ImportButton.IsEnabled || plugins.Development.IsChecked == true)
                    throw new InvalidOperationException();
                var models = new ModelsPage();
                models.Count.Text = "尚未添加模型";
                models.Connections.Visibility = Visibility.Collapsed;
                models.Alias.Text = "本地示例";
                models.Address.Text = "http://127.0.0.1:11434/v1/chat/completions";
                models.ModelId.Text = "example";
                models.Secret.Password = "temporary";
                models.Address.Text = "https://model.invalid/v1/chat/completions";
                if (models.Secret.Password.Length != 0) throw new InvalidOperationException();
                window.Workspace.Content = models;
                Capture(window, directory, $"models-{width}{suffix}");
            }
            CheckAppearance(window, directory, run);
            CheckImportReview(window, directory);
            CheckDraftCopies(window, directory);
            counts = CheckReading(window, directory);
            var sample = new ReviewWindow(window, "检查模型草稿", "示例模型",
                "仅用于测试文字显示", "原文", "<b>纯文本</b>", "原文", "个人模型草稿", "替换选区", true);
            sample.Loaded += (_, _) => sample.Dispatcher.BeginInvoke(new Action(() =>
            {
                if (!sample.Decline.IsKeyboardFocusWithin || sample.After.IsReadOnly ||
                    !sample.Before.IsReadOnly || sample.EditedText != "<b>纯文本</b>") throw new InvalidOperationException();
                Capture(sample, directory, "review");
                sample.After.Text = "编辑后的文字";
                sample.Accept.RaiseEvent(new RoutedEventArgs(Button.ClickEvent));
            }), DispatcherPriority.ApplicationIdle);
            if (!sample.Present(default) || sample.EditedText != "编辑后的文字") throw new InvalidOperationException();
            using var cancel = new CancellationTokenSource();
            var other = new ReviewWindow(window, "取消测试", "本地", "", "", "示例", "", "内容", "同意");
            other.Loaded += (_, _) => cancel.Cancel();
            try { other.Present(cancel.Token); return 1; }
            catch (OperationCanceledException) when (cancel.IsCancellationRequested) { }
        }
        finally
        {
            window.Close();
            temp.Delete(true);
        }
        Console.WriteLine(JsonSerializer.Serialize(new
        {
            run, scenario = "native-reading", declinedRequests = counts.Declined, approvedRequests = counts.Approved,
            localDrafts = counts.LocalDrafts, offlineReopened = true, deviceDisconnected = true
        }));
        return 0;
    }

    private static void Capture(Window window, string directory, string label)
    {
        window.Dispatcher.Invoke(() => { }, DispatcherPriority.ApplicationIdle);
        window.UpdateLayout();
        var content = (FrameworkElement)window.Content;
        if (content.ActualWidth < 650 || content.ActualHeight < 410) throw new InvalidOperationException();
        var bitmap = new RenderTargetBitmap((int)content.ActualWidth, (int)content.ActualHeight, 96, 96, PixelFormats.Pbgra32);
        bitmap.Render(content);
        var encoder = new PngBitmapEncoder();
        encoder.Frames.Add(BitmapFrame.Create(bitmap));
        using var output = new FileStream(Path.Combine(directory, $"{label}.png"), FileMode.CreateNew, FileAccess.Write);
        encoder.Save(output);
    }
}
