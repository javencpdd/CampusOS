using System.ComponentModel;
using System.Runtime.CompilerServices;
using System.Runtime.InteropServices;
using Microsoft.Win32.SafeHandles;

[assembly: InternalsVisibleTo("CampusOS.Isolation")]
[assembly: InternalsVisibleTo("CampusOS.Checks")]
[assembly: DefaultDllImportSearchPaths(DllImportSearchPath.System32)]

namespace CampusOS.Client.Broker;

// Windows x64 only. Every native handle except the two pipe endpoints is
// non-inheritable. The job is assigned by CreateProcess, before the first thread.
internal static unsafe class Native
{
    internal const uint Suspended = 0x4, Unicode = 0x400, Extended = 0x80000, NoWindow = 0x08000000;
    internal const uint UseStdHandles = 0x100;
    internal const uint HandleList = 0x20002, Capabilities = 0x20009, JobList = 0x2000D, ChildPolicy = 0x2000E;
    internal const uint ActiveProcess = 8, ProcessMemory = 0x100, KillOnClose = 0x2000, ProcessTime = 2;
    internal const uint TokenQuery = 8, TokenIsAppContainer = 29, TokenCapabilities = 30, TokenAppContainerSid = 31;

    [StructLayout(LayoutKind.Sequential)]
    internal struct Startup
    {
        internal uint Size;
        internal nint Reserved, Desktop, Title;
        internal uint X, Y, XSize, YSize, XChars, YChars, Fill, Flags;
        internal ushort Show, ReservedBytes;
        internal nint Reserved2, StdIn, StdOut, StdError, Attributes;
    }

    [StructLayout(LayoutKind.Sequential)]
    internal struct ProcessInfo
    {
        internal nint Process, Thread;
        internal uint Pid, Tid;
    }

    [StructLayout(LayoutKind.Sequential)]
    internal struct SecurityCapabilities
    {
        internal nint Sid, Capabilities;
        internal uint Count, Reserved;
    }

    [StructLayout(LayoutKind.Sequential)]
    internal struct JobLimits
    {
        internal long ProcessUserTime, JobUserTime;
        internal uint Flags;
        internal nuint MinimumWorkingSet, MaximumWorkingSet;
        internal uint MaxProcesses;
        internal nuint Affinity;
        internal uint Priority, Scheduling;
        internal fixed ulong IoCounters[6];
        internal nuint MemoryLimit, JobMemoryLimit, PeakProcessMemory, PeakJobMemory;
    }

    [DllImport("userenv.dll", CharSet = CharSet.Unicode, ExactSpelling = true)]
    internal static extern int CreateAppContainerProfile(string name, string display, string description,
        nint capabilities, uint count, out nint sid);

    [DllImport("userenv.dll", CharSet = CharSet.Unicode, ExactSpelling = true)]
    internal static extern int DeleteAppContainerProfile(string name);

    [DllImport("advapi32.dll")]
    internal static extern nint FreeSid(nint sid);

    [DllImport("advapi32.dll")]
    internal static extern bool EqualSid(nint first, nint second);

    [DllImport("advapi32.dll", SetLastError = true)]
    internal static extern bool OpenProcessToken(SafeProcessHandle process, uint access, out SafeAccessTokenHandle token);

    [DllImport("advapi32.dll", SetLastError = true)]
    internal static extern bool GetTokenInformation(SafeAccessTokenHandle token, uint info, void* data, uint bytes, out uint size);

    [DllImport("kernel32.dll", SetLastError = true)]
    internal static extern SafeFileHandle CreateJobObjectW(nint attributes, nint name);

    [DllImport("kernel32.dll", SetLastError = true)]
    internal static extern bool SetInformationJobObject(SafeFileHandle job, int type, ref JobLimits value, uint length);

    [DllImport("kernel32.dll", SetLastError = true)]
    internal static extern bool QueryInformationJobObject(SafeFileHandle job, int type, out JobLimits value, uint length, out uint returned);

    [DllImport("kernel32.dll", SetLastError = true)]
    internal static extern bool IsProcessInJob(SafeProcessHandle process, SafeFileHandle job, out bool result);

    [DllImport("kernel32.dll", SetLastError = true)]
    internal static extern bool TerminateJobObject(SafeFileHandle job, uint exit);

    [DllImport("kernel32.dll", SetLastError = true)]
    internal static extern bool InitializeProcThreadAttributeList(nint list, int count, uint flags, ref nuint size);

    [DllImport("kernel32.dll", SetLastError = true)]
    internal static extern bool UpdateProcThreadAttribute(nint list, uint flags, nuint attribute,
        void* value, nuint size, nint previous, nint returned);

    [DllImport("kernel32.dll")]
    internal static extern void DeleteProcThreadAttributeList(nint list);

    [DllImport("kernel32.dll", ExactSpelling = true, CharSet = CharSet.Unicode, SetLastError = true)]
    internal static extern bool CreateProcessW(string app, char* command, nint processAttributes, nint threadAttributes,
        bool inherit, uint flags, char* environment, string directory, ref Startup info, out ProcessInfo process);

    [DllImport("kernel32.dll", SetLastError = true)]
    internal static extern uint ResumeThread(SafeFileHandle thread);

    [DllImport("kernel32.dll", SetLastError = true)]
    internal static extern uint WaitForSingleObject(SafeProcessHandle process, uint milliseconds);

    [DllImport("kernel32.dll", SetLastError = true)]
    internal static extern bool GetExitCodeProcess(SafeProcessHandle process, out uint code);

    internal static void Check(bool ok)
    {
        if (!ok) throw new Win32Exception(Marshal.GetLastPInvokeError());
    }
}
