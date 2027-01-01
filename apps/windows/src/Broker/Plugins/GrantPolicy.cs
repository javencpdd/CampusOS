using CampusOS.Client.Forum;
using CampusOS.Client.Plugins;
using CampusOS.PluginPackages;
using CampusOS.Personal;

namespace CampusOS.Client.Broker;

internal static class GrantPolicy
{
    internal static Authorization? Restrict(ForumGrant device, Guid board, string[] allowed)
    {
        string[] scopes = allowed.Where(p => p != Manifest.Storage).ToArray();
        if (scopes.Length == 0)
        {
            if (board != Guid.Empty) throw new UnauthorizedAccessException();
            return null;
        }
        bool posts = scopes.Any(s => s is Permissions.CampusRead or Permissions.MineRead or Permissions.MineWrite);
        if (posts != (board != Guid.Empty)) throw new UnauthorizedAccessException();
        ResourceSet Empty() => new() { All = false, Ids = [] };
        var scope = new Authorization
        {
            Scopes = scopes, Resources = new Resources
            {
                Boards = posts ? new ResourceSet { All = false, Ids = [board] } : Empty(),
                Documents = Empty(), Files = Empty(), CreateDocuments = false,
                CreatePosts = false, CreateFiles = scopes.Contains(Permissions.FilesWrite)
            }
        };
        if (!Permissions.Within(scope, device.Scope)) throw new UnauthorizedAccessException();
        return scope;
    }
}
