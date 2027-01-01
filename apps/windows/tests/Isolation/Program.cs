using System.Diagnostics;
using System.Runtime.Versioning;
using System.Runtime.InteropServices;
using System.Security.Cryptography;
using System.Text;
using System.Text.Json;
using CampusOS.Client.Broker;
using CampusOS.Client.Plugins;
using CampusOS.PluginPackages;
using CampusOS.Client.Forum;
using CampusOS.Personal;
using CampusOS.Client.Vault;

if (!OperatingSystem.IsWindowsVersionAtLeast(10, 0, 22000) ||
    RuntimeInformation.ProcessArchitecture != Architecture.X64) return 78;
try
{
    using var timeout = new CancellationTokenSource(TimeSpan.FromSeconds(80));
    if (args is ["--native-plugin-flow", string file, string pluginRun] && Guid.TryParseExact(pluginRun, "N", out _))
    {
        var executor = await PluginExecutor.VerifyAsync(timeout.Token);
        var temp = Directory.CreateTempSubdirectory("campusos-plugin-");
        try
        {
            var protection = new UserProtection();
            var accounts = new Accounts(PersonalSite.ForLocalTesting, id => new ProfileStore(temp.FullName, id, protection),
                () => ProfileStore.Discover(temp.FullName, protection));
            var proof = await PluginFlow.Verify(accounts, file, host => host.Enable(executor), timeout.Token);
            if (proof.PeakCommit is 0 or > CampusOS.Client.Protocol.Limits.ProcessMemory) throw new InvalidDataException();
            Console.WriteLine(JsonSerializer.Serialize(new
            {
                run = pluginRun, scenario = "native-plugin", packageSha256 = proof.Digest, reviews = proof.Reviews,
                peakWorkerCommitBytes = proof.PeakCommit, restricted = true
            }));
        }
        finally { temp.Delete(true); }
        return 0;
    }
    if (args is ["--parent-probe"])
    {
        using var worker = new RestrictedWorker();
        await worker.OpenAsync(timeout.Token);
        Console.WriteLine($"{worker.Id} {worker.ProfileName}");
        await Task.Delay(Timeout.InfiniteTimeSpan, timeout.Token);
        return 1;
    }
    if (args is not ["--native-isolation", string run] || !Guid.TryParseExact(run, "N", out _)) return 2;
    await Run(run, timeout.Token);
    return 0;
}
catch (Exception error)
{
    Console.Error.WriteLine($"Isolation acceptance failed ({error.GetType().Name}, {error.HResult:X8}).");
    return 1;
}

[SupportedOSPlatform("windows10.0.22000")]
static async Task Run(string run, CancellationToken token)
{
    var timer = Stopwatch.StartNew();
    Environment.SetEnvironmentVariable("CAMPUSOS_WORKER_CANARY", Guid.NewGuid().ToString("N"));
    var executor = await PluginExecutor.VerifyAsync(token);
    var proof = new UserProtection();
    var secret = RandomNumberGenerator.GetBytes(64);
    var sealedBytes = proof.Protect(secret, "device"u8);
    if (!proof.Open(sealedBytes, "device"u8).AsSpan().SequenceEqual(secret)) throw new InvalidDataException();
    bool denied = false;
    try { proof.Open(sealedBytes, "model"u8); }
    catch (CryptographicException) { denied = true; }
    if (!denied) throw new InvalidDataException();
    CryptographicOperations.ZeroMemory(secret);

    // The two fixed modules export memory [4,4] and campusos_step(i32)->i32.
    // The first echoes the input length. The second loops until out of fuel.
    const string header = "0061736D0100000001060160017F017F03020100050401010404071A02066D656D6F727902000D63616D7075736F735F737465700000";
    var echo = Convert.FromHexString(header + "0A0601040020000B");
    var loop = Convert.FromHexString(header + "0A0A01080003400C000B000B");
    byte[] example = [0, 1, 2, 3];
    int seen = 0;
    var result = await executor.RunAsync(echo, example, (response, _) =>
    {
        if (!response.SequenceEqual(example)) throw new InvalidDataException();
        seen++;
        return Task.FromResult<byte[]?>(null);
    }, token);
    if (seen != 1 || result.PeakCommitBytes == 0) throw new InvalidDataException();

    await VerifySample(executor, token);
    bool trapped = false;
    try { await executor.RunAsync(loop, example, (_, _) => throw new Exception(), token); }
    catch (Exception e) when (e is IOException or TimeoutException) { trapped = true; }
    if (!trapped) throw new InvalidDataException();

    using (var worker = new RestrictedWorker())
    {
        await worker.OpenAsync(token);
        bool stopped = false;
        try { await worker.StageAsync(1, ct => Task.Delay(Timeout.Infinite, ct), token); }
        catch (TimeoutException) { stopped = true; }
        if (!stopped) throw new InvalidDataException();
    }
    await OrphanProbe(token);

    Console.WriteLine(JsonSerializer.Serialize(new
    {
        run, scenario = "native-isolation",
        os = Environment.OSVersion.Version.ToString(), arch = RuntimeInformation.ProcessArchitecture.ToString(),
        runtime = RuntimeInformation.FrameworkDescription, elevated = false, dpapi = true, emptyCapabilities = true,
        canaryDenied = true, networkDenied = true, childDenied = true, cleanEnvironment = true, jobCloseKilled = true,
        fuel = trapped, deadline = true, wasmEcho = true, tagDigest = true, peakWorkerCommitBytes = result.PeakCommitBytes,
        peakHostWorkingSet = Process.GetCurrentProcess().PeakWorkingSet64, elapsedMs = timer.ElapsedMilliseconds
    }));
}

static async Task VerifySample(PluginExecutor executor, CancellationToken token)
{
    var file = Path.Combine(AppContext.BaseDirectory, "sample.cosuser");
    var package = await Package.ReadFileAsync(file, development: false, token);
    if (package.Manifest.Id != "campusos.tag-digest") throw new InvalidDataException();
    bool ready = false;
    await executor.RunAsync(package.Module, new byte[] { 0xfe }, (response, _) =>
    {
        if (response is not [0]) throw new InvalidDataException();
        ready = true;
        return Task.FromResult<byte[]?>(null);
    }, token);
    if (!ready) throw new InvalidDataException();
    var one = new VisiblePost(Guid.NewGuid(), 1, "自习室");
    var two = new VisiblePost(Guid.NewGuid(), 2, "图书馆");
    var command = GuestProtocol.Start(new Gesture("collect", "校园", "", null));
    int round = 0;
    await executor.RunAsync(package.Module, command, (response, _) =>
    {
        if (++round == 1 && response is [1])
            return Task.FromResult<byte[]?>(GuestProtocol.Posts([one, one, two]));
        if (round != 2 || response[0] != 2 ||
            !GuestProtocol.References(response, new() { [one.Id] = one, [two.Id] = two })
                .SequenceEqual([one.Id, two.Id])) throw new InvalidDataException();
        return Task.FromResult<byte[]?>(null);
    }, token);
    if (round != 2) throw new InvalidDataException();
}

[SupportedOSPlatform("windows10.0.22000")]
static async Task OrphanProbe(CancellationToken token)
{
    using var parent = Process.Start(new ProcessStartInfo(Environment.ProcessPath!, "--parent-probe")
        { UseShellExecute = false, RedirectStandardOutput = true, CreateNoWindow = true })!;
    string? profile = null;
    try
    {
        string[] fields = (await parent.StandardOutput.ReadLineAsync(token) ?? "").Split(' ');
        if (fields.Length != 2 || !fields[1].StartsWith("CampusOS.Plugin.", StringComparison.Ordinal) ||
            !Guid.TryParseExact(fields[1]["CampusOS.Plugin.".Length..], "N", out _)) throw new InvalidDataException();
        profile = fields[1];
        using var worker = Process.GetProcessById(int.Parse(fields[0]));
        if (worker.HasExited) throw new InvalidDataException();
        parent.Kill(entireProcessTree: false);
        await parent.WaitForExitAsync(token);
        await worker.WaitForExitAsync(token).WaitAsync(TimeSpan.FromSeconds(3), token);
    }
    finally
    {
        if (!parent.HasExited) parent.Kill();
        if (profile != null) Native.DeleteAppContainerProfile(profile);
    }
}
