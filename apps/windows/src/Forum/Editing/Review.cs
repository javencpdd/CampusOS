using CampusOS.Personal;

namespace CampusOS.Client.Forum.Editing;

public sealed record Review(SessionIdentity Author, string Action, string Target, string Before, string After)
{
    public string Destination => $"{Author.Origin.GetLeftPart(UriPartial.Authority)}   ·   账号 {Author.Account:D}" +
        $"   ·   设备 ···{Author.Device.ToString("N")[^6..]}";
}

public delegate Task<bool> Confirm(Review review, CancellationToken token);

public sealed class RevisionConflict(Review comparison, long serverRevision) : Exception("The content changed.")
{
    public Review Comparison { get; } = comparison;
    public long ServerRevision { get; } = serverRevision;
}

public static class ProfileEditor
{
    public static async Task<ResourceVersion?> SaveAsync(ForumSession session, ProfileInfo previous, string name, string bio,
        Confirm confirm, CancellationToken ct)
    {
        if (string.IsNullOrWhiteSpace(name) || !session.Primary.Can(Permissions.ProfileRead) ||
            !session.Primary.Can(Permissions.ProfileWrite)) throw new UnauthorizedAccessException();
        using var stop = CancellationTokenSource.CreateLinkedTokenSource(ct, session.Lifetime);
        var review = new Review(session.Identity, "更新个人资料", $"昵称与简介 · 修订 {previous.Revision}",
            previous.DisplayName + "\n" + previous.Bio, name + "\n" + bio);
        if (!await confirm(review, stop.Token)) return null;
        stop.Token.ThrowIfCancellationRequested();
        return await session.Primary.UseAsync((api, token) => api.EditProfileAsync(new ProfilePatch
        {
            CommandId = Guid.NewGuid(), ExpectedRevision = previous.Revision, DisplayName = name, Bio = bio
        }, token), stop.Token);
    }
}
