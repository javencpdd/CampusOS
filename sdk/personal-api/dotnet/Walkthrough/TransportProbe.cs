using CampusOS.Personal;

internal static class TransportProbe
{
    internal static async Task Check(PersonalSite site, string key)
    {
        foreach (var uri in new[] { "http://localhost/", "https://name:pass@site.invalid", "https://site.invalid/api",
            "https://site.invalid/?token=x", "https://site.invalid/#other" })
            Reject(() => new PersonalSite(new Uri(uri)));
        Reject(() => PersonalSite.ForLocalTesting(new Uri("http://site.invalid")));
        Reject(() => site.Access(key));
        var mockToken = "cosa1_" + key[6..];
        Reject(() => site.Device(mockToken));
        using var api = site.Access(mockToken);
        await Failure(302, "redirect_refused", () => api.SearchAsync(keyword: "redirect"));
        var busy = await Failure(429, "busy", () => api.SearchAsync(keyword: "throttle"));
        Require(busy.RetryAfter == TimeSpan.FromSeconds(12) && busy.RequestId is not null);
        await Failure(403, "unexpected_response", () => api.SearchAsync(keyword: "untrusted"));
        await Failure(0, "invalid_response", () => api.SearchAsync(keyword: "large"));
        await Failure(0, "invalid_response", () => api.SearchAsync(keyword: "invalid"));
        await Failure(0, "unsupported_version", () => api.SessionAsync());
        using var destination = new MemoryStream();
        await Failure(0, "invalid_response", () => api.DownloadFileAsync(Guid.NewGuid(), 1, destination));
        await Failure(0, "transfer_failed", () => api.DownloadFileAsync(Guid.NewGuid(), 2, destination));
        Require(destination.Length < 200);
        try { await api.TagsAsync(cancellationToken: new CancellationToken(true)); }
        catch (OperationCanceledException) { return; }
        throw new InvalidDataException();
    }

    private static void Reject(Func<IDisposable> create)
    {
        try { using var unexpected = create(); }
        catch (ArgumentException) { return; }
        throw new InvalidDataException();
    }

    private static void Require(bool ok)
    {
        if (!ok) throw new InvalidDataException();
    }

    private static async Task<PersonalApiException> Failure(int status, string code, Func<Task> action)
    {
        try { await action(); }
        catch (PersonalApiException e)
        {
            Require(e.Status == status && e.Code == code && !e.ToString().Contains("confidential", StringComparison.Ordinal));
            return e;
        }
        throw new InvalidDataException();
    }
}
