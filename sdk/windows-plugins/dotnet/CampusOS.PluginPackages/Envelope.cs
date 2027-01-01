using System.Buffers.Binary;
using System.IO.Compression;

namespace CampusOS.PluginPackages;

// A stored-only ZIP with a single canonical encoding. No paths are extracted.
// Re-encoding also checks local headers, CRCs, attributes, order and hidden data.
internal static class Envelope
{
    private static readonly string[] Names = ["manifest.json", "plugin.wasm", "signature.json"];
    private static readonly int[] Limits = [32768, Package.Maximum, 2048];
    private const uint End = 0x06054B50;
    private const uint DirectoryEntry = 0x02014B50;

    internal static byte[] Write(byte[][] parts)
    {
        if (parts.Length is not (2 or 3) || parts.Sum(p => p.Length) > Package.Maximum) throw Invalid();
        using var buffer = new MemoryStream();
        using (var archive = new ZipArchive(buffer, ZipArchiveMode.Create, true))
        {
            for (int i = 0; i < parts.Length; i++)
            {
                if (parts[i].Length == 0 || parts[i].Length > Limits[i]) throw Invalid();
                var entry = archive.CreateEntry(Names[i], CompressionLevel.NoCompression);
                entry.LastWriteTime = new DateTimeOffset(2000, 1, 1, 0, 0, 0, TimeSpan.Zero);
                entry.ExternalAttributes = 0;
                using var output = entry.Open();
                output.Write(parts[i]);
            }
        }
        if (buffer.Length > Package.Maximum) throw Invalid();
        var bytes = buffer.ToArray();
        int at = checked((int)BinaryPrimitives.ReadUInt32LittleEndian(bytes.AsSpan(bytes.Length - 6)));
        for (int i = 0; i < parts.Length; i++)
        {
            if (BinaryPrimitives.ReadUInt32LittleEndian(bytes.AsSpan(at)) != DirectoryEntry) throw Invalid();
            // Neutralize only the writer OS field. Producers on Windows and
            // Unix otherwise generate different central-directory headers.
            bytes[at + 5] = 0;
            at += 46 + Names[i].Length;
        }
        if (at != bytes.Length - 22) throw Invalid();
        return bytes;
    }

    internal static byte[][] Read(byte[] bytes)
    {
        if (bytes.Length is < 22 or > Package.Maximum) throw Invalid();
        ReadOnlySpan<byte> tail = bytes.AsSpan(bytes.Length - 22);
        int count = BinaryPrimitives.ReadUInt16LittleEndian(tail[10..]);
        long size = BinaryPrimitives.ReadUInt32LittleEndian(tail[12..]);
        long start = BinaryPrimitives.ReadUInt32LittleEndian(tail[16..]);
        if (BinaryPrimitives.ReadUInt32LittleEndian(tail) != End || BinaryPrimitives.ReadUInt32LittleEndian(tail[4..]) != 0 ||
            count is not (2 or 3) || BinaryPrimitives.ReadUInt16LittleEndian(tail[8..]) != count ||
            BinaryPrimitives.ReadUInt16LittleEndian(tail[20..]) != 0 || size > 256 || start + size != bytes.Length - 22)
            throw Invalid();
        using var buffer = new MemoryStream(bytes, false);
        using var archive = new ZipArchive(buffer, ZipArchiveMode.Read);
        if (archive.Entries.Count != count) throw Invalid();
        var parts = new byte[count][];
        long total = 0;
        for (int i = 0; i < count; i++)
        {
            var entry = archive.Entries[i];
            if (entry.FullName != Names[i] || entry.ExternalAttributes != 0 || entry.Length <= 0 ||
                entry.Length > Limits[i] || entry.CompressedLength != entry.Length ||
                (total += entry.Length) > Package.Maximum) throw Invalid();
            using var input = entry.Open();
            parts[i] = new byte[entry.Length];
            input.ReadExactly(parts[i]);
            if (input.ReadByte() != -1) throw Invalid();
        }
        if (!bytes.AsSpan().SequenceEqual(Write(parts))) throw Invalid();
        return parts;
    }

    private static InvalidDataException Invalid() => new("Invalid or noncanonical .cosuser envelope.");
}
