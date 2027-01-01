using System.IO;
using System.Windows;
using System.Windows.Controls;
using CampusOS.Client.Desktop;
using CampusOS.Client.Desktop.Views;
using CampusOS.Client.Forum;
using CampusOS.Client.Forum.Editing;
using CampusOS.Client.Vault;
using CampusOS.Personal;

internal static partial class Program
{
    private static void CheckDraftCopies(MainWindow window, string directory)
    {
        var temp = Directory.CreateTempSubdirectory("campusos-draft-");
        try
        {
            var identity = new SessionIdentity(new Uri("https://campus.invalid"), Guid.NewGuid(),
                Guid.NewGuid(), Guid.NewGuid());
            var offline = new SavedAccount("测试账号", identity, Guid.NewGuid());
            var vault = new ProfileStore(temp.FullName, new ProfileId(identity.Origin, identity.Site, identity.Account),
                new UserProtection());
            void SaveCopy(WritingPage editor, string label)
            {
                if (!window.ShowPage(editor) || editor.Submit.Visibility != Visibility.Collapsed)
                    throw new InvalidOperationException();
                editor.Body.Text = "只写入新草稿";
                editor.Copy.RaiseEvent(new RoutedEventArgs(Button.ClickEvent));
                if (window.Workspace.Content is not WritingPage copy || copy == editor ||
                    copy.Body.Text != editor.Body.Text) throw new InvalidOperationException();
                Capture(window, directory, label);
                copy.Body.Text = "继续编辑副本";
                window.Locked();
            }

            var board = new Board { Id = Guid.NewGuid(), Name = "校园生活" };
            var post = PostDraft.New(board).Revise("读书分享", "阅读", "原始帖子", "members");
            vault.Save(Slot.PostDraft, post.LocalId, post);
            SaveCopy(new WritingPage(vault, post, [board], offline.Display), "copy-post");
            var postId = vault.List(Slot.PostDraft).Single(id => id != post.LocalId);
            var fork = vault.Load<PostDraft>(Slot.PostDraft, postId);
            if (vault.Load<PostDraft>(Slot.PostDraft, post.LocalId) != post ||
                fork is not { Body: "继续编辑副本", Visibility: "owner", PostId: null } ||
                fork.CommandId == post.CommandId) throw new InvalidOperationException();

            var document = DocumentDraft.New("个人笔记", "原始文档");
            vault.Save(Slot.DocumentDraft, document.LocalId, document);
            SaveCopy(new WritingPage(vault, document, offline.Display), "copy-document");
            var docId = vault.List(Slot.DocumentDraft).Single(id => id != document.LocalId);
            var doc = vault.Load<DocumentDraft>(Slot.DocumentDraft, docId);
            if (vault.Load<DocumentDraft>(Slot.DocumentDraft, document.LocalId) != document ||
                doc is not { Body: "继续编辑副本", DocumentId: null } || doc.UploadId == document.UploadId ||
                doc.CommandId == document.CommandId) throw new InvalidOperationException();
        }
        finally
        {
            window.Locked();
            temp.Delete(recursive: true);
        }
    }
}
