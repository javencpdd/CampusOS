using CampusOS.Client.Protocol;
using CampusOS.Wasm;
using Wasmtime;

namespace CampusOS.Client.PluginWorker;

// One process, one store, one module. No host definitions or WASI linker.
// A fixed amount of fuel covers the entire invocation, including start().
internal sealed class Runtime : IDisposable
{
    private readonly Engine _engine;
    private readonly Store _store;
    private readonly Module _module;
    private readonly Linker _linker;
    private readonly Memory _memory;
    private readonly Func<int, int> _step;

    internal Runtime(ReadOnlySpan<byte> bytes)
    {
        if (bytes.Length is < 8 or > Limits.Package ||
            !bytes[..8].SequenceEqual("\0asm\u0001\0\0\0"u8)) throw new InvalidDataException();
        using var config = GuestFeatures.Create()
            // Use explicit guest checks on every build. Signal-based trap recovery
            // can terminate a .NET apphost on Windows with CET shadow stacks.
            .WithSignalsBasedTraps(false)
            .WithFuelConsumption(true).WithParallelCompilation(false).WithMaximumStackSize(256 << 10)
            .WithMemoryReservationForGrowth(0)
            .WithStaticMemoryMaximumSize(Limits.LinearMemory);
        _engine = new Engine(config);
        try
        {
            _store = new Store(_engine) { Fuel = Limits.Fuel };
            _store.SetLimits(Limits.LinearMemory, 1024, 1, 1, 1);
            _module = Module.FromBytes(_engine, "guest", bytes);
            if (_module.Imports.Count != 0) throw new InvalidDataException();
            _linker = new Linker(_engine);
            var instance = _linker.Instantiate(_store, _module);
            _memory = instance.GetMemory("memory") ?? throw new InvalidDataException();
            if (_memory.Is64Bit || _memory.Minimum < 4 || _memory.Maximum is null or > 1024)
                throw new InvalidDataException();
            _step = instance.GetFunction<int, int>("campusos_step") ?? throw new InvalidDataException();
        }
        catch
        {
            Dispose();
            throw;
        }
    }

    internal byte[] Step(ReadOnlySpan<byte> input)
    {
        if (input.Length is < 1 or > Limits.Message) throw new InvalidDataException();
        var buffer = _memory.GetSpan(0, Limits.Message);
        buffer.Clear();
        input.CopyTo(buffer);
        int length = _step(input.Length);
        if (length is < 1 or > Limits.Message) throw new InvalidDataException();
        // Reacquire the span after guest code, which may grow the memory.
        return _memory.GetSpan(0, length).ToArray();
    }

    public void Dispose()
    {
        _linker?.Dispose();
        _module?.Dispose();
        _store?.Dispose();
        _engine.Dispose();
    }
}
