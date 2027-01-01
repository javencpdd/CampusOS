using System.Windows;
using System.Windows.Threading;
using CampusOS.Client.Desktop;
using CampusOS.Client.Desktop.Views;
using CampusOS.Client.Forum;
using CampusOS.Personal;

internal static partial class Program
{
    private static void CheckImportReview(MainWindow window, string directory)
    {
        var board = Guid.Parse("f15f67f2-7520-4bd5-b1fc-1810c648beb8");
        var access = DeviceAccess.Describe(new Authorization
        {
            Scopes = [Permissions.CampusRead, Permissions.MineRead, Permissions.MineWrite],
            Resources = new Resources
            {
                Boards = new ResourceSet { All = false, Ids = [board] },
                Documents = new ResourceSet { All = false, Ids = [] },
                Files = new ResourceSet { All = false, Ids = [] },
                CreateDocuments = false, CreateFiles = false, CreatePosts = true
            }
        });
        var preview = new DevicePreview(new Uri("https://forum.invalid/"), "示例账号", access);
        var dialog = ConnectionPage.ReviewDevice(window, preview);
        dialog.Loaded += (_, _) => dialog.Dispatcher.BeginInvoke(new Action(() =>
        {
            if (!dialog.Decline.IsKeyboardFocusWithin || !dialog.Before.IsReadOnly || !dialog.After.IsReadOnly ||
                dialog.Destination.Text != "https://forum.invalid" || !dialog.Target.Text.Contains(preview.Alias) ||
                !dialog.Before.Text.Contains("新建帖子　允许") || !dialog.After.Text.Contains(board.ToString("D")) ||
                !dialog.After.Text.Contains("文档　无")) throw new InvalidOperationException("Incomplete device preview.");
            Capture(dialog, directory, "device-review");
            InvokeButton(dialog.Decline);
        }), DispatcherPriority.ApplicationIdle);
        if (dialog.Present(default)) throw new InvalidOperationException("Review cancellation was not respected.");
    }
}
