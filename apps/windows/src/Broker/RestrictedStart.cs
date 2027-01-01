using System.IO.Pipes;
using System.Runtime.InteropServices;
using System.Runtime.Versioning;
using CampusOS.Client.Protocol;
using Microsoft.Win32.SafeHandles;
using static CampusOS.Client.Broker.Native;

namespace CampusOS.Client.Broker;

[SupportedOSPlatform("windows10.0.22000")]
internal static unsafe class RestrictedStart
{
    internal static SafeFileHandle NewJob()
    {
        if (sizeof(JobLimits) != 144 || sizeof(Startup) != 112 || sizeof(SecurityCapabilities) != 24)
            throw new PlatformNotSupportedException();
        var job = CreateJobObjectW(0, 0);
        try
        {
            Check(!job.IsInvalid);
            var limits = new JobLimits
            {
                Flags = ActiveProcess | ProcessMemory | KillOnClose | ProcessTime,
                MaxProcesses = 1, MemoryLimit = Limits.ProcessMemory,
                ProcessUserTime = TimeSpan.FromSeconds(8).Ticks
            };
            Check(SetInformationJobObject(job, 9, ref limits, (uint)sizeof(JobLimits)));
            Check(QueryInformationJobObject(job, 9, out var actual, (uint)sizeof(JobLimits), out _));
            if ((actual.Flags & limits.Flags) != limits.Flags || actual.MaxProcesses != 1 ||
                actual.MemoryLimit != limits.MemoryLimit || actual.ProcessUserTime != limits.ProcessUserTime)
                throw new InvalidOperationException("Worker job limits were not applied.");
            return job;
        }
        catch
        {
            job.Dispose();
            throw;
        }
    }

    internal static (SafeProcessHandle Handle, uint Id) Launch(nint sid, SafeFileHandle job,
        AnonymousPipeServerStream send, AnonymousPipeServerStream receive)
    {
        const int count = 4;
        nuint size = 0;
        if (InitializeProcThreadAttributeList(0, count, 0, ref size) || Marshal.GetLastPInvokeError() != 122 ||
            size == 0 || size > 65536) throw new InvalidOperationException("Worker attribute size unavailable.");
        var list = (nint)NativeMemory.Alloc(size);
        bool initialized = false;
        try
        {
            Check(InitializeProcThreadAttributeList(list, count, 0, ref size));
            initialized = true;
            nint* inherit = stackalloc nint[2] { send.ClientSafePipeHandle.DangerousGetHandle(),
                receive.ClientSafePipeHandle.DangerousGetHandle() };
            var capabilities = new SecurityCapabilities { Sid = sid };
            nint jobHandle = job.DangerousGetHandle();
            uint denyChild = 1;
            Check(UpdateProcThreadAttribute(list, 0, HandleList, inherit, 2 * (nuint)sizeof(nint), 0, 0));
            Check(UpdateProcThreadAttribute(list, 0, Capabilities, &capabilities, (nuint)sizeof(SecurityCapabilities), 0, 0));
            Check(UpdateProcThreadAttribute(list, 0, JobList, &jobHandle, (nuint)sizeof(nint), 0, 0));
            Check(UpdateProcThreadAttribute(list, 0, ChildPolicy, &denyChild, sizeof(uint), 0, 0));
            var startup = new Startup
            {
                Size = (uint)sizeof(Startup), Flags = UseStdHandles, StdIn = inherit[0],
                StdOut = inherit[1], StdError = inherit[1], Attributes = list
            };
            return CreateRestrictedProcess(ref startup, sid, job);
        }
        finally
        {
            if (initialized) DeleteProcThreadAttributeList(list);
            NativeMemory.Free((void*)list);
            GC.KeepAlive(send);
            GC.KeepAlive(receive);
            GC.KeepAlive(job);
        }
    }

    private static (SafeProcessHandle, uint) CreateRestrictedProcess(ref Startup startup, nint sid, SafeFileHandle job)
    {
        string directory = Path.Combine(AppContext.BaseDirectory, "worker");
        string app = Path.Combine(directory, "CampusOS.PluginWorker.exe");
        if ((File.GetAttributes(directory) & FileAttributes.ReparsePoint) != 0 ||
            (File.GetAttributes(app) & FileAttributes.ReparsePoint) != 0) throw new InvalidDataException();
        string windows = Environment.GetFolderPath(Environment.SpecialFolder.Windows);
        if (!Path.IsPathFullyQualified(windows)) throw new InvalidDataException();
        string variables = "COMPlus_EnableDiagnostics=0\0DOTNET_EnableDiagnostics=0\0DOTNET_gcServer=0\0" +
            $"SystemRoot={windows}\0WINDIR={windows}\0\0";
        char[] command = $"\"{app}\" --worker\0".ToCharArray();
        ProcessInfo result;
        fixed (char* buffer = command, environment = variables)
            Check(CreateProcessW(app, buffer, 0, 0, true, Suspended | Extended | Unicode | NoWindow,
                environment, directory, ref startup, out result));

        var process = new SafeProcessHandle(result.Process, true);
        using var thread = new SafeFileHandle(result.Thread, true);
        try
        {
            Check(IsProcessInJob(process, job, out bool inJob));
            if (!inJob) throw new InvalidOperationException("Worker job mismatch.");
            VerifyToken(process, sid);
            if (ResumeThread(thread) != 1) throw new InvalidOperationException("Worker start failed.");
            return (process, result.Pid);
        }
        catch
        {
            // Even on an unexpected job mismatch a suspended process must not remain.
            TerminateProcess(process, 72);
            WaitForSingleObject(process, 2000);
            process.Dispose();
            throw;
        }
    }

    [DllImport("kernel32.dll")]
    private static extern bool TerminateProcess(SafeProcessHandle process, uint exit);

    private static void VerifyToken(SafeProcessHandle process, nint sid)
    {
        Check(OpenProcessToken(process, TokenQuery, out var token));
        using (token)
        {
            int isContainer;
            Check(GetTokenInformation(token, TokenIsAppContainer, &isContainer, sizeof(int), out _));
            byte* data = stackalloc byte[512];
            Check(GetTokenInformation(token, TokenCapabilities, data, 512, out uint length));
            if (isContainer != 1 || length < 4 || *(uint*)data != 0)
                throw new InvalidOperationException("Worker is not an empty-capability AppContainer.");
            Check(GetTokenInformation(token, TokenAppContainerSid, data, 512, out length));
            if (length < sizeof(nint) || *(nint*)data == 0 || !EqualSid(*(nint*)data, sid))
                throw new InvalidOperationException("Worker AppContainer identity mismatch.");
        }
    }
}
