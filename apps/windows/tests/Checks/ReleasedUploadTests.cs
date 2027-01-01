using System.Security.Cryptography;
using System.Text;
using CampusOS.Client.Forum;
using CampusOS.Client.Forum.Editing;
using CampusOS.Personal;
using CampusOS.Client.Vault;

internal static partial class ForumTests
{
    private static async Task<DocumentDraft> WithReleasedReservation(ForumSession session, DocumentDraft draft)
    {
        session.Vault.Save(Slot.DocumentDraft, draft.LocalId, draft);
        True(await CancelReservation(session, draft) != Guid.Empty);
        try { await DocumentEditor.SaveTextAsync(session, draft, Approve, default); }
        catch (ReleasedTextUpload released)
        {
            True(released.InnerException is PersonalApiException { Status: 409 });
            var next = released.Renew(draft);
            True(next.UploadId != Guid.Empty && next.UploadId != draft.UploadId &&
                next with { UploadId = draft.UploadId } == draft);
            Throws<InvalidOperationException>(() => released.Renew(next));
            True(new LocalDrafts(session.Vault).AfterRelease(draft, released) == next);
            var loaded = new LocalDrafts(session.Vault).Document(draft.LocalId);
            True(loaded == next);
            bool asked = false;
            var declined = await DocumentEditor.SaveTextAsync(session, loaded, (review, _) =>
            {
                asked = true;
                True(review.After.EndsWith(draft.Body, StringComparison.Ordinal));
                return Task.FromResult(false);
            }, default);
            True(asked && declined == null);
            return loaded;
        }
        throw new InvalidOperationException("A released reservation was accepted or retried automatically.");
    }

    private static async Task<Guid> CancelReservation(ForumSession session, DocumentDraft draft)
    {
        var bytes = Encoding.UTF8.GetBytes(draft.Body);
        return await session.Primary.UseAsync(async (api, token) =>
        {
            var request = new UploadRequest
            {
                Name = draft.Name, CommandId = draft.UploadId, Size = bytes.Length,
                Sha256 = Convert.ToHexStringLower(SHA256.HashData(bytes)),
                DocumentId = draft.DocumentId?.ToString("D"),
                Purpose = draft.DocumentId.HasValue ? "version" : "new-document"
            };
            var slot = await api.ReserveUploadAsync(request, token);
            await api.CancelUploadAsync(slot.Id, token);
            // The server correctly replays the original reservation result.
            var replay = await api.ReserveUploadAsync(request, token);
            True(replay.Id == slot.Id);
            return slot.Id;
        }, default);
    }
}
