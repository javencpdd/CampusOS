using System.ComponentModel;
using System.Runtime.CompilerServices;
using System.Runtime.InteropServices;
using System.Security.Cryptography;

[assembly: InternalsVisibleTo("CampusOS.Checks")]
[assembly: InternalsVisibleTo("CampusOS.Isolation")]
[assembly: InternalsVisibleTo("CampusOS.WindowChecks")]
[assembly: DefaultDllImportSearchPaths(DllImportSearchPath.System32)]

namespace CampusOS.Client.Vault;

internal interface IUserProtection
{
    byte[] Protect(ReadOnlySpan<byte> value, ReadOnlySpan<byte> context);
    byte[] Open(ReadOnlySpan<byte> value, ReadOnlySpan<byte> context);
}

// Default DPAPI scope is the current user. Never use the local-machine flag.
internal sealed unsafe class UserProtection : IUserProtection
{
    [StructLayout(LayoutKind.Sequential)]
    private struct Blob
    {
        internal int Size;
        internal byte* Bytes;
    }

    [DllImport("crypt32.dll", ExactSpelling = true, SetLastError = true)]
    private static extern bool CryptProtectData(ref Blob source, nint description, ref Blob entropy, nint reserved,
        nint prompt, uint flags, out Blob output);

    [DllImport("crypt32.dll", ExactSpelling = true, SetLastError = true)]
    private static extern bool CryptUnprotectData(ref Blob source, nint description, ref Blob entropy, nint reserved,
        nint prompt, uint flags, out Blob output);

    [DllImport("kernel32.dll", ExactSpelling = true)]
    private static extern nint LocalFree(nint memory);

    public byte[] Protect(ReadOnlySpan<byte> value, ReadOnlySpan<byte> context) => Apply(true, value, context);
    public byte[] Open(ReadOnlySpan<byte> value, ReadOnlySpan<byte> context) => Apply(false, value, context);

    private static byte[] Apply(bool protect, ReadOnlySpan<byte> value, ReadOnlySpan<byte> context)
    {
        if (!OperatingSystem.IsWindows()) throw new PlatformNotSupportedException();
        const uint forbidUi = 1;
        fixed (byte* input = value, binding = context)
        {
            var source = new Blob { Size = value.Length, Bytes = input };
            var entropy = new Blob { Size = context.Length, Bytes = binding };
            bool ok = protect
                ? CryptProtectData(ref source, 0, ref entropy, 0, 0, forbidUi, out var output)
                : CryptUnprotectData(ref source, 0, ref entropy, 0, 0, forbidUi, out output);
            if (!ok) throw new CryptographicException("Windows user protection failed.", new Win32Exception());
            try { return new ReadOnlySpan<byte>(output.Bytes, output.Size).ToArray(); }
            finally
            {
                CryptographicOperations.ZeroMemory(new Span<byte>(output.Bytes, output.Size));
                LocalFree((nint)output.Bytes);
            }
        }
    }
}
