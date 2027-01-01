using System.Text.Json;
using CampusOS.Client.Plugins;
using CampusOS.PluginPackages;

namespace CampusOS.Client.Broker;

public sealed partial class PluginHost
{
    // This path never opens a forum grant or any plugin's private references.
    public Task<PluginResult> DemoAsync(Installation item, string command, CancellationToken ct) =>
        ExclusiveAsync(false, async token =>
        {
            var package = _catalog.Open(item, Development);
            var manifest = package.Manifest;
            if (!manifest.Commands.Any(c => c.Id == command)) throw new ArgumentException(nameof(command));
            using var data = typeof(PluginHost).Assembly.GetManifestResourceStream("sample-posts.json")!;
            var posts = JsonSerializer.Deserialize<VisiblePost[]>(data) ?? throw new InvalidDataException();
            var delivered = new Dictionary<Guid, VisiblePost>();
            VisiblePost[]? output = null;
            var metrics = await RequireWorker()(package.Module, GuestProtocol.Start(new Gesture(command, "校园", "", null)),
                (action, _) =>
                {
                    if (output != null) throw new InvalidDataException();
                    if (action is [1] && manifest.Permissions.Contains("posts.campus.read"))
                    {
                        foreach (var post in posts) delivered[post.Id] = post;
                        return Task.FromResult<byte[]?>(GuestProtocol.Posts(posts));
                    }
                    if (action is [0]) output = delivered.Values.ToArray();
                    else if (action is [2, ..] && manifest.Permissions.Contains(Manifest.Storage))
                        output = GuestProtocol.References(action, delivered).Select(id => delivered[id]).ToArray();
                    else throw new UnauthorizedAccessException();
                    return Task.FromResult<byte[]?>(null);
                }, token);
            return new PluginResult("离线样例完成。全部为虚构数据，未保存收藏。", output ?? throw new InvalidDataException(), metrics);
        }, ct);
}
