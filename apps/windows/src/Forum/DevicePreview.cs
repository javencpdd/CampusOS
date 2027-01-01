using CampusOS.Personal;

namespace CampusOS.Client.Forum;

// The confirmation view never receives the device key, access token or mutable
// arrays which will be used for the token exchange.
public sealed record DevicePreview(Uri Origin, string Alias, DeviceAccess Access);

public sealed record DeviceAccess(string Actions, string Creation, string Ranges, string Identifiers)
{
    public static DeviceAccess Describe(Authorization permission)
    {
        Permissions.Validate(permission);
        var r = permission.Resources;
        var ranges = new List<string>();
        var ids = new List<string>();
        void Include(string label, ResourceSet set)
        {
            string count = set.All ? "全部" : set.Ids.Length == 0 ? "无" : $"指定 {set.Ids.Length} 项";
            ranges.Add($"{label}　{count}");
            if (set.Ids.Length == 0) return;
            ids.Add($"{label}编号\n" + string.Join("\n", set.Ids.Select(id => id.ToString("D"))));
        }

        Include("版块", r.Boards);
        Include("独立原件", r.Files);
        Include("文档", r.Documents);
        static string Flag(bool enabled) => enabled ? "允许" : "不允许";
        string[] flags = [$"新建帖子　{Flag(r.CreatePosts)}", $"新建独立原件　{Flag(r.CreateFiles)}",
            $"新建文档　{Flag(r.CreateDocuments)}"];
        var actions = permission.Scopes.Select(scope => scope switch
        {
            Permissions.MineWrite when !r.CreatePosts => "修改本人已有帖子",
            Permissions.FilesWrite when !r.CreateFiles && !r.CreateDocuments => "编辑已有文件和文档",
            _ => Permissions.Label(scope)
        });
        return new DeviceAccess(string.Join("、", actions), string.Join("\n", flags),
            string.Join("\n", ranges), string.Join("\n\n", ids));
    }
}
