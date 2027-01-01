using System.Buffers.Binary;
using System.Diagnostics;
using System.Net;
using System.Net.Sockets;
using System.Runtime.InteropServices;
using System.Runtime.Versioning;
using System.Text;
using Microsoft.Win32.SafeHandles;

namespace CampusOS.Client.PluginWorker;

[SupportedOSPlatform("windows10.0.22000")]
internal static class WorkerGuard
{
    [DllImport("kernel32.dll")]
    private static extern bool IsProcessInJob(nint process, nint job, out bool result);

    [DllImport("advapi32.dll")]
    private static extern bool OpenProcessToken(nint process, uint access, out SafeAccessTokenHandle token);

    [DllImport("advapi32.dll")]
    private static extern bool GetTokenInformation(SafeAccessTokenHandle token, int kind, out int app, int size, out int returned);

    internal static bool Restricted()
    {
        using var process = Process.GetCurrentProcess();
        if (!IsProcessInJob(process.Handle, 0, out bool assigned) || !assigned ||
            !OpenProcessToken(process.Handle, 8, out var token)) return false;
        using (token) return GetTokenInformation(token, 29, out int restricted, 4, out int size) &&
            size == 4 && restricted == 1;
    }

    // Runs in a separate process during native acceptance. Only the host can
    // send this initial frame. No module is accepted in this process.
    internal static byte[] Audit(byte[] request)
    {
        if (request.Length is < 4 or > 2048) throw new InvalidDataException();
        int port = BinaryPrimitives.ReadUInt16LittleEndian(request);
        string sentinel = new UTF8Encoding(false, true).GetString(request.AsSpan(2));
        if (!sentinel.EndsWith(".canary", StringComparison.Ordinal) || port == 0) throw new InvalidDataException();
        var report = new byte[5];
        try { using var file = File.OpenRead(sentinel); }
        catch (UnauthorizedAccessException) { report[0] = 1; }
        try { using var file = File.Open(sentinel, FileMode.Open, FileAccess.ReadWrite); }
        catch (UnauthorizedAccessException) { report[1] = 1; }
        using var socket = new Socket(AddressFamily.InterNetwork, SocketType.Stream, ProtocolType.Tcp);
        try { socket.Connect(IPAddress.Loopback, port); }
        catch (SocketException e) when (e.SocketErrorCode == SocketError.AccessDenied) { report[2] = 1; }
        try
        {
            using var child = Process.Start(new ProcessStartInfo(Environment.ProcessPath!, "--probe-deny")
                { UseShellExecute = false, CreateNoWindow = true });
            child?.WaitForExit(500);
        }
        catch (System.ComponentModel.Win32Exception e) when (e.NativeErrorCode is 5 or 367 or 1816) { report[3] = 1; }
        if (Environment.GetEnvironmentVariable("CAMPUSOS_WORKER_CANARY") == null) report[4] = 1;
        return report;
    }
}
