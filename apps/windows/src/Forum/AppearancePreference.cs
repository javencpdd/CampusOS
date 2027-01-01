using CampusOS.Client.Vault;

namespace CampusOS.Client.Forum;

// Stored locally per site and member. The locked window never reads or writes
// a profile and retains only its own in-memory choice.
public enum ColorPreference { System, Light, Dark }

public sealed class AppearancePreference
{
    private sealed record Saved(ColorPreference Mode);
    private ColorPreference _locked;
    private ProfileStore? _profile;
    public ColorPreference Current { get; private set; }
    public bool IsAccount => _profile != null;
    public bool StorageError { get; private set; }

    public void UseProfile(ProfileStore? profile)
    {
        _profile = profile;
        StorageError = false;
        Current = profile == null ? _locked : ColorPreference.System;
        if (profile == null) return;
        try
        {
            var saved = profile.Load<Saved>(Slot.Preferences, profile.Profile.Member);
            if (saved == null) return;
            if (!Enum.IsDefined(saved.Mode)) throw new InvalidDataException();
            Current = saved.Mode;
        }
        catch (Exception e) when (Unavailable(e)) { StorageError = true; }
    }

    public void Select(ColorPreference mode)
    {
        if (!Enum.IsDefined(mode)) throw new ArgumentOutOfRangeException(nameof(mode));
        Current = mode;
        StorageError = false;
        if (_profile == null)
        {
            _locked = mode;
            return;
        }
        try { _profile.Save(Slot.Preferences, _profile.Profile.Member, new Saved(mode)); }
        catch (Exception e) when (Unavailable(e)) { StorageError = true; }
    }

    private static bool Unavailable(Exception e) =>
        AccountStorage.Unreadable(e) || e is IOException or UnauthorizedAccessException or System.Security.SecurityException;
}
