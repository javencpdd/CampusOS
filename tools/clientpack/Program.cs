using System.Reflection;
using System.Security.Cryptography;
using System.Text;
using CampusOS.PluginPackages;
using CampusOS.ClientPack;
using Wasmtime;
using Module = Wasmtime.Module;

try
{
    switch (args)
    {
        case ["init", var directory]:
            Initialize(directory);
            break;
        case ["keygen", var key]:
            CreateKey(key);
            break;
        case ["check", var source]:
            bool directoryInput = Directory.Exists(source);
            var package = directoryInput ? Package.Read(Compose(source, null), true) :
                await Package.ReadFileAsync(source, true, default);
            if (!directoryInput) ModuleChecks.Validate(package.Module.Span);
            Console.WriteLine(Describe(package));
            break;
        case ["pack", var source, var destination]:
            Pack(source, destination, null);
            break;
        case ["pack", var source, var destination, "--sign", var key]:
            Pack(source, destination, key);
            break;
        default:
            Console.Error.WriteLine("clientpack init DIR | check DIR_OR_PACKAGE | keygen PRIVATE.coskey | pack DIR OUT.cosuser [--sign PRIVATE.coskey]");
            return 2;
    }
    return 0;
}
catch (AuthoringError e)
{
    Console.Error.WriteLine(e.Message);
    return 1;
}
catch (Exception e)
{
    Console.Error.WriteLine($"Plugin authoring failed ({e.GetType().Name}). Check format, size, path and signing credentials.");
    return 1;
}

static void Initialize(string path)
{
    if (Directory.Exists(path) || File.Exists(path)) throw new IOException();
    Directory.CreateDirectory(path);
    foreach (var name in new[] { "manifest.json", "plugin.wat" })
    {
        using var input = Assembly.GetExecutingAssembly().GetManifestResourceStream(name)!;
        using var file = new FileStream(Path.Combine(path, name), FileMode.CreateNew, FileAccess.Write, FileShare.None);
        input.CopyTo(file);
    }
    Console.WriteLine("Template created. Edit manifest.json and plugin.wat, then check and pack.");
}

static byte[] Read(string path, int maximum)
{
    if ((File.GetAttributes(path) & FileAttributes.ReparsePoint) != 0) throw new InvalidDataException();
    using var stream = File.OpenRead(path);
    if (stream.Length is < 1 || stream.Length > maximum) throw new InvalidDataException();
    var bytes = new byte[stream.Length];
    stream.ReadExactly(bytes);
    return bytes;
}

static byte[] Compose(string source, string? key)
{
    var manifest = Read(Path.Combine(source, "manifest.json"), 32768);
    try { Manifest.Parse(manifest); }
    catch (Exception e) when (e is System.Text.Json.JsonException or InvalidDataException)
    {
        throw new AuthoringError("[manifest] 请核对 manifest.json 的字段、版本、命令和权限。");
    }
    var wat = Path.Combine(source, "plugin.wat");
    var binary = Path.Combine(source, "plugin.wasm");
    if (File.Exists(wat) == File.Exists(binary))
        throw new AuthoringError("[module-file] 请选择 plugin.wat 或 plugin.wasm 中的一个作为入口。");
    byte[] module;
    try
    {
        module = File.Exists(wat)
            ? Module.ConvertText(new UTF8Encoding(false, true).GetString(Read(wat, 1 << 20)))
            : Read(binary, Package.Maximum);
    }
    catch (Exception e) when (e is DecoderFallbackException or WasmtimeException)
    {
        throw new AuthoringError("[wasm-format] 请使用 UTF-8 并检查 plugin.wat 语法。");
    }
    // Reject incompatible modules before opening a signing key or prompting for its password.
    ModuleChecks.Validate(module);
    using var signer = key == null ? null : ReadKey(key);
    return Package.Build(manifest, module, signer);
}

static void Pack(string directory, string destination, string? key)
{
    if (!destination.EndsWith(".cosuser", StringComparison.OrdinalIgnoreCase)) throw new ArgumentException();
    var bytes = Compose(directory, key);
    var report = Describe(Package.Read(bytes, key == null));
    using (var file = new FileStream(destination, FileMode.CreateNew, FileAccess.Write, FileShare.None))
        file.Write(bytes);
    Console.WriteLine(report);
}

static string Describe(Package package)
{
    var manifest = package.Manifest;
    return string.Join(Environment.NewLine,
        $"{manifest.Id} {manifest.Version} windows-user api={manifest.HostApi}",
        "capabilities=" + string.Join(',', manifest.Permissions),
        "sha256=" + package.Digest,
        "publisher=" + (package.Fingerprint ?? "unsigned (development only)"));
}

static void CreateKey(string path)
{
    if (!path.EndsWith(".coskey", StringComparison.OrdinalIgnoreCase)) throw new ArgumentException();
    using var key = ECDsa.Create(ECCurve.NamedCurves.nistP256);
    var password = Unlock();
    try
    {
        var encoded = key.ExportEncryptedPkcs8PrivateKey(password, new PbeParameters(
            PbeEncryptionAlgorithm.Aes256Cbc, HashAlgorithmName.SHA256, 600000));
        var options = new FileStreamOptions { Mode = FileMode.CreateNew, Access = FileAccess.Write, Share = FileShare.None };
        if (!OperatingSystem.IsWindows()) options.UnixCreateMode = UnixFileMode.UserRead | UnixFileMode.UserWrite;
        using (var file = new FileStream(path, options)) file.Write(encoded);
        Console.WriteLine("publisher=" + Package.Hash(key.ExportSubjectPublicKeyInfo()));
    }
    finally { Array.Clear(password); }
}

static ECDsa ReadKey(string path)
{
    var encoded = Read(path, 4096);
    var key = ECDsa.Create();
    var password = Unlock();
    try
    {
        key.ImportEncryptedPkcs8PrivateKey(password, encoded, out int consumed);
        if (consumed != encoded.Length) throw new CryptographicException();
        return key;
    }
    catch
    {
        key.Dispose();
        throw;
    }
    finally { Array.Clear(password); }
}

static char[] Unlock()
{
    Console.Error.Write("Signing key passphrase (12-256 characters): ");
    var password = new List<char>();
    try
    {
        while (password.Count <= 256)
        {
            if (Console.IsInputRedirected)
            {
                int c = Console.In.Read();
                if (c is -1 or 10 or 13) break;
                password.Add((char)c);
                continue;
            }
            var next = Console.ReadKey(true);
            if (next.Key == ConsoleKey.Enter) break;
            if (next.Key == ConsoleKey.Backspace && password.Count > 0) password.RemoveAt(password.Count - 1);
            else if (!char.IsControl(next.KeyChar)) password.Add(next.KeyChar);
        }
        Console.Error.WriteLine();
        return password.Count is >= 12 and <= 256 ? password.ToArray() : throw new ArgumentException();
    }
    finally { System.Runtime.InteropServices.CollectionsMarshal.AsSpan(password).Clear(); }
}
