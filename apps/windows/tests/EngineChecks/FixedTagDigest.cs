using CampusOS.Client.PluginWorker;
using Wasmtime;

// The portable suite executes only the embedded example. No package bytes
// are passed to the engine, even after signature and equality checks.
public sealed class FixedTagDigest : IDisposable
{
    private readonly Runtime _guest;

    public FixedTagDigest(ReadOnlySpan<byte> expected)
    {
        using var source = new StreamReader(typeof(FixedTagDigest).Assembly.GetManifestResourceStream("tag-digest.wat")!);
        byte[] trusted = Module.ConvertText(source.ReadToEnd());
        if (!expected.SequenceEqual(trusted)) throw new InvalidDataException("Unexpected sample module");
        _guest = new Runtime(trusted);
    }

    public byte[] Step(ReadOnlyMemory<byte> request) => _guest.Step(request.Span);
    public void Dispose() => _guest.Dispose();
}
