namespace CampusOS.Client.Vault;

public sealed partial class ProfileStore
{
    public static IReadOnlyList<ProfileStore> Profiles()
    {
        if (!OperatingSystem.IsWindowsVersionAtLeast(10, 0, 22000)) throw new PlatformNotSupportedException();
        return Discover(Environment.GetFolderPath(Environment.SpecialFolder.LocalApplicationData), new UserProtection());
    }

    internal static IReadOnlyList<ProfileStore> Discover(string appData, IUserProtection protection)
    {
        if (!Path.IsPathFullyQualified(appData)) throw new IOException();
        var profiles = Child(Child(appData, "CampusOS"), "profiles");
        var items = new List<ProfileStore>();
        foreach (var folder in Directory.EnumerateDirectories(profiles))
        {
            string site = Path.GetFileName(folder);
            if (site.Length != 64 || !site.All(char.IsAsciiHexDigitLower)) continue;
            CheckPlain(folder);
            foreach (var member in Directory.EnumerateDirectories(folder))
            {
                if (!Guid.TryParseExact(Path.GetFileName(member), "N", out var id) || id == Guid.Empty) continue;
                CheckPlain(member);
                items.Add(new ProfileStore(appData, new ProfileId(site, id), protection));
            }
        }
        return items;
    }
}
