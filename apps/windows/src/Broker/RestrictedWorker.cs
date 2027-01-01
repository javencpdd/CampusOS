using System.IO.Pipes;
using System.Runtime.InteropServices;
using System.Runtime.Versioning;
using CampusOS.Client.Protocol;
using Microsoft.Win32.SafeHandles;
using static CampusOS.Client.Broker.Native;

namespace CampusOS.Client.Broker;

[SupportedOSPlatform("windows10.0.22000")]
internal sealed class RestrictedWorker : IDisposable
{
    private readonly string _name = "CampusOS.Plugin." + Guid.NewGuid().ToString("N");
    private readonly AnonymousPipeServerStream _send;
    private readonly AnonymousPipeServerStream _receive;
    private readonly SafeFileHandle _job;
    private readonly SafeProcessHandle _process;
    private nint _sid;
    private bool _disposed;
    internal Channel Pipe { get; }
    internal uint Id { get; }
    internal string ProfileName => _name;

    internal RestrictedWorker()
    {
        try
        {
            int hr = CreateAppContainerProfile(_name, "CampusOS", "Temporary plugin runtime", 0, 0, out _sid);
            if (hr != 0 || _sid == 0) throw new InvalidOperationException("AppContainer unavailable.");
            _job = RestrictedStart.NewJob();
            _send = new AnonymousPipeServerStream(PipeDirection.Out, HandleInheritability.Inheritable);
            _receive = new AnonymousPipeServerStream(PipeDirection.In, HandleInheritability.Inheritable);
            (_process, Id) = RestrictedStart.Launch(_sid, _job, _send, _receive);
            _send.DisposeLocalCopyOfClientHandle();
            _receive.DisposeLocalCopyOfClientHandle();
            Pipe = Channel.ForHost(_receive, _send);
        }
        catch
        {
            Dispose();
            throw;
        }
    }

    internal async Task StageAsync(int seconds, Func<CancellationToken, Task> operation, CancellationToken token)
    {
        using var timer = CancellationTokenSource.CreateLinkedTokenSource(token);
        timer.CancelAfter(TimeSpan.FromSeconds(seconds));
        // Closing a job interrupts synchronous Windows pipe I/O as well.
        using var registration = timer.Token.UnsafeRegister(static state =>
            TerminateJobObject((SafeFileHandle)state!, 73), _job);
        try
        {
            await operation(timer.Token).ConfigureAwait(false);
            timer.Token.ThrowIfCancellationRequested();
        }
        catch (Exception) when (timer.IsCancellationRequested)
        {
            token.ThrowIfCancellationRequested();
            throw new TimeoutException("The plugin exceeded its time budget.");
        }
    }

    internal Task OpenAsync(CancellationToken ct) => StageAsync(Limits.BootSeconds, async token =>
    {
        await Pipe.SendAsync(FrameKind.Hello, default, token);
        await Pipe.ExpectAsync(FrameKind.Ready, token);
    }, ct);

    internal unsafe ulong Finish()
    {
        if (WaitForSingleObject(_process, 2000) != 0 ||
            !GetExitCodeProcess(_process, out uint status) || status != 0)
            throw new InvalidOperationException("The worker did not finish normally.");
        Check(QueryInformationJobObject(_job, 9, out var actual, (uint)sizeof(JobLimits), out _));
        return actual.PeakProcessMemory;
    }

    public void Dispose()
    {
        if (_disposed) return;
        _disposed = true;
        if (_job is { IsInvalid: false }) TerminateJobObject(_job, 74);
        _job?.Dispose();
        if (_process is { IsInvalid: false }) WaitForSingleObject(_process, 2000);
        _process?.Dispose();
        _receive?.Dispose();
        _send?.Dispose();
        if (_sid != 0)
        {
            FreeSid(_sid);
            _sid = 0;
            DeleteAppContainerProfile(_name);
        }
    }
}
