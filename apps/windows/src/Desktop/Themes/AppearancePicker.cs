using System.Windows;
using System.Windows.Controls;
using CampusOS.Client.Forum;
using CampusOS.Client.Vault;

namespace CampusOS.Client.Desktop;

public partial class MainWindow
{
    private readonly AppearancePreference _appearance = new();

    internal void BindAppearance(ProfileStore? profile)
    {
        _appearance.UseProfile(profile);
        // The picker only writes on a real change, never while loading a profile.
        Appearance.SelectedIndex = (int)_appearance.Current;
        RefreshPicker();
    }

    private void SelectAppearance(object sender, SelectionChangedEventArgs args)
    {
        if (Appearance.SelectedIndex < 0 || Appearance.SelectedIndex == (int)_appearance.Current) return;
        _appearance.Select((ColorPreference)Appearance.SelectedIndex);
        RefreshPicker();
    }

    private void RefreshPicker()
    {
        ((App)Application.Current).ApplyColors(_appearance.Current);
        Appearance.ToolTip = _appearance.IsAccount
            ? "外观只保存在本机，按站点和账号区分。"
            : "连接页的外观仅在本次打开期间生效。";
        AppearanceWarning.Visibility = _appearance.StorageError ? Visibility.Visible : Visibility.Collapsed;
    }
}
