using System.Diagnostics;
using System.Reflection.PortableExecutable;

// Inspect the assemblies as data. Never load code from a staged installer.
internal static class ReleaseChecks
{
    private static bool HasReleaseMetadata(string file)
    {
        using var stream = File.OpenRead(file);
        using var image = new PEReader(stream);
        if (!image.HasMetadata) return false;
        var entries = image.ReadDebugDirectory();
        return entries is [{ Type: DebugDirectoryEntryType.Reproducible, DataSize: 0 }];
    }

    internal static int Check(string app, string version)
    {
        // The unshipped checks assembly intentionally contains an embedded PDB.
        if (HasReleaseMetadata(typeof(ReleaseChecks).Assembly.Location))
            throw new InvalidDataException("Release checks must reject the assembly with debug symbols.");

        var count = 0;
        foreach (var file in Directory.EnumerateFiles(app, "CampusOS.*.dll", SearchOption.AllDirectories))
        {
            var name = Path.GetFileName(file);
            if (!HasReleaseMetadata(file))
                throw new InvalidDataException($"Missing reproducible build marker or unexpected debug data in {name}.");
            var expected = name is "CampusOS.Personal.dll" or "CampusOS.PluginPackages.dll" ? "1.0.0-dev" : version;
            if (FileVersionInfo.GetVersionInfo(file).ProductVersion != expected)
                throw new InvalidDataException($"Unexpected informational version in {name}.");
            count++;
        }
        if (count != 11) throw new InvalidDataException("Unexpected release assembly count.");
        Console.WriteLine($"Release metadata checked for {count} assemblies. Debug symbols rejected.");
        return 0;
    }
}
