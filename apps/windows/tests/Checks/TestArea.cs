global using static AssertCheck;
using CampusOS.Client.Vault;

internal static class AssertCheck
{
    internal static void True(bool condition, [System.Runtime.CompilerServices.CallerLineNumber] int line = 0)
    {
        if (!condition) throw new InvalidDataException($"Check failed at line {line}");
    }

    internal static void Throws<T>(Action action) where T : Exception
    {
        try { action(); }
        catch (T) { return; }
        throw new InvalidOperationException($"Expected {typeof(T).Name}");
    }

    internal static async Task ThrowsAsync<T>(Func<Task> action) where T : Exception
    {
        try { await action(); }
        catch (T) { return; }
        throw new InvalidOperationException($"Expected {typeof(T).Name}");
    }
}

// An opaque reference into a process-only dictionary. No substitute for the
// Windows DPAPI acceptance test. No secrets are written to disk.
internal sealed class TestArea : IDisposable, IUserProtection
{
    internal string Root { get; } = Directory.CreateTempSubdirectory("campusos-check-").FullName;
    private readonly Dictionary<Guid, (byte[] Value, byte[] Context)> _map = new();

    internal Slot? FailNextWrite { get; set; }
    internal ProfileStore Open(ProfileId id) => new(Root, id, this);
    public byte[] Protect(ReadOnlySpan<byte> value, ReadOnlySpan<byte> context)
    {
        if (FailNextWrite is { } slot &&
            System.Text.Encoding.UTF8.GetString(context).Contains($"/{slot}/", StringComparison.Ordinal))
        {
            FailNextWrite = null;
            throw new IOException("Simulated profile write error.");
        }
        var id = Guid.NewGuid();
        lock (_map) _map.Add(id, (value.ToArray(), context.ToArray()));
        return id.ToByteArray();
    }

    public byte[] Open(ReadOnlySpan<byte> value, ReadOnlySpan<byte> context)
    {
        lock (_map)
        {
            if (!_map.TryGetValue(new Guid(value), out var saved) || !context.SequenceEqual(saved.Context))
                throw new InvalidDataException();
            return saved.Value.ToArray();
        }
    }

    public void Dispose() => Directory.Delete(Root, recursive: true);
}
