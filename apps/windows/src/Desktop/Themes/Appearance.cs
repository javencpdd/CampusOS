using System.ComponentModel;
using System.Security;
using System.Windows;
using System.Windows.Media;
using CampusOS.Client.Forum;
using Microsoft.Win32;

namespace CampusOS.Client.Desktop;

public partial class App
{
    private ColorPreference _mode;
    private ResourceDictionary? _night;
    private bool _refreshPending;

    internal void ApplyColors(ColorPreference mode)
    {
        _mode = mode;
        RefreshColors();
    }

    private void OnWindowsColors(object sender, UserPreferenceChangedEventArgs args) => QueueRefresh();

    private void OnSystemParameters(object? sender, PropertyChangedEventArgs args)
    {
        if (args.PropertyName == nameof(SystemParameters.HighContrast)) QueueRefresh();
    }

    private void QueueRefresh()
    {
        // Windows can send a group of preference notifications on a non-UI thread.
        if (Dispatcher.HasShutdownStarted) return;
        if (!Dispatcher.CheckAccess())
        {
            Dispatcher.InvokeAsync(QueueRefresh);
            return;
        }
        if (_refreshPending) return;
        _refreshPending = true;
        Dispatcher.InvokeAsync(() =>
        {
            _refreshPending = false;
            RefreshColors();
        });
    }

    private static bool SystemIsDark()
    {
        // Read only the Windows color preference. A missing setting falls
        // back to light, including on profiles with restricted registry access.
        try
        {
            using var settings = Registry.CurrentUser.OpenSubKey(
                @"Software\Microsoft\Windows\CurrentVersion\Themes\Personalize");
            return (settings?.GetValue("AppsUseLightTheme") ?? settings?.GetValue("SystemUsesLightTheme")) is 0;
        }
        catch (Exception e) when (e is IOException or SecurityException or UnauthorizedAccessException) { return false; }
    }

    private void RefreshColors()
    {
        bool contrast = SystemParameters.HighContrast;
        bool dark = _mode == ColorPreference.Dark || _mode == ColorPreference.System && SystemIsDark();
        // The .NET 10 WPF API is experimental in code. Keep it here so native
        // controls, popup menus, selection and the window frame match the view.
#pragma warning disable WPF0001
        ThemeMode = contrast ? ThemeMode.System : dark ? ThemeMode.Dark : ThemeMode.Light;
#pragma warning restore WPF0001
        if (dark && !contrast)
            _night ??= new ResourceDictionary { Source = new Uri("/CampusOS.Desktop;component/Themes/Dark.xaml", UriKind.Relative) };
        var accessible = new Dictionary<string, Brush>
        {
            ["Page"] = SystemColors.WindowBrush, ["Panel"] = SystemColors.WindowBrush,
            ["Ink"] = SystemColors.WindowTextBrush, ["Muted"] = SystemColors.WindowTextBrush,
            ["Stroke"] = SystemColors.WindowTextBrush, ["Brand"] = SystemColors.HighlightBrush,
            ["OnBrand"] = SystemColors.HighlightTextBrush, ["Link"] = SystemColors.HotTrackBrush,
            ["Hint"] = SystemColors.WindowBrush, ["Alert"] = SystemColors.WindowTextBrush
        };
        foreach (var (key, value) in accessible)
        {
            if (contrast) Resources[key] = value;
            else if (dark) Resources[key] = _night![key];
            else Resources.Remove(key); // The merged Light dictionary remains the default.
        }
        Resources["AppearanceTitle"] = contrast ? "外观 · 高对比度优先" : "外观";
    }
}
