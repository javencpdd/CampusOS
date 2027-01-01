using CampusOS.Client.Broker;
using CampusOS.Client.Forum;
using CampusOS.Client.Protocol;
using CampusOS.Client.Vault;
using CampusOS.Personal;

internal static class TagDigestChecks
{
    internal static async Task<int> RunAsync(string file)
    {
        using var area = new TestArea();
        using var limit = new CancellationTokenSource(TimeSpan.FromSeconds(35));
        var accounts = new Accounts(PersonalSite.ForLocalTesting, area.Open, () => ProfileStore.Discover(area.Root, area));
        Throws<InvalidDataException>(() => new FixedTagDigest([1, 2, 3]));
        int runs = 0;
        await PluginFlow.Verify(accounts, file, host => host.UseTestWorker(async (module, input, request, ct) =>
        {
            using var guest = new FixedTagDigest(module.Span);
            runs++;
            for (int count = 0; count <= Limits.Calls; count++)
            {
                ct.ThrowIfCancellationRequested();
                var next = await request(guest.Step(input), ct);
                if (next == null) return new WorkerMetrics(count, 0);
                input = next;
            }
            throw new InvalidDataException("Example exceeded its action budget");
        }), limit.Token);
        True(runs == 3); // Installation trial, declined save, approved save.
        return 0;
    }
}
