// This suite compiles trusted, fixed test data only. User packages run in the
// separately published Windows worker, never in a host process or this tool.
using System.Diagnostics;
using CampusOS.Client.PluginWorker;
using CampusOS.Client.Protocol;
using Wasmtime;

var timer = Stopwatch.StartNew();
static string Guest(string content, string memory = "4 4", string imports = "") =>
    $"(module {imports} (memory (export \"memory\") {memory}) (func (export \"campusos_step\") (param i32) (result i32) {content}))";

static void Reject(string source, bool run = false)
{
    var bytes = Module.ConvertText(source);
    try
    {
        using var runtime = new Runtime(bytes);
        if (run) runtime.Step([1]);
    }
    catch (Exception e) when (e is InvalidDataException or WasmtimeException or TrapException) { return; }
    throw new InvalidDataException("Accepted invalid guest");
}

using (var guest = new Runtime(IsolationProbe.Echo()))
{
    if (!guest.Step([8, 3, 5]).SequenceEqual(new byte[] { 8, 3, 5 })) throw new InvalidDataException();
    if (guest.Step(new byte[Limits.Message]).Length != Limits.Message) throw new InvalidDataException();
}
Reject(Guest("i32.const 1", "1 4"));
Reject(Guest("i32.const 1", "4"));
Reject(Guest("i32.const 1", "4 1025"));
Reject(Guest("i32.const 1", "1025 1025"));
Reject(Guest("i32.const 1", imports: "(import \"wasi_snapshot_preview1\" \"fd_read\" (func))"));
Reject(Guest("i32.const 1", imports: "(import \"host\" \"token\" (func))"));
Reject(Guest("i32.const 1", "4 4 shared"));
Reject(Guest("loop br 0 end unreachable"), true);
Reject(Guest("i32.const 0"), true);
Reject(Guest("i32.const 262145"), true);
Reject(Guest("i32.const -1"), true);
Reject(Guest("unreachable"), true);
Reject("(module (memory (export \"memory\") 4 4) (func (export \"campusos_step\") (result i64) i64.const 1))");
SampleChecks.Run();
Console.WriteLine($"Engine checks OK elapsedMs={timer.ElapsedMilliseconds} peakWorkingSet={Process.GetCurrentProcess().PeakWorkingSet64}");
