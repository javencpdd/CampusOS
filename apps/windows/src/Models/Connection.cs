using System.Globalization;
using System.Runtime.CompilerServices;
using System.Text.RegularExpressions;

[assembly: InternalsVisibleTo("CampusOS.Checks")]

namespace CampusOS.Client.Models;

[Flags]
public enum ModelUse { Summarize = 1, Rewrite = 2 }

public sealed record ModelSettings(string Alias, string Endpoint, string Model, ModelUse Uses)
{
    public string Scenes => Uses switch
    {
        ModelUse.Summarize => "概括选区",
        ModelUse.Rewrite => "改写草稿",
        ModelUse.Summarize | ModelUse.Rewrite => "概括选区、改写草稿",
        _ => throw new ArgumentException()
    };
}

public sealed record Connection(Guid Id, Guid Revision, ModelSettings Settings, bool Authenticated)
{
    public string Display => $"{Settings.Alias}  ·  {Settings.Model}  ·  {new Uri(Settings.Endpoint).Authority}";
}

public sealed record ModelPreview(Connection Target, ModelUse Use, string Source, string Instruction, string Text)
{
    public override string ToString() => $"ModelPreview({Use})";
}

public enum ModelFailure
{
    Settings, Destination, Credential, Stale, Input, Redirect, Rejected, Unavailable, InvalidResponse, Timeout
}

// Do not retain provider error bodies, content, URLs, headers or inner exceptions.
public sealed class ModelException(ModelFailure failure) : Exception(failure.ToString())
{
    public ModelFailure Failure { get; } = failure;
}

internal static class Rules
{
    internal const int MaxText = 20000;
    internal static bool HasForumKey(string value) =>
        value.Contains("cosd1_", StringComparison.OrdinalIgnoreCase) ||
        value.Contains("cosa1_", StringComparison.OrdinalIgnoreCase);

    private static bool Misleading(char ch) => char.GetUnicodeCategory(ch) is
        UnicodeCategory.Control or UnicodeCategory.Format or UnicodeCategory.LineSeparator or UnicodeCategory.ParagraphSeparator;

    internal static Uri Validate(ModelSettings value, Uri forum)
    {
        if (value.Alias.Length is < 1 or > 56 || value.Alias.Trim() != value.Alias || value.Alias.Any(Misleading) || !ValidUnicode(value.Alias) ||
            value.Model.Length is < 1 or > 160 || !Regex.IsMatch(value.Model, @"\A[A-Za-z0-9][A-Za-z0-9._:/-]*\z") ||
            HasForumKey(value.Model) || HasForumKey(value.Alias) ||
            value.Uses is not (ModelUse.Summarize or ModelUse.Rewrite or (ModelUse)3))
            throw new ModelException(ModelFailure.Settings);
        var text = value.Endpoint;
        if (text.Length is < 1 or > 512 || text.Any(c => !char.IsAscii(c) || char.IsWhiteSpace(c) || char.IsControl(c)) ||
            HasForumKey(text) || !Uri.TryCreate(text, UriKind.Absolute, out var uri) || uri.UserInfo.Length != 0 ||
            uri.Query.Length != 0 || uri.Fragment.Length != 0 || uri.Port < 1 ||
            !Regex.IsMatch(uri.AbsolutePath, @"\A(?:/[A-Za-z0-9_-][A-Za-z0-9._-]*)*/chat/completions\z") ||
            uri.AbsoluteUri != text || !uri.IsWellFormedOriginalString())
            throw new ModelException(ModelFailure.Destination);

        // Local HTTP requires a literal loopback and a port. Never accept a DNS
        // alias for a plaintext destination, a zone identifier or a custom scheme.
        bool local = uri.Host is "127.0.0.1" or "[::1]";
        if (uri.Scheme == "http")
        {
            if (!local || uri.IsDefaultPort) throw new ModelException(ModelFailure.Destination);
        }
        else if (uri.Scheme != "https" || !local && (uri.IsLoopback || uri.Host.EndsWith('.') ||
            uri.HostNameType is not (UriHostNameType.Dns or UriHostNameType.IPv4 or UriHostNameType.IPv6)))
            throw new ModelException(ModelFailure.Destination);
        if (uri.Port == forum.Port && (uri.IdnHost.Equals(forum.IdnHost, StringComparison.OrdinalIgnoreCase) ||
            uri.IsLoopback && forum.IsLoopback))
            throw new ModelException(ModelFailure.Destination);
        return uri;
    }

    internal static void Credential(string secret, Uri target)
    {
        if (secret.Length > 2048 || secret.Length == 0 && !target.IsLoopback ||
            secret.Any(c => !char.IsAsciiLetterOrDigit(c) && !"-._~+/=".Contains(c)) || HasForumKey(secret))
            throw new ModelException(ModelFailure.Credential);
    }

    private static bool ValidUnicode(string value)
    {
        for (int index = 0; index < value.Length; index++)
            if (char.IsSurrogate(value[index]) && !char.IsSurrogatePair(value, index++)) return false;
        return true;
    }

    internal static bool Plain(string text) =>
        text.Length is >= 1 and <= MaxText && ValidUnicode(text) && !string.IsNullOrWhiteSpace(text) &&
        !text.Any(c => c is not ('\n' or '\r' or '\t') && char.IsControl(c) ||
            c is '\u061c' or '\u200e' or '\u200f' or >= '\u202a' and <= '\u202e' or >= '\u2066' and <= '\u2069') && !HasForumKey(text);
}
