using System.Buffers.Binary;
using System.Security.Cryptography;

namespace CampusOS.Client.Protocol;

public static class ModuleTransfer
{
    public static async Task WriteAsync(Channel pipe, ReadOnlyMemory<byte> module, CancellationToken token)
    {
        if (module.Length is < 8 or > Limits.Package) throw new InvalidDataException();
        var header = new byte[36];
        BinaryPrimitives.WriteInt32LittleEndian(header, module.Length);
        SHA256.HashData(module.Span, header.AsSpan(4));
        await pipe.SendAsync(FrameKind.Module, header, token);
        while (!module.IsEmpty)
        {
            int count = Math.Min(Limits.Message, module.Length);
            await pipe.SendAsync(FrameKind.Block, module[..count], token);
            module = module[count..];
        }
    }

    public static async Task<byte[]> ReadAsync(Channel pipe, byte[] header, CancellationToken token)
    {
        if (header.Length != 36) throw new InvalidDataException();
        int size = BinaryPrimitives.ReadInt32LittleEndian(header);
        if (size is < 8 or > Limits.Package) throw new InvalidDataException();
        var bytes = new byte[size];
        int offset = 0;
        while (offset < bytes.Length)
        {
            var block = (await pipe.ReadAsync(token, FrameKind.Block)).Payload;
            if (block.Length != Math.Min(Limits.Message, size - offset)) throw new InvalidDataException();
            block.CopyTo(bytes, offset);
            offset += block.Length;
        }
        if (!SHA256.HashData(bytes).AsSpan().SequenceEqual(header.AsSpan(4))) throw new InvalidDataException();
        return bytes;
    }
}
