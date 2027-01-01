using System.Net;
using System.Net.Http.Headers;
using System.Security.Cryptography;
using System.Text.Json;

namespace CampusOS.Client.Models;

internal static class ModelTransport
{
    private const int ResponseLimit = 512 << 10;

    internal static async Task<string> SendAsync(Uri target, string secret, ModelPreview input, CancellationToken token)
    {
        // A new handler prevents cookie, proxy, authentication and connection
        // state from crossing an account or provider boundary.
        using var handler = new SocketsHttpHandler
        {
            AllowAutoRedirect = false, UseCookies = false, UseProxy = false,
            Credentials = null, AutomaticDecompression = DecompressionMethods.None,
            ConnectTimeout = TimeSpan.FromSeconds(12), MaxResponseHeadersLength = 32,
            ActivityHeadersPropagator = null
        };
        using var http = new HttpClient(handler)
        {
            Timeout = Timeout.InfiniteTimeSpan, MaxResponseContentBufferSize = ResponseLimit
        };
        var body = JsonSerializer.SerializeToUtf8Bytes(new
        {
            model = input.Target.Settings.Model,
            messages = new[] {
                new { role = "system", content = input.Instruction },
                new { role = "user", content = input.Text }
            },
            stream = false,
            store = false
        });
        try
        {
            using var call = new HttpRequestMessage(HttpMethod.Post, target) { Content = new ByteArrayContent(body) };
            call.Content.Headers.ContentType = new MediaTypeHeaderValue("application/json");
            call.Headers.Accept.Add(new MediaTypeWithQualityHeaderValue("application/json"));
            if (secret.Length != 0) call.Headers.Authorization = new AuthenticationHeaderValue("Bearer", secret);
            using var response = await http.SendAsync(call, HttpCompletionOption.ResponseHeadersRead, token).ConfigureAwait(false);
            if ((int)response.StatusCode is >= 300 and <= 399) throw new ModelException(ModelFailure.Redirect);
            if (response.StatusCode != HttpStatusCode.OK) throw new ModelException(ModelFailure.Rejected);
            var headers = response.Content.Headers;
            if (headers.ContentLength is > ResponseLimit || headers.ContentEncoding.Count != 0 ||
                !string.Equals(headers.ContentType?.MediaType, "application/json", StringComparison.OrdinalIgnoreCase))
                throw new ModelException(ModelFailure.InvalidResponse);
            await response.Content.LoadIntoBufferAsync(ResponseLimit, token).ConfigureAwait(false);
            var bytes = await response.Content.ReadAsByteArrayAsync(token).ConfigureAwait(false);
            try { return Answer(bytes, secret); }
            finally { CryptographicOperations.ZeroMemory(bytes); }
        }
        catch (Exception e) when (e is JsonException or InvalidOperationException or KeyNotFoundException)
        {
            throw new ModelException(ModelFailure.InvalidResponse);
        }
        catch (Exception e) when (e is HttpRequestException or IOException)
        {
            token.ThrowIfCancellationRequested();
            throw new ModelException(ModelFailure.Unavailable);
        }
        finally { CryptographicOperations.ZeroMemory(body); }
    }

    // Extra provider metadata is allowed. A second spelling of a protocol
    // field must not hide a conflicting value or a requested tool invocation.
    private static void RequireSpelling(JsonElement element, params ReadOnlySpan<string> keys)
    {
        foreach (var field in element.EnumerateObject())
        {
            string name = field.Name;
            foreach (string key in keys)
                if (name != key && string.Equals(name, key, StringComparison.OrdinalIgnoreCase))
                    throw new ModelException(ModelFailure.InvalidResponse);
        }
    }

    private static string Answer(byte[] bytes, string secret)
    {
        using var json = JsonDocument.Parse(bytes, new JsonDocumentOptions { MaxDepth = 16, AllowDuplicateProperties = false });
        RequireSpelling(json.RootElement, "choices");
        var choices = json.RootElement.GetProperty("choices");
        if (choices.GetArrayLength() != 1) throw new ModelException(ModelFailure.InvalidResponse);
        var choice = choices[0];
        RequireSpelling(choice, "finish_reason", "message");
        var message = choice.GetProperty("message");
        RequireSpelling(message, "role", "content", "tool_calls", "function_call");
        if (choice.GetProperty("finish_reason").GetString() != "stop" ||
            message.GetProperty("role").GetString() != "assistant" ||
            message.TryGetProperty("tool_calls", out var tools) && tools.ValueKind != JsonValueKind.Null &&
                (tools.ValueKind != JsonValueKind.Array || tools.GetArrayLength() != 0) ||
            message.TryGetProperty("function_call", out var function) && function.ValueKind != JsonValueKind.Null ||
            message.GetProperty("content").GetString() is not { } text || !Rules.Plain(text) ||
            secret.Length != 0 && text.Contains(secret, StringComparison.Ordinal))
            throw new ModelException(ModelFailure.InvalidResponse);
        return text;
    }
}
