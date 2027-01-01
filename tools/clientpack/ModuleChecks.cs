using CampusOS.Wasm;
using Wasmtime;

namespace CampusOS.ClientPack;

internal sealed class AuthoringError(string message) : Exception(message);

internal static class ModuleChecks
{
    private const string Step = "[wasm-entry] 请导出 campusos_step(i32) -> i32。";
    private const string Memory = "[wasm-memory] 请导出 memory，最少 4 页，并显式限制到最多 1024 页。";

    internal static void Validate(ReadOnlySpan<byte> module)
    {
        using var policy = GuestFeatures.Create();
        using var engine = new Engine(policy);
        if (module.Length < 8 || Module.Validate(engine, module) != null)
            throw new AuthoringError("[wasm-format] 请检查模块格式和客户端支持的 WebAssembly 特性。");

        // Examine only the ABI of a validated core module. No JIT compilation,
        // start function, guest calls, module-specific allocation or path access.
        var sections = new Cursor(module[8..]);
        ReadOnlySpan<byte> types = default;
        ReadOnlySpan<byte> functions = default;
        bool memory = false, exported = false;
        int stepIndex = -1;
        while (!sections.Empty)
        {
            byte id = sections.Byte();
            var data = sections.Vector();
            var section = new Cursor(data);
            switch (id)
            {
                case 1: types = data; break;
                case 2:
                    if (section.Number() != 0)
                        throw new AuthoringError("[wasm-imports] 插件不允许导入宿主函数、内存或 WASI。");
                    break;
                case 3: functions = data; break;
                case 5:
                    // A single non-shared memory32 with an explicit maximum.
                    memory = section.Number() == 1 && section.Number() == 1 &&
                             section.Number() >= 4 && section.Number() <= 1024;
                    break;
                case 7:
                    int count = section.Number();
                    for (int i = 0; i < count; i++)
                    {
                        var name = section.Vector();
                        byte kind = section.Byte();
                        int index = section.Number();
                        if (kind == 2 && index == 0 && name.SequenceEqual("memory"u8)) exported = true;
                        if (kind == 0 && name.SequenceEqual("campusos_step"u8)) stepIndex = index;
                    }
                    break;
            }
        }
        if (!memory || !exported) throw new AuthoringError(Memory);
        if (stepIndex < 0 || !HasStepType(functions, types, stepIndex)) throw new AuthoringError(Step);
    }

    private static bool HasStepType(ReadOnlySpan<byte> functions, ReadOnlySpan<byte> types, int stepIndex)
    {
        // Imports are forbidden, so function indices address the defined
        // functions directly. GC and typed references are disabled in the engine.
        var entries = new Cursor(functions);
        if (stepIndex >= entries.Number()) return false;
        for (int i = 0; i < stepIndex; i++) entries.Number();
        int type = entries.Number();
        var signatures = new Cursor(types);
        if (type >= signatures.Number()) return false;
        for (int i = 0; i <= type; i++)
        {
            if (signatures.Byte() != 0x60) return false;
            var parameters = signatures.Vector();
            var results = signatures.Vector();
            if (i == type) return parameters is [0x7f] && results is [0x7f];
        }
        return false;
    }

    private ref struct Cursor(ReadOnlySpan<byte> bytes)
    {
        private ReadOnlySpan<byte> _data = bytes;
        internal bool Empty => _data.IsEmpty;

        internal byte Byte()
        {
            if (_data.IsEmpty) throw new InvalidDataException();
            byte value = _data[0];
            _data = _data[1..];
            return value;
        }

        internal int Number()
        {
            int value = 0;
            for (int shift = 0; shift <= 28; shift += 7)
            {
                byte next = Byte();
                if (shift == 28 && next > 7) throw new InvalidDataException();
                value |= (next & 127) << shift;
                if (next < 128) return value;
            }
            throw new InvalidDataException();
        }

        internal ReadOnlySpan<byte> Vector()
        {
            int length = Number();
            if (length > _data.Length) throw new InvalidDataException();
            var data = _data[..length];
            _data = _data[length..];
            return data;
        }
    }
}
