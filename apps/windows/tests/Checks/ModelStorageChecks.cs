using CampusOS.Client.Models;
using CampusOS.Client.Vault;

internal static partial class ModelChecks
{
    private static async Task CheckStorage(TestArea area, PersonalModels models, ProfileStore vault,
        Connection selected, ModelProbe provider)
    {
        var broken = Guid.NewGuid();
        vault.Save(Slot.ModelSettings, broken, new { unknown = true });
        var mismatched = Guid.NewGuid();
        vault.Save(Slot.ModelSettings, mismatched, selected);
        True(models.List(out int skipped).Single() == selected && skipped == 2);
        True(vault.List(Slot.ModelSettings).Count == 3);
        // The healthy connection still works, without borrowing another
        // record's key. Broken entries do not open an extra capacity slot.
        await RoundTrip(models, provider, selected, Key, ModelUse.Summarize);
        var newSettings = selected.Settings with { Alias = "备用连接" };
        var fallback = (await models.ConfigureAsync(null, newSettings, "", Accept, default))!;
        True(models.List(out skipped).Length == 2 && skipped == 2);
        models.Remove(fallback);

        foreach (var slot in new[] { Slot.ModelSecret, Slot.ModelSettings })
        {
            area.FailNextWrite = slot;
            await ThrowsAsync<IOException>(() => models.ConfigureAsync(selected, newSettings, "new-test-key", Accept, default));
            True(vault.List(Slot.ModelSecret).Single() == selected.Revision);
            True(models.List(out skipped).Single() == selected && skipped == 2);
            True(!provider.Pending);
        }
        await RoundTrip(models, provider, selected, Key, ModelUse.Rewrite);

        var extra = new List<Connection>();
        for (int n = 0; n < 9; n++)
        {
            var next = newSettings with { Alias = $"备用 {n}" };
            extra.Add((await models.ConfigureAsync(null, next, "", Accept, default))!);
        }
        await Reject(ModelFailure.Settings, () => models.ConfigureAsync(null, newSettings, "", Accept, default));
        True(models.List(out skipped).Length == 10 && skipped == 2);
        foreach (var item in extra) models.Remove(item);
        vault.Erase(Slot.ModelSettings, broken);
        vault.Erase(Slot.ModelSettings, mismatched);
        True(models.List(out skipped).Single() == selected && skipped == 0);
        True(!provider.Pending);
    }
}
