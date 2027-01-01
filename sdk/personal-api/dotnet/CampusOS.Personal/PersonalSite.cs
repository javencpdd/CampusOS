using System.Net;

namespace CampusOS.Personal;

/// <summary>One isolated HTTP connection pool per trusted forum origin.</summary>
public sealed class PersonalSite : IDisposable
{
    private readonly HttpClient _http;
    public Uri Origin { get; }
    public Uri AccountSecurity => new(Origin, "/account/devices");
    public PersonalSite(Uri origin) : this(origin, false) { }

    /// <summary>Only for disposable test servers on a literal loopback IP.</summary>
    public static PersonalSite ForLocalTesting(Uri origin) => new(origin, true);

    private PersonalSite(Uri origin, bool local)
    {
        if (!origin.IsAbsoluteUri || origin.UserInfo.Length > 0 || origin.Fragment.Length > 0 ||
            origin.Query.Length > 0 || origin.AbsolutePath != "/" || origin.Host.Length == 0 ||
            origin.OriginalString.Any(c => char.IsWhiteSpace(c) || char.IsControl(c) || c is '\\' or '@') ||
            (local ? origin.Scheme != Uri.UriSchemeHttp || !IPAddress.TryParse(origin.IdnHost, out var ip) ||
                     !IPAddress.IsLoopback(ip) : origin.Scheme != Uri.UriSchemeHttps))
            throw new ArgumentException("Enter a trusted forum origin without a path or credentials.", nameof(origin));
        Origin = new Uri(origin.GetLeftPart(UriPartial.Authority));
        _http = new HttpClient(new SocketsHttpHandler
        {
            AllowAutoRedirect = false,
            UseCookies = false,
            UseProxy = !local,
            Credentials = null,
            AutomaticDecompression = DecompressionMethods.None,
            ActivityHeadersPropagator = null,
            MaxConnectionsPerServer = 8,
            MaxResponseHeadersLength = 32,
            ConnectTimeout = TimeSpan.FromSeconds(8),
            PooledConnectionLifetime = TimeSpan.FromMinutes(5)
        })
        {
            BaseAddress = new Uri(Origin, "/api/personal/v1/"),
            Timeout = Timeout.InfiniteTimeSpan
        };
    }

    public DeviceClient Device(string key) => new(new Wire(_http, key, "cosd1_"));
    public AccessClient Access(string token) => new(new Wire(_http, token, "cosa1_"));
    public void Dispose() => _http.Dispose();
}

public sealed partial class DeviceClient : IDisposable
{
    private readonly Wire _wire;
    internal DeviceClient(Wire wire) => _wire = wire;
    public void Dispose() => _wire.Dispose();
}

public sealed partial class AccessClient : IDisposable
{
    private readonly Wire _wire;
    internal AccessClient(Wire wire) => _wire = wire;
    public void Dispose() => _wire.Dispose();
}

// Never include a response body, request target, query or header in exceptions.
public sealed class PersonalApiException : Exception
{
    public int Status { get; }
    public string Code { get; }
    public Guid? RequestId { get; }
    public TimeSpan? RetryAfter { get; }
    internal PersonalApiException(int status, string code, Guid? requestId = null, TimeSpan? retryAfter = null)
        : base($"CampusOS personal API ({status}, {code})")
    {
        Status = status;
        Code = code;
        RequestId = requestId;
        RetryAfter = retryAfter;
    }
}
