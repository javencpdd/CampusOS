using System.Security.Cryptography;
using System.Text;
using System.Text.Json;

namespace CampusOS.Client.Vault;

public enum Slot
{
    Connection, Device, ModelSecret, ModelSettings, PostDraft, DocumentDraft, PluginRegistration,
    PluginPackage, PluginState, PluginGrant, Revocation, Publisher, Preferences, DraftOwner
}

public sealed record ProfileId
{
    public string SiteKey { get; }
    public Guid Member { get; }

    internal ProfileId(string siteKey, Guid member)
    {
        if (siteKey.Length != 64 || !siteKey.All(char.IsAsciiHexDigitLower) || member == Guid.Empty)
            throw new InvalidDataException();
        SiteKey = siteKey;
        Member = member;
    }

    public ProfileId(Uri origin, Guid site, Guid member)
    {
        if (!origin.IsAbsoluteUri || site == Guid.Empty || member == Guid.Empty ||
            !string.IsNullOrEmpty(origin.UserInfo) || origin.Host.Length == 0) throw new ArgumentException();
        // An arbitrary server cannot select another origin's data by claiming
        // its account and site identifiers.
        string canonical = $"{origin.Scheme}\n{origin.IdnHost.ToLowerInvariant()}\n{origin.Port}\n{site:N}";
        SiteKey = Convert.ToHexStringLower(SHA256.HashData(Encoding.UTF8.GetBytes(canonical)));
        Member = member;
    }
}

public sealed partial class ProfileStore
{
    // 8 MiB UTF-8 text may expand sixfold as JSON Unicode escapes.
    private const int Maximum = (48 << 20) + 65536;
    private readonly string _appData;
    private readonly string _home;
    private readonly IUserProtection _protection;
    private readonly string _context;
    private readonly object _sync = new();
    private static readonly JsonSerializerOptions Options = new()
    {
        MaxDepth = 20, RespectNullableAnnotations = true, RespectRequiredConstructorParameters = true
    };

    public ProfileId Profile { get; }

    public static ProfileStore Open(ProfileId id)
    {
        if (!OperatingSystem.IsWindowsVersionAtLeast(10, 0, 22000)) throw new PlatformNotSupportedException();
        var appData = Environment.GetFolderPath(Environment.SpecialFolder.LocalApplicationData);
        if (!Path.IsPathFullyQualified(appData)) throw new IOException();
        return new ProfileStore(appData, id, new UserProtection());
    }

    internal ProfileStore(string appData, ProfileId id, IUserProtection protection)
    {
        if (!Path.IsPathFullyQualified(appData)) throw new IOException();
        _appData = appData;
        Profile = id;
        _protection = protection;
        _context = $"CampusOS/v1/{id.SiteKey}/{id.Member:N}";
        _home = Child(Child(Child(Child(appData, "CampusOS"), "profiles"), id.SiteKey), id.Member.ToString("N"));
    }

    public void Save<T>(Slot slot, Guid id, T value, string? digest = null)
    {
        var clear = JsonSerializer.SerializeToUtf8Bytes(value, Options);
        try
        {
            if (clear.Length > Maximum) throw new InvalidDataException();
            var packed = _protection.Protect(clear, Binding(slot, id, digest));
            lock (_sync)
            {
                string path = Location(slot, id, digest);
                string next = Path.Combine(Path.GetDirectoryName(path)!, $"{Guid.NewGuid():N}.new");
                try
                {
                    using (var file = new FileStream(next, FileMode.CreateNew, FileAccess.Write, FileShare.None))
                    {
                        file.Write(packed);
                        file.Flush(true);
                    }
                    File.Move(next, path, true);
                }
                finally { File.Delete(next); }
            }
        }
        finally { CryptographicOperations.ZeroMemory(clear); }
    }

    public T? Load<T>(Slot slot, Guid id, string? digest = null) where T : class
    {
        byte[] bytes;
        lock (_sync)
        {
            string path = Location(slot, id, digest);
            try
            {
                using var file = File.OpenRead(path);
                if (file.Length is <= 0 or > Maximum + 65536) throw new InvalidDataException();
                bytes = new byte[checked((int)file.Length)];
                file.ReadExactly(bytes);
            }
            catch (FileNotFoundException) { return null; }
        }
        byte[] clear = _protection.Open(bytes, Binding(slot, id, digest));
        try
        {
            if (clear.Length > Maximum) throw new InvalidDataException();
            return JsonSerializer.Deserialize<T>(clear, Options) ?? throw new InvalidDataException();
        }
        finally { CryptographicOperations.ZeroMemory(clear); }
    }

    public void Erase(Slot slot, Guid id, string? digest = null)
    {
        lock (_sync) File.Delete(Location(slot, id, digest));
    }

    public IReadOnlyList<Guid> List(Slot slot)
    {
        if (Versioned(slot)) throw new ArgumentException("Lookup requires a verified package digest.");
        lock (_sync)
        {
            return Directory.EnumerateFiles(Folder(slot), "*.bin").Select(Path.GetFileNameWithoutExtension)
                .Where(s => Guid.TryParseExact(s, "N", out _)).Select(s => Guid.ParseExact(s!, "N")).ToArray();
        }
    }

    private byte[] Binding(Slot slot, Guid id, string? digest) =>
        Encoding.UTF8.GetBytes($"{_context}/{slot}/{id:N}/{digest}");

    private string Location(Slot slot, Guid id, string? digest)
    {
        if (id == Guid.Empty) throw new ArgumentException(nameof(id));
        string directory = Folder(slot);
        if (Versioned(slot))
        {
            if (digest is not { Length: 64 } || !digest.All(char.IsAsciiHexDigitLower))
                throw new ArgumentException(nameof(digest));
            directory = Child(Child(directory, id.ToString("N")), digest);
        }
        else if (digest != null) throw new ArgumentException(nameof(digest));
        string path = Path.Combine(directory, id.ToString("N") + ".bin");
        if (File.Exists(path)) CheckPlain(path);
        return path;
    }

    private static bool Versioned(Slot slot) => slot is Slot.PluginPackage or Slot.PluginState or Slot.PluginGrant;

    private string Folder(Slot slot)
    {
        // A parent directory may have been replaced since this profile opened.
        // Inspect the chain from the trusted root before touching any child.
        string campus = Path.Combine(_appData, "CampusOS");
        CheckPlain(campus);
        string profiles = Path.Combine(campus, "profiles");
        CheckPlain(profiles);
        CheckPlain(Path.Combine(profiles, Profile.SiteKey));
        CheckPlain(_home);
        if (!Enum.IsDefined(slot)) throw new ArgumentException(nameof(slot));
        return slot switch
        {
            Slot.Device or Slot.ModelSecret => Child(Child(_home, "vault"), slot.ToString()),
            Slot.PluginPackage => Child(_home, "plugins"),
            Slot.PluginState => Child(_home, "state"),
            Slot.PluginGrant => Child(_home, "grants"),
            _ => Child(_home, slot.ToString())
        };
    }

    private static string Child(string parent, string child)
    {
        string path = Path.Combine(parent, child);
        Directory.CreateDirectory(path);
        CheckPlain(path);
        return path;
    }

    private static void CheckPlain(string path)
    {
        if ((File.GetAttributes(path) & FileAttributes.ReparsePoint) != 0) throw new InvalidDataException();
    }
}
