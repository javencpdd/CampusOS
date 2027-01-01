using System.Buffers.Binary;
using System.Text;
using CampusOS.Client.Protocol;
using CampusOS.Personal;

namespace CampusOS.Client.Broker;

public sealed record Gesture(string Command, string Tag, string Keyword, Guid? MyPost);
public sealed record VisiblePost(Guid Id, long Revision, string Title);
public sealed record PluginResult(string Summary, VisiblePost[] Posts, WorkerMetrics Metrics);

internal static class GuestProtocol
{
    internal static readonly UTF8Encoding Utf8 = new(false, true);

    internal static byte[] Start(Gesture intent)
    {
        using var output = new MemoryStream();
        using var writer = new BinaryWriter(output, Utf8);
        writer.Write((byte)0x10);
        Short(writer, intent.Command);
        Short(writer, intent.Tag);
        Short(writer, intent.Keyword);
        return output.ToArray();
    }

    internal static byte[] Posts(IReadOnlyList<VisiblePost> posts)
    {
        if (posts.Count > 15) throw new InvalidDataException();
        using var output = new MemoryStream();
        using var writer = new BinaryWriter(output, Utf8);
        writer.Write((byte)0x11);
        writer.Write((ushort)posts.Count);
        foreach (var post in posts)
        {
            writer.Write(post.Id.ToByteArray(bigEndian: true));
            writer.Write(post.Revision);
            Short(writer, post.Title);
        }
        return output.ToArray();
    }

    internal static byte[] Own(PostDetail post)
    {
        using var output = new MemoryStream();
        using var writer = new BinaryWriter(output, Utf8);
        writer.Write((byte)0x13);
        writer.Write(post.Id.ToByteArray(bigEndian: true));
        writer.Write(post.Revision);
        Short(writer, post.Title);
        byte[] body = Utf8.GetBytes(post.Body);
        writer.Write(body.Length);
        writer.Write(body);
        if (output.Length > Limits.Message) throw new InvalidDataException();
        return output.ToArray();
    }

    internal static Guid[] References(byte[] data, Dictionary<Guid, VisiblePost> observed)
    {
        if (data.Length < 3) throw new InvalidDataException();
        int count = BinaryPrimitives.ReadUInt16LittleEndian(data.AsSpan(1));
        if (count is < 1 or > 15 || data.Length != 3 + count * 16) throw new InvalidDataException();
        var result = new Guid[count];
        for (int i = 0; i < count; i++)
        {
            var id = new Guid(data.AsSpan(3 + i * 16, 16), bigEndian: true);
            if (!observed.ContainsKey(id) || result.AsSpan(0, i).Contains(id)) throw new UnauthorizedAccessException();
            result[i] = id;
        }
        return result;
    }

    private static void Short(BinaryWriter writer, string text)
    {
        var bytes = Utf8.GetBytes(text);
        writer.Write(checked((ushort)bytes.Length));
        writer.Write(bytes);
    }
}
