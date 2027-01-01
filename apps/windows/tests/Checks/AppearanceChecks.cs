using CampusOS.Client.Forum;
using CampusOS.Client.Vault;

internal static class AppearanceChecks
{
    internal static void Verify()
    {
        using var area = new TestArea();
        var member = Guid.NewGuid();
        var host = new Uri("https://campus.invalid");
        var site = Guid.NewGuid();
        var first = area.Open(new ProfileId(host, site, member));
        var second = area.Open(new ProfileId(host, site, Guid.NewGuid()));
        var other = area.Open(new ProfileId(new Uri("https://other.invalid"), site, member));
        var state = new AppearancePreference();
        True(state.Current == ColorPreference.System && !state.IsAccount);
        state.Select(ColorPreference.Dark);
        state.UseProfile(first);
        True(state.Current == ColorPreference.System && state.IsAccount && !state.StorageError);
        True(first.List(Slot.Preferences).Count == 0);
        state.Select(ColorPreference.Light);
        state.UseProfile(second);
        True(state.Current == ColorPreference.System);
        state.Select(ColorPreference.Dark);
        state.UseProfile(other);
        True(state.Current == ColorPreference.System);
        state.UseProfile(null);
        True(state.Current == ColorPreference.Dark && !state.IsAccount);
        state.UseProfile(area.Open(first.Profile));
        True(state.Current == ColorPreference.Light);
        area.FailNextWrite = Slot.Preferences;
        state.Select(ColorPreference.System);
        True(state.Current == ColorPreference.System && state.StorageError);
        state.UseProfile(first);
        True(state.Current == ColorPreference.Light && !state.StorageError);
        Throws<ArgumentOutOfRangeException>(() => state.Select((ColorPreference)19));
        True(state.Current == ColorPreference.Light);
        first.Save(Slot.Preferences, member, new { Mode = -2 });
        state.UseProfile(first);
        True(state.Current == ColorPreference.System && state.StorageError);
        state.Select(ColorPreference.Dark);
        True(!state.StorageError);
        var restarted = new AppearancePreference();
        restarted.UseProfile(first);
        True(restarted.Current == ColorPreference.Dark);
        restarted.Select(ColorPreference.System);
        restarted.UseProfile(second);
        True(restarted.Current == ColorPreference.Dark && !restarted.StorageError);
        restarted.UseProfile(first);
        True(restarted.Current == ColorPreference.System);
        restarted.UseProfile(null);
        True(restarted.Current == ColorPreference.System && !restarted.StorageError);
    }
}
