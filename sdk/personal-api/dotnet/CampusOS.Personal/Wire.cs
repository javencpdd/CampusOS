using System.Globalization;
using System.Net.Http.Headers;
using System.Text.Json;
using System.Text.Json.Serialization;

namespace CampusOS.Personal;

internal sealed class Wire : IDisposable
{
    private static readonly JsonSerializerOptions Options = new()
    {
        DefaultIgnoreCondition = JsonIgnoreCondition.WhenWritingNull,
        RespectNullableAnnotations = true,
        MaxDepth = 20
    };
    private readonly HttpClient _http;
    private string? _proof;

    internal Wire(HttpClient http, string proof, string prefix)
    {
        if (string.IsNullOrEmpty(proof) || proof.Length != 86 ||
            !proof.StartsWith(prefix, StringComparison.Ordinal) || proof[42] != '.' ||
            !Guid.TryParseExact(proof.AsSpan(6, 36), "D", out var id) || id == Guid.Empty ||
            proof[43..].Any(c => !(char.IsAsciiLetterOrDigit(c) || c is '-' or '_')))
            throw new ArgumentException("Wrong credential type or format.", nameof(proof));
        _http = http;
        _proof = proof;
    }

    public void Dispose() => Interlocked.Exchange(ref _proof, null);

    internal static string Query(string route, params (string Name, object? Value)[] fields)
    {
        var query = string.Join("&", fields.Where(f => f.Value != null).Select(f =>
            f.Name + "=" + Uri.EscapeDataString(Convert.ToString(f.Value, CultureInfo.InvariantCulture)!)));
        if (query.Length > 4096) throw new ArgumentException("Query exceeds the contract limit.");
        return query.Length == 0 ? route : route + "?" + query;
    }

    internal static HttpContent Json<T>(T value, int maximum)
    {
        ArgumentNullException.ThrowIfNull(value);
        var bytes = JsonSerializer.SerializeToUtf8Bytes(value, Options);
        if (bytes.Length > maximum) throw new ArgumentException("Request exceeds the contract limit.");
        var content = new ByteArrayContent(bytes);
        content.Headers.ContentType = new MediaTypeHeaderValue("application/json");
        return content;
    }

    internal static HttpContent Binary(Stream stream, long length, int maximum)
    {
        if (length <= 0 || length > maximum || !stream.CanRead ||
            stream.CanSeek && stream.Length - stream.Position != length)
            throw new ArgumentException("Invalid upload stream or length.");
        var content = new StreamContent(stream);
        content.Headers.ContentType = new MediaTypeHeaderValue("application/octet-stream");
        content.Headers.ContentLength = length;
        return content;
    }

    internal Task<T> ReadAsync<T>(HttpMethod method, string route, HttpContent? input, int status, CancellationToken ct) =>
        ExecuteAsync(method, route, input, status, async (response, token) =>
        {
            var data = await ReadJson(response, 2 << 20, token);
            var result = JsonSerializer.Deserialize<T>(data, Options) ?? throw Protocol();
            if (result is SessionInfo { Version: not "v1" })
                throw new PersonalApiException(0, "unsupported_version");
            return result;
        }, ct);

    internal Task EmptyAsync(HttpMethod method, string route, HttpContent? input, int status, CancellationToken ct) =>
        ExecuteAsync(method, route, input, status, (_, _) => Task.FromResult(true), ct);

    internal Task DownloadAsync(HttpMethod method, string route, HttpContent? input, int status, Stream destination, CancellationToken ct) =>
        ExecuteAsync(method, route, input, status, async (response, token) =>
        {
            var headers = response.Content.Headers;
            if (headers.ContentType?.MediaType != "application/octet-stream" ||
                headers.ContentEncoding.Count != 0 || headers.ContentLength is not long size ||
                size < 1 || size > 8 << 20) throw Protocol();
            await using var stream = await response.Content.ReadAsStreamAsync(token);
            var buffer = new byte[65536];
            long total = 0;
            int count;
            while ((count = await stream.ReadAsync(buffer, token)) != 0)
            {
                total += count;
                if (total > size) throw Protocol();
                await destination.WriteAsync(buffer.AsMemory(0, count), token);
            }
            if (total != size) throw new PersonalApiException(0, "incomplete_download");
            return true;
        }, ct);

    private async Task<T> ExecuteAsync<T>(HttpMethod method, string route, HttpContent? body, int expected,
        Func<HttpResponseMessage, CancellationToken, Task<T>> accept, CancellationToken ct)
    {
        // Only generated paths can reach this method. Redirects and ambient
        // cookies are disabled on the dedicated handler, even for local tests.
        using var request = new HttpRequestMessage(method, route[1..]) { Content = body };
        var proof = Volatile.Read(ref _proof);
        ObjectDisposedException.ThrowIf(proof == null, this);
        request.Headers.Authorization = new AuthenticationHeaderValue("Bearer", proof);
        using var timeout = CancellationTokenSource.CreateLinkedTokenSource(ct);
        timeout.CancelAfter(TimeSpan.FromSeconds(40));
        try
        {
            using var response = await _http.SendAsync(request, HttpCompletionOption.ResponseHeadersRead, timeout.Token);
            if ((int)response.StatusCode != expected)
                throw await FailureAsync(response, timeout.Token);
            return await accept(response, timeout.Token);
        }
        catch (OperationCanceledException) when (ct.IsCancellationRequested) { throw new OperationCanceledException(ct); }
        catch (OperationCanceledException) { throw new PersonalApiException(0, "timeout"); }
        catch (JsonException) { throw Protocol(); }
        catch (Exception e) when (e is IOException or HttpRequestException) { throw new PersonalApiException(0, "transfer_failed"); }
    }

    private static PersonalApiException Protocol() => new(0, "invalid_response");

    private static async Task<byte[]> ReadJson(HttpResponseMessage response, int maximum, CancellationToken ct)
    {
        var headers = response.Content.Headers;
        if (headers.ContentType?.MediaType != "application/json" || headers.ContentEncoding.Count != 0 ||
            headers.ContentLength > maximum) throw Protocol();
        await using var stream = await response.Content.ReadAsStreamAsync(ct);
        using var output = new MemoryStream();
        var buffer = new byte[8192];
        int count;
        while ((count = await stream.ReadAsync(buffer, ct)) != 0)
        {
            if (count + output.Length > maximum) throw Protocol();
            output.Write(buffer, 0, count);
        }
        return output.ToArray();
    }

    private static async Task<PersonalApiException> FailureAsync(HttpResponseMessage response, CancellationToken ct)
    {
        int status = (int)response.StatusCode;
        if (status is >= 300 and < 400) return new(status, "redirect_refused");
        string code = "unexpected_response";
        Guid? id = null;
        try
        {
            using var document = JsonDocument.Parse(await ReadJson(response, 4096, ct));
            var root = document.RootElement;
            if (root.ValueKind == JsonValueKind.Object)
            {
                if (root.TryGetProperty("code", out var value) && value.ValueKind == JsonValueKind.String &&
                    value.GetString() is string name && name is
                        "invalid_input" or "authentication_required" or "forbidden" or "not_found" or "conflict" or
                        "body_too_large" or "json_required" or "binary_required" or "busy" or "unavailable" or
                        "quota_exhausted" or "document_duplicate_file" or "internal_error") code = name;
                if (root.TryGetProperty("requestId", out var request) && request.ValueKind == JsonValueKind.String &&
                    request.TryGetGuid(out var guid)) id = guid;
            }
        }
        catch (Exception e) when (e is JsonException or PersonalApiException) { }
        return new(status, code, id, response.Headers.RetryAfter?.Delta);
    }
}
