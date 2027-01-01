using System.IO;
using System.Text.Json;
using System.Windows;
using System.Windows.Media;
using System.Windows.Threading;
using CampusOS.Client.Desktop;
using CampusOS.Client.Forum;
using CampusOS.Client.Vault;

internal static partial class Program
{
    private static void CheckColors(MainWindow window, ColorPreference mode)
    {
        window.Appearance.SelectedIndex = (int)mode;
        window.Dispatcher.Invoke(() => { }, DispatcherPriority.ApplicationIdle);
        if (window.Appearance.SelectedIndex != (int)mode || window.AppearanceWarning.IsVisible)
            throw new InvalidOperationException("Appearance selection failed.");
        if (mode == ColorPreference.System) return;
        var palette = new ResourceDictionary
        {
            Source = new Uri($"/CampusOS.Desktop;component/Themes/{mode}.xaml", UriKind.Relative)
        };
        void Match(Brush actual, string name, Color accessible)
        {
            var expected = SystemParameters.HighContrast ? accessible : ((SolidColorBrush)palette[name]).Color;
            if (actual is not SolidColorBrush color || color.Color != expected)
                throw new InvalidOperationException($"Unexpected {mode} {name} color.");
        }
        Match(window.Background, "Page", SystemColors.WindowColor);
        Match(window.AccountButton.Background, "Panel", SystemColors.WindowColor);
        Match(window.AccountButton.Foreground, "Ink", SystemColors.WindowTextColor);
        Match(window.SiteLabel.Foreground, "Muted", SystemColors.WindowTextColor);
    }

    private static void CheckAppearance(MainWindow window, string directory, string run)
    {
        var temp = Directory.CreateTempSubdirectory("campusos-appearance-");
        try
        {
            var origin = new Uri("https://campus.invalid");
            var site = Guid.NewGuid();
            ProfileStore Profile() => new(temp.FullName, new ProfileId(origin, site, Guid.NewGuid()), new UserProtection());
            var first = Profile();
            var second = Profile();
            CheckColors(window, ColorPreference.Dark);
            window.BindAppearance(first);
            if (window.Appearance.SelectedIndex != 0) throw new InvalidOperationException();
            CheckColors(window, ColorPreference.Light);
            window.BindAppearance(second);
            if (window.Appearance.SelectedIndex != 0) throw new InvalidOperationException();
            CheckColors(window, ColorPreference.Dark);
            window.BindAppearance(first);
            if (window.Appearance.SelectedIndex != 1) throw new InvalidOperationException();
            CheckColors(window, ColorPreference.Light);
            window.Locked();
            if (window.Appearance.SelectedIndex != 2) throw new InvalidOperationException();
            CheckColors(window, ColorPreference.Dark);
            CheckColors(window, ColorPreference.System);
            File.WriteAllText(Path.Combine(directory, "appearance.json"), JsonSerializer.Serialize(new
            {
                run, highContrast = SystemParameters.HighContrast, light = true, dark = true, system = true,
                separateProfiles = true, lockedRestored = true
            }));
        }
        finally { temp.Delete(true); }
    }
}
