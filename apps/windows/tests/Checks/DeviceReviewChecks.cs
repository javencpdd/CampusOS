using CampusOS.Client.Forum;
using CampusOS.Personal;

internal static class DeviceReviewChecks
{
    internal static Authorization Example()
    {
        return new Authorization
        {
            Scopes = [Permissions.MineRead, Permissions.MineWrite, Permissions.FilesWrite],
            Resources = new Resources
            {
                Boards = new ResourceSet { All = false, Ids = [Guid.NewGuid(), Guid.NewGuid()] },
                Documents = new ResourceSet { All = true, Ids = [] },
                Files = new ResourceSet { All = false, Ids = [] },
                CreateDocuments = false, CreateFiles = false, CreatePosts = false
            }
        };
    }

    internal static void Verify()
    {
        var permissions = Example();
        var preview = DeviceAccess.Describe(permissions);
        True(preview.Actions == "阅读本人帖子、修改本人已有帖子、编辑已有文件和文档");
        True(preview.Creation == "新建帖子　不允许\n新建独立原件　不允许\n新建文档　不允许");
        True(preview.Ranges == "版块　指定 2 项\n独立原件　无\n文档　全部");
        True(preview.Identifiers == "版块编号\n" + string.Join("\n", permissions.Resources.Boards.Ids));
        permissions.Resources.Boards.Ids[0] = Guid.Empty;
        Throws<InvalidDataException>(() => DeviceAccess.Describe(permissions));
        True(!preview.Identifiers.Contains(Guid.Empty.ToString()));
        var accounts = new Accounts(_ => throw new InvalidOperationException(), _ => throw new InvalidOperationException(), () => []);
        foreach (var alias in new[] { "   ", "cosd1_test", "CoSa1_test", "名称\u202E号", "站点\u2029编号" })
            Throws<ArgumentException>(() => accounts.ImportAsync(new Uri("https://campus.invalid"), alias,
                "temporary", (_, _) => Task.FromResult(true), default));
    }
}
