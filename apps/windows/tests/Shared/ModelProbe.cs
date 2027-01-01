using System.IO;
using System.Net;
using System.Net.Sockets;
using System.Text;
using System.Text.Json;
using CampusOS.Client.Models;

// Literal loopback only. There is no server credential, proxy or internet access.
internal sealed class ModelProbe : IDisposable
{
    private static void True(bool condition, [System.Runtime.CompilerServices.CallerLineNumber] int line = 0)
    {
        if (!condition) throw new InvalidDataException($"Unexpected model traffic at line {line}");
    }

    private readonly TcpListener _listener = new(IPAddress.Loopback, 0);
    internal string Origin { get; }
    internal string Endpoint => Origin + "/v1/chat/completions";
    private int _accepted;
    internal int Accepted => Volatile.Read(ref _accepted);
    internal bool Pending => _listener.Pending();

    internal ModelProbe()
    {
        _listener.Start(2);
        Origin = $"http://127.0.0.1:{((IPEndPoint)_listener.LocalEndpoint).Port}";
    }

    public void Dispose() => _listener.Stop();

    internal static string Answer(string text) => JsonSerializer.Serialize(new
    {
        choices = new[] { new { message = new { role = "assistant", content = text }, finish_reason = "stop" } }
    });

    internal async Task RespondAsync(string key, Func<ModelPreview> approved, string answer, int status = 200,
        string extra = "", TaskCompletionSource? arrived = null, Task? hold = null, bool partialBody = false)
    {
        using var cancel = new CancellationTokenSource(TimeSpan.FromSeconds(8));
        var ct = cancel.Token;
        using var client = await _listener.AcceptTcpClientAsync(ct);
        Interlocked.Increment(ref _accepted);
        await using var stream = client.GetStream();
        var headers = new List<byte>();
        var b = new byte[1];
        while (headers.Count < 16384)
        {
            await stream.ReadExactlyAsync(b, ct);
            headers.Add(b[0]);
            if (b[0] == 10 && headers.Count >= 4 && headers[^2] == 13 && headers[^3] == 10 && headers[^4] == 13) break;
        }
        var head = Encoding.ASCII.GetString(headers.ToArray());
        var lines = head.Split("\r\n", StringSplitOptions.RemoveEmptyEntries);
        True(lines[0] == "POST /v1/chat/completions HTTP/1.1");
        var h = lines.Skip(1).Select(l => l.Split(": ", 2)).ToDictionary(p => p[0], p => p[1], StringComparer.OrdinalIgnoreCase);
        True(h["Host"] == new Uri(Endpoint).Authority && h["Content-Type"] == "application/json");
        True(key == "" ? !h.ContainsKey("Authorization") : h["Authorization"] == "Bearer " + key);
        True(!head.Contains("cosd1_", StringComparison.OrdinalIgnoreCase) &&
            !head.Contains("cosa1_", StringComparison.OrdinalIgnoreCase) && h.Keys.All(name => new[] {
            "Host", "Authorization", "Accept", "Content-Type", "Content-Length"
        }.Contains(name, StringComparer.OrdinalIgnoreCase)));
        var size = int.Parse(h["Content-Length"]);
        True(size is > 0 and < 256 * 1024);
        var bytes = new byte[size];
        await stream.ReadExactlyAsync(bytes, ct);
        using var data = JsonDocument.Parse(bytes);
        var root = data.RootElement;
        var preview = approved();
        True(root.EnumerateObject().Count() == 4 && root.GetProperty("model").GetString() == preview.Target.Settings.Model &&
            !root.GetProperty("store").GetBoolean() && !root.GetProperty("stream").GetBoolean());
        var messages = root.GetProperty("messages");
        True(messages.GetArrayLength() == 2);
        foreach (var (num, role, content) in new[] { (0, "system", preview.Instruction), (1, "user", preview.Text) })
        {
            var value = messages[num];
            True(value.EnumerateObject().Count() == 2 && value.GetProperty("role").GetString() == role &&
                value.GetProperty("content").GetString() == content);
        }
        var body = Encoding.UTF8.GetBytes(answer);
        string response = $"HTTP/1.1 {status} Reply\r\nContent-Type: application/json\r\n{extra}" +
            $"Content-Length: {body.Length}\r\nConnection: close\r\n\r\n";
        await stream.WriteAsync(Encoding.ASCII.GetBytes(response), ct);
        if (!partialBody) await stream.WriteAsync(body, ct);
        arrived?.TrySetResult();
        if (hold != null) await hold.WaitAsync(ct);
    }
}
