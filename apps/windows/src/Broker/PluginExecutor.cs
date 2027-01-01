using System.Buffers.Binary;
using System.Net;
using System.Net.Sockets;
using System.Runtime.InteropServices;
using System.Runtime.Versioning;
using System.Security.Cryptography;
using System.Security.Principal;
using System.Text;
using CampusOS.Client.Protocol;

namespace CampusOS.Client.Broker;

public sealed record WorkerMetrics(int Rounds, ulong PeakCommitBytes);

public sealed class PluginExecutor
{
    private PluginExecutor() { }

    public static bool Supported => OperatingSystem.IsWindowsVersionAtLeast(10, 0, 22000) &&
        RuntimeInformation.OSArchitecture == Architecture.X64 && RuntimeInformation.ProcessArchitecture == Architecture.X64;

    // The constructor stays private. A successful native denial test is required
    // in this process before even validating an installed package.
    public static async Task<PluginExecutor> VerifyAsync(CancellationToken token)
    {
        if (!OperatingSystem.IsWindowsVersionAtLeast(10, 0, 22000) || !Supported)
            throw new PlatformNotSupportedException();
        await Task.Run(() =>
        {
            if (!OperatingSystem.IsWindowsVersionAtLeast(10, 0, 22000)) throw new PlatformNotSupportedException();
            return AuditAsync(token);
        }, token).ConfigureAwait(false);
        // An installed package must also load its own engine in a fresh job.
        // A permission check alone does not exercise native library resolution,
        // compilation or the module transfer protocol.
        byte[] challenge = RandomNumberGenerator.GetBytes(32);
        bool echoed = false;
        var metrics = await ExecuteAsync(IsolationProbe.Echo(), challenge, (response, _) =>
        {
            if (echoed || !response.AsSpan().SequenceEqual(challenge)) throw new InvalidDataException();
            echoed = true;
            return Task.FromResult<byte[]?>(null);
        }, token).ConfigureAwait(false);
        token.ThrowIfCancellationRequested();
        if (!echoed || metrics.PeakCommitBytes is 0 or > Limits.ProcessMemory)
            throw new InvalidOperationException("Worker self-test failed.");
        return new PluginExecutor();
    }

    public Task<WorkerMetrics> ValidateAsync(ReadOnlyMemory<byte> module, CancellationToken token) =>
        ExecuteAsync(module, default, null, token);

    public Task<WorkerMetrics> RunAsync(ReadOnlyMemory<byte> module, ReadOnlyMemory<byte> command,
        Func<byte[], CancellationToken, Task<byte[]?>> onRequest, CancellationToken token)
    {
        ArgumentNullException.ThrowIfNull(onRequest);
        if (command.Length is < 1 or > Limits.Message) throw new InvalidDataException();
        return ExecuteAsync(module, command, onRequest, token);
    }

    private static Task<WorkerMetrics> ExecuteAsync(ReadOnlyMemory<byte> module, ReadOnlyMemory<byte> command,
        Func<byte[], CancellationToken, Task<byte[]?>>? onRequest, CancellationToken token)
    {
        if (module.Length is < 8 or > Limits.Package) throw new InvalidDataException();
        if (!OperatingSystem.IsWindowsVersionAtLeast(10, 0, 22000) || !Supported)
            throw new PlatformNotSupportedException();
        return Task.Run(async () =>
        {
            if (!OperatingSystem.IsWindowsVersionAtLeast(10, 0, 22000)) throw new PlatformNotSupportedException();
            using var budget = CancellationTokenSource.CreateLinkedTokenSource(token);
            budget.CancelAfter(TimeSpan.FromSeconds(Limits.InvocationSeconds));
            using var worker = new RestrictedWorker();
            var pipe = worker.Pipe;
            await worker.OpenAsync(budget.Token);
            await worker.StageAsync(Limits.BootSeconds, async ct =>
            {
                await ModuleTransfer.WriteAsync(pipe, module, ct);
                await pipe.ExpectAsync(FrameKind.Loaded, ct);
            }, budget.Token);

            int calls = 0;
            while (onRequest != null)
            {
                byte[] output = [];
                await worker.StageAsync(Limits.StepSeconds, async ct =>
                {
                    await pipe.SendAsync(FrameKind.Input, command, ct);
                    output = (await pipe.ReadAsync(ct, FrameKind.Result)).Payload;
                }, budget.Token);
                if (output.Length < 1 || calls > Limits.Calls) throw new InvalidDataException();
                if (calls == Limits.Calls && output[0] != 0)
                    throw new InvalidOperationException("Too many plugin actions.");
                byte[]? reply = null;
                await worker.StageAsync(Limits.ActionSeconds, async ct =>
                {
                    reply = await onRequest(output, ct).WaitAsync(ct).ConfigureAwait(false);
                }, budget.Token);
                if (reply == null) break;
                if (reply.Length is < 1 or > Limits.Message || ++calls > Limits.Calls)
                    throw new InvalidDataException();
                command = reply;
            }
            await worker.StageAsync(Limits.StepSeconds,
                ct => pipe.SendAsync(FrameKind.Close, default, ct), budget.Token);
            return new WorkerMetrics(calls, worker.Finish());
        }, token);
    }

    [SupportedOSPlatform("windows10.0.22000")]
    private static async Task AuditAsync(CancellationToken ct)
    {
        using var identity = WindowsIdentity.GetCurrent();
        if (new WindowsPrincipal(identity).IsInRole(WindowsBuiltInRole.Administrator))
            throw new InvalidOperationException("Run the client without elevation.");
        string root = Environment.GetFolderPath(Environment.SpecialFolder.LocalApplicationData);
        if (!Path.IsPathFullyQualified(root)) throw new InvalidDataException();
        var path = Path.Combine(ProbeDirectory(root), $".{Guid.NewGuid():N}.canary");
        var file = new FileStream(path, FileMode.CreateNew, FileAccess.Write, FileShare.None);
        try
        {
            using (file) file.Write(RandomNumberGenerator.GetBytes(32));
            // The ephemeral test socket accepts no commands. It is closed before
            // any guest can run. No browser-accessible local service is created.
            using var listener = new TcpListener(IPAddress.Loopback, 0);
            listener.Start(1);
            var data = Encoding.UTF8.GetBytes("\0\0" + path);
            BinaryPrimitives.WriteUInt16LittleEndian(data, checked((ushort)((IPEndPoint)listener.LocalEndpoint).Port));
            using var worker = new RestrictedWorker();
            await worker.OpenAsync(ct);
            await worker.StageAsync(Limits.StepSeconds, async token =>
            {
                await worker.Pipe.SendAsync(FrameKind.Audit, data, token);
                var proof = (await worker.Pipe.ReadAsync(token, FrameKind.Report)).Payload;
                if (!proof.AsSpan().SequenceEqual(new byte[] { 1, 1, 1, 1, 1 }) || listener.Pending())
                    throw new InvalidOperationException("Worker isolation denial test failed.");
            }, ct);
            worker.Finish();
        }
        finally
        {
            ProbeDirectory(root);
            File.Delete(path);
        }
    }

    internal static string ProbeDirectory(string root)
    {
        if (!Path.IsPathFullyQualified(root)) throw new InvalidDataException();
        foreach (var child in new[] { "CampusOS", "profiles" })
        {
            root = Path.Combine(root, child);
            if ((Directory.CreateDirectory(root).Attributes & FileAttributes.ReparsePoint) != 0)
                throw new InvalidDataException();
        }
        return root;
    }
}
