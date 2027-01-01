using System.Text;
using System.Text.Json;
using CampusOS.Client.PluginWorker;
using Wasmtime;

internal static class SampleChecks
{
    private sealed record Example(Guid Id, long Revision, string Title);

    internal static void Run()
    {
        static Stream File(string name) => typeof(SampleChecks).Assembly.GetManifestResourceStream(name)!;
        using var posts = File("posts.json");
        var rows = JsonSerializer.Deserialize<Example[]>(posts)!;
        using var input = new MemoryStream();
        using var writer = new BinaryWriter(input);
        writer.Write((byte)0x11);
        writer.Write((ushort)rows.Length);
        foreach (var row in rows)
        {
            writer.Write(row.Id.ToByteArray(true));
            writer.Write(row.Revision);
            var title = Encoding.UTF8.GetBytes(row.Title);
            writer.Write((ushort)title.Length);
            writer.Write(title);
        }
        foreach (var module in new[] { "template.wat", "tag-digest.wat" })
        {
            using var source = new StreamReader(File(module));
            using var guest = new Runtime(Module.ConvertText(source.ReadToEnd()));
            if (guest.Step([254]) is not [0] || guest.Step([16]) is not [1] ||
                guest.Step([17, 0, 0]) is not [0]) throw new InvalidDataException();
            var output = guest.Step(input.ToArray());
            if (module == "template.wat")
            {
                if (output is not [0]) throw new InvalidDataException();
                continue;
            }
            if (output.Length != 35 || output[0] != 2 || output[1] != 2 || output[2] != 0 ||
                new Guid(output.AsSpan(3, 16), true) != rows[0].Id ||
                new Guid(output.AsSpan(19, 16), true) != rows[2].Id) throw new InvalidDataException();
        }
        Console.WriteLine("Template and tag-digest verified (3 rows, 2 unique ids)");
    }
}
