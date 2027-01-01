using System.Buffers.Binary;

namespace CampusOS.Client.Protocol;

public static class Limits
{
    public const int Message = 256 << 10;
    public const int Package = 8 << 20;
    public const int LinearMemory = 64 << 20;
    public const int Calls = 20;
    public const ulong Fuel = 25_000_000;
    public const int ProcessMemory = 384 << 20;
    public const int BootSeconds = 12;
    public const int StepSeconds = 3;
    public const int ActionSeconds = 45;
    public const int InvocationSeconds = 120;
}

public enum FrameKind : uint
{
    Hello = 1, Ready, Module, Block, Loaded, Input, Result, Close, Audit, Report
}

public sealed record Frame(FrameKind Kind, byte[] Payload);

// The only two endpoints are inherited handles. Each direction has a separate
// counter. A failed read poisons the channel and must terminate the process.
public sealed class Channel
{
    private const uint Magic = 0x01534f43;
    private const int HeaderSize = 32;
    private readonly Stream _read;
    private readonly Stream _write;
    private uint _sent;
    private uint _received;
    private Guid _invocation;

    private Channel(Stream read, Stream write, Guid id)
    {
        _read = read;
        _write = write;
        _invocation = id;
    }

    public static Channel ForHost(Stream read, Stream write) => new(read, write, Guid.NewGuid());
    public static Channel ForWorker(Stream read, Stream write) => new(read, write, Guid.Empty);

    public async Task SendAsync(FrameKind kind, ReadOnlyMemory<byte> body, CancellationToken token)
    {
        if (_invocation == Guid.Empty || !Enum.IsDefined(kind) || body.Length > Limits.Message) throw Invalid();
        var header = new byte[HeaderSize];
        BinaryPrimitives.WriteUInt32LittleEndian(header, Magic);
        _invocation.TryWriteBytes(header.AsSpan(4, 16));
        BinaryPrimitives.WriteUInt32LittleEndian(header.AsSpan(20), checked(++_sent));
        BinaryPrimitives.WriteUInt32LittleEndian(header.AsSpan(24), (uint)kind);
        BinaryPrimitives.WriteInt32LittleEndian(header.AsSpan(28), body.Length);
        await _write.WriteAsync(header, token).ConfigureAwait(false);
        if (!body.IsEmpty) await _write.WriteAsync(body, token).ConfigureAwait(false);
        await _write.FlushAsync(token).ConfigureAwait(false);
    }

    public async Task<Frame> ReadAsync(CancellationToken token, params FrameKind[] allowed)
    {
        var header = new byte[HeaderSize];
        await _read.ReadExactlyAsync(header, token).ConfigureAwait(false);
        var id = new Guid(header.AsSpan(4, 16));
        var kind = (FrameKind)BinaryPrimitives.ReadUInt32LittleEndian(header.AsSpan(24));
        int size = BinaryPrimitives.ReadInt32LittleEndian(header.AsSpan(28));
        if (BinaryPrimitives.ReadUInt32LittleEndian(header) != Magic || id == Guid.Empty ||
            (_invocation == Guid.Empty ? kind != FrameKind.Hello : id != _invocation) ||
            BinaryPrimitives.ReadUInt32LittleEndian(header.AsSpan(20)) != checked(++_received) ||
            !allowed.Contains(kind) || size is < 0 or > Limits.Message) throw Invalid();
        _invocation = id;
        byte[] body = new byte[size];
        await _read.ReadExactlyAsync(body, token).ConfigureAwait(false);
        return new Frame(kind, body);
    }

    public async Task ExpectAsync(FrameKind kind, CancellationToken token)
    {
        if ((await ReadAsync(token, kind).ConfigureAwait(false)).Payload.Length != 0) throw Invalid();
    }

    private static InvalidDataException Invalid() => new("Invalid plugin worker frame.");
}
