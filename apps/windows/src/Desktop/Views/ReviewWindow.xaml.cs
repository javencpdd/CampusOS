using System.Windows;
using CampusOS.Client.Forum.Editing;

namespace CampusOS.Client.Desktop.Views;

public partial class ReviewWindow : Window
{
    internal ReviewWindow(Window owner, Review review, bool conflict, string approve = "确认提交")
        : this(owner, conflict ? "站点版本已变化，未提交本地修改" : review.Action,
            review.Destination, review.Target, review.Before, review.After,
            "站点当前版本", conflict ? "保留的本地草稿" : "本次提交内容", conflict ? "另存为新草稿" : approve) { }

    internal ReviewWindow(Window owner, string title, string destination, string target, string before, string after,
        string previousLabel, string currentLabel, string approve, bool editable = false)
    {
        InitializeComponent();
        Owner = owner;
        Title = TitleLine.Text = title;
        Destination.Text = destination;
        Target.Text = target;
        After.Text = after;
        Before.Text = before;
        if (string.IsNullOrEmpty(before))
        {
            PreviousColumn.Width = new GridLength(0);
            PreviousPane.Visibility = Visibility.Collapsed;
        }
        BeforeLabel.Text = previousLabel;
        AfterLabel.Text = currentLabel;
        Accept.Content = approve;
        if (editable)
        {
            After.IsReadOnly = false;
            After.AcceptsReturn = true;
            After.MaxLength = 20000;
        }
        Loaded += (_, _) => Decline.Focus();
    }

    internal string EditedText => After.Text;

    private void Confirm(object sender, RoutedEventArgs e) => DialogResult = true;

    internal bool Present(CancellationToken token)
    {
        token.ThrowIfCancellationRequested();
        using var cancel = token.Register(() => Dispatcher.BeginInvoke(new Action(() =>
        {
            if (IsVisible) Close();
        })));
        bool ok = ShowDialog() == true;
        token.ThrowIfCancellationRequested();
        return ok;
    }
}
