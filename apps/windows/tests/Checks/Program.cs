using CampusOS.Client.Broker;
using CampusOS.Client.Protocol;
using CampusOS.Client.Vault;

if (args is ["--release", string app, string version]) return ReleaseChecks.Check(app, version);
if (args is ["--plugin-flow", string package]) return await TagDigestChecks.RunAsync(package);
if (args is ["--upload-outcomes"]) return await UploadOutcomes.RunAsync();
if (args is ["--reading"]) return await ReadingChecks.RunAsync();
if (args is ["--forum"]) return await ForumTests.RunAsync();
if (args is ["--decline-import"]) return await ForumTests.RunAsync(declineOnly: true);
if (args.Length != 0) return 2;
await VerifyTransport();
VerifyVault();
AccountChecks.Verify();
DraftChecks.Verify();
AppearanceChecks.Verify();
DeviceReviewChecks.Verify();
Packages.Verify();
await ModelChecks.RunAsync();
if (!PluginExecutor.Supported)
{
    await ThrowsAsync<PlatformNotSupportedException>(() => PluginExecutor.VerifyAsync(default));
    Throws<PlatformNotSupportedException>(() => ProfileStore.Open(NewId()));
}
Console.WriteLine("Protocol and profile checks passed");
return 0;

static async Task VerifyTransport()
{
    using var frames = new MemoryStream();
    var host = Channel.ForHost(Stream.Null, frames);
    await host.SendAsync(FrameKind.Hello, default, default);
    byte[] module = new byte[Limits.Message * 2 + 5];
    Random.Shared.NextBytes(module);
    await ModuleTransfer.WriteAsync(host, module, default);
    frames.Position = 0;
    var worker = Channel.ForWorker(frames, Stream.Null);
    await worker.ExpectAsync(FrameKind.Hello, default);
    var start = await worker.ReadAsync(default, FrameKind.Module);
    True((await ModuleTransfer.ReadAsync(worker, start.Payload, default)).SequenceEqual(module));
    await ThrowsAsync<InvalidDataException>(() => host.SendAsync(FrameKind.Input, new byte[Limits.Message + 1], default));
    foreach (int offset in new[] { 0, 4, 20, 24, 31, 32 + 4, 32 + 20, 32 + 24, 32 + 31, 64, 68, (int)frames.Length - 1 })
    {
        var bytes = frames.ToArray();
        bytes[offset] ^= 0x80;
        var broken = Channel.ForWorker(new MemoryStream(bytes), Stream.Null);
        await ThrowsAsync<InvalidDataException>(async () =>
        {
            await broken.ExpectAsync(FrameKind.Hello, default);
            var info = await broken.ReadAsync(default, FrameKind.Module);
            await ModuleTransfer.ReadAsync(broken, info.Payload, default);
        });
    }
    var shortPipe = Channel.ForWorker(new MemoryStream(new byte[31]), Stream.Null);
    await ThrowsAsync<EndOfStreamException>(() => shortPipe.ExpectAsync(FrameKind.Hello, default));
}

static ProfileId NewId() => new(new Uri("https://campus.invalid"), Guid.NewGuid(), Guid.NewGuid());

static void VerifyVault()
{
    using var area = new TestArea();
    var site = Guid.NewGuid();
    var user = Guid.NewGuid();
    ProfileStore Open(Guid member, string host) => area.Open(new ProfileId(new Uri(host), site, member));
    var first = Open(user, "https://campus.invalid");
    var copy = Open(user, "https://CAMPUS.invalid:443/");
    var second = Open(Guid.NewGuid(), "https://campus.invalid");
    var other = Open(user, "https://other.invalid");
    var device = Guid.NewGuid();
    first.Save(Slot.Device, device, "private-test");
    True(copy.Load<string>(Slot.Device, device) == "private-test" && first.List(Slot.Device).Single() == device);
    True(second.Load<string>(Slot.Device, device) == null && other.Load<string>(Slot.Device, device) == null);
    True(first.Load<string>(Slot.ModelSecret, device) == null);
    var file = Directory.GetFiles(area.Root, "*.bin", SearchOption.AllDirectories).Single();
    True(!File.ReadAllText(file).Contains("private-test", StringComparison.Ordinal));
    var previous = File.ReadAllBytes(file);
    first.Save(Slot.ModelSecret, device, "model");
    var name = Directory.GetFiles(area.Root, "*.bin", SearchOption.AllDirectories).Single(f => f != file);
    File.WriteAllBytes(name, previous);
    Throws<InvalidDataException>(() => first.Load<string>(Slot.ModelSecret, device));
    first.Erase(Slot.Device, device);
    True(copy.Load<string>(Slot.Device, device) == null);
    string a = new('a', 64);
    first.Save(Slot.PluginState, device, "old", a);
    True(first.Load<string>(Slot.PluginState, device, new string('b', 64)) == null);
    Throws<ArgumentException>(() => first.Load<string>(Slot.PluginState, device, "../other"));
    Throws<ArgumentException>(() => first.Save(Slot.Device, Guid.Empty, "x"));
    Throws<ArgumentException>(() => first.Save((Slot)101, device, "x"));
    if (!OperatingSystem.IsWindows())
    {
        string profiles = Path.Combine(area.Root, "CampusOS", "profiles");
        string moved = Path.Combine(area.Root, "before");
        Directory.Move(profiles, moved);
        Directory.CreateSymbolicLink(profiles, moved);
        Throws<InvalidDataException>(() => PluginExecutor.ProbeDirectory(area.Root));
        Throws<InvalidDataException>(() => first.Load<string>(Slot.PluginState, device, a));
        Throws<InvalidDataException>(() => first.Erase(Slot.PluginState, device, a));
        Throws<InvalidDataException>(() => first.Save(Slot.Device, device, "replaced"));
        Directory.Delete(profiles);
        Directory.Move(moved, profiles);
        True(first.Load<string>(Slot.PluginState, device, a) == "old" && first.List(Slot.Device).Count == 0);
    }
}
