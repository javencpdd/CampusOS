using CampusOS.Personal;

namespace CampusOS.Client.Forum;

public static class Permissions
{
    public const string CampusRead = "posts.campus.read";
    public const string MineRead = "posts.mine.read";
    public const string MineWrite = "posts.mine.write";
    public const string List = "files.list";
    public const string Download = "files.download";
    public const string FilesWrite = "files.write";
    public const string ProfileRead = "profile.read";
    public const string ProfileWrite = "profile.write";

    public static string Label(string scope) => scope switch
    {
        CampusRead => "浏览校园帖子", MineRead => "阅读本人帖子", MineWrite => "发布或修改本人帖子",
        List => "查看文件清单", Download => "下载本人文件", FilesWrite => "上传文件和编辑文档",
        ProfileRead => "查看昵称与简介", ProfileWrite => "修改昵称与简介",
        _ => throw new InvalidDataException("Unsupported scope.")
    };

    internal static void Validate(Authorization auth)
    {
        if (auth.Scopes.Length is < 1 or > 8 || auth.Scopes.Distinct().Count() != auth.Scopes.Length)
            throw new InvalidDataException();
        foreach (string scope in auth.Scopes) Label(scope);
        var resources = auth.Resources;
        foreach (var range in new[] { resources.Boards, resources.Files, resources.Documents })
        {
            if (range.Ids.Length > 100 || range.Ids.Contains(Guid.Empty) || range.Ids.Distinct().Count() != range.Ids.Length ||
                range.All && range.Ids.Length != 0) throw new InvalidDataException();
        }
        if (resources.CreatePosts && !auth.Scopes.Contains(MineWrite) ||
            (resources.CreateDocuments || resources.CreateFiles) && !auth.Scopes.Contains(FilesWrite))
            throw new InvalidDataException();
    }

    internal static Authorization Copy(Authorization value)
    {
        static ResourceSet Clone(ResourceSet set) => new() { All = set.All, Ids = [.. set.Ids] };
        var r = value.Resources;
        return new Authorization
        {
            Scopes = [.. value.Scopes],
            Resources = new Resources
            {
                Boards = Clone(r.Boards), Documents = Clone(r.Documents), Files = Clone(r.Files),
                CreatePosts = r.CreatePosts, CreateFiles = r.CreateFiles, CreateDocuments = r.CreateDocuments
            }
        };
    }

    public static bool Within(Authorization request, Authorization parent)
    {
        static bool Contains(ResourceSet p, ResourceSet c) => p.All || !c.All && c.Ids.All(p.Ids.Contains);
        Validate(request);
        Validate(parent);
        var p = parent.Resources;
        var c = request.Resources;
        return request.Scopes.All(parent.Scopes.Contains) && Contains(p.Boards, c.Boards) &&
            Contains(p.Documents, c.Documents) && Contains(p.Files, c.Files) && (!c.CreatePosts || p.CreatePosts) &&
            (!c.CreateFiles || p.CreateFiles) && (!c.CreateDocuments || p.CreateDocuments);
    }
}
