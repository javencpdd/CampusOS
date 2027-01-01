using System.Runtime.CompilerServices;
using System.Runtime.InteropServices;
using CampusOS.Client.Protocol;

[assembly: InternalsVisibleTo("CampusOS.EngineChecks")]

namespace CampusOS.Client.PluginWorker;

internal static class Program
{
    private static async Task<int> Main(string[] args)
    {
        if (args is not ["--worker"] || !OperatingSystem.IsWindowsVersionAtLeast(10, 0, 22000) ||
            RuntimeInformation.OSArchitecture != Architecture.X64 ||
            RuntimeInformation.ProcessArchitecture != Architecture.X64 || !WorkerGuard.Restricted()) return 70;
        try
        {
            using var timeout = new CancellationTokenSource(TimeSpan.FromSeconds(Limits.InvocationSeconds));
            var token = timeout.Token;
            using var input = Console.OpenStandardInput();
            using var output = Console.OpenStandardOutput();
            var channel = Channel.ForWorker(input, output);
            await ServeAsync(channel, token);
            return 0;
        }
        catch
        {
            // No exception, guest name, path or input goes back to the host.
            return 71;
        }
    }

    internal static async Task ServeAsync(Channel channel, CancellationToken ct)
    {
        await channel.ExpectAsync(FrameKind.Hello, ct);
        await channel.SendAsync(FrameKind.Ready, default, ct);
        var first = await channel.ReadAsync(ct, FrameKind.Module, FrameKind.Audit);
        if (first.Kind == FrameKind.Audit)
        {
            if (!OperatingSystem.IsWindowsVersionAtLeast(10, 0, 22000)) throw new PlatformNotSupportedException();
            await channel.SendAsync(FrameKind.Report, WorkerGuard.Audit(first.Payload), ct);
            return;
        }
        byte[] module = await ModuleTransfer.ReadAsync(channel, first.Payload, ct);
        using var runtime = new Runtime(module);
        await channel.SendAsync(FrameKind.Loaded, default, ct);
        for (int i = 0; i <= Limits.Calls; i++)
        {
            var command = await channel.ReadAsync(ct, FrameKind.Input, FrameKind.Close);
            if (command.Kind == FrameKind.Close && command.Payload.Length == 0) return;
            byte[] response = runtime.Step(command.Payload);
            await channel.SendAsync(FrameKind.Result, response, ct);
        }
        await channel.ExpectAsync(FrameKind.Close, ct);
    }
}
