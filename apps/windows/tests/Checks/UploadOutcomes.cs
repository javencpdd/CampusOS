using CampusOS.Client.Forum;
using CampusOS.Client.Forum.Editing;
using CampusOS.Client.Vault;
using CampusOS.Personal;

internal static class UploadOutcomes
{
    internal static async Task<int> RunAsync()
    {
        using var area = new TestArea();
        using var timeout = new CancellationTokenSource(TimeSpan.FromSeconds(30));
        var ct = timeout.Token;
        var accounts = new Accounts(PersonalSite.ForLocalTesting, area.Open, () => ProfileStore.Discover(area.Root, area));
        using var session = await SiteSession.Connect(accounts, ct);
        var local = new LocalDrafts(session.Vault);
        var original = DocumentDraft.New("传输演练", "保持同一份原文");
        session.Vault.Save(Slot.DocumentDraft, original.LocalId, original);
        for (int attempt = 1; attempt <= 4; attempt++)
        {
            var draft = local.Document(original.LocalId);
            True(draft with { UploadId = original.UploadId } == original);
            True((draft.UploadId == original.UploadId) == (attempt <= 3));
            int reviews = 0;
            try
            {
                await DocumentEditor.SaveTextAsync(session, draft, (preview, _) =>
                {
                    reviews++;
                    True(preview.After.EndsWith(original.Body, StringComparison.Ordinal));
                    return Task.FromResult(true);
                }, ct);
                throw new InvalidOperationException("Unexpected successful transfer");
            }
            catch (PersonalApiException e) when (e.Status == 503 && attempt != 3)
            {
                True(local.Document(original.LocalId) == draft);
            }
            catch (ReleasedTextUpload failure) when (attempt == 3)
            {
                var next = local.AfterRelease(draft, failure);
                True(next.UploadId != original.UploadId && next.CommandId == original.CommandId);
                Throws<InvalidOperationException>(() => local.AfterRelease(draft, failure));
            }
            True(reviews == 1);
        }
        True((await session.DisconnectAsync(true, ct)).Revoked);
        return 0;
    }
}
