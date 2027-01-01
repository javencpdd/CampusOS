package http_test

import (
	"bytes"
	"fmt"
	"testing"

	"github.com/google/uuid"

	files "github.com/campusos/CampusOS/internal/domains/assets/api"
	docs "github.com/campusos/CampusOS/internal/domains/documents/api"
	"github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/platform/config"
)

const (
	personalFiles   = personalBase + "/me/files"
	personalDocs    = personalBase + "/me/documents"
	personalUploads = personalBase + "/me/uploads"
)

func fileGrant() api.Authorization {
	auth := access(api.FilesList, api.FilesWrite, api.FilesDownload)
	auth.Resources.Files.All = true
	auth.Resources.Documents.All = true
	auth.Resources.CreateDocuments = true
	auth.Resources.CreateFiles = true
	return auth
}
func personalContent(base string, id uuid.UUID, rev int64) string {
	return fmt.Sprintf("%s/%s/content?revision=%d", base, id, rev)
}
func personalFileInput(purpose string, id uuid.UUID, data []byte) files.PersonalReserve {
	f := fileInput("notes.txt", data)
	out := files.PersonalReserve{CommandID: f.CommandID, Name: f.Name, Size: f.Size, SHA256: f.SHA256, Purpose: purpose}
	if id != uuid.Nil {
		out.DocumentID = id.String()
	}
	return out
}
func (c personalClient) reserve(t *testing.T, in files.PersonalReserve) files.Version {
	t.Helper()
	return personalResponse[files.Version](t, c, "POST", personalUploads, in, 201)
}
func (c personalClient) uploadFile(t *testing.T, in files.PersonalReserve, data []byte) files.Version {
	t.Helper()
	ref := c.reserve(t, in)
	if c.reserve(t, in) != ref {
		t.Fatal("duplicate reservation")
	}
	path := personalUploads + "/" + ref.ID.String() + "/content"
	file := personalResponse[files.Version](t, c, "PUT", path, data, 200)
	if file.ID != ref.ID || file.Revision <= ref.Revision || personalResponse[files.Version](t, c, "PUT", path, data, 200) != file {
		t.Fatal("incorrect upload replay")
	}
	return file
}

func TestPersonalFileAndDocumentScopes(t *testing.T) {
	t.Parallel()
	s := startConfigured(t, pause)
	configurePersonal(t, s.owner(t), true, func(b *api.PersonalBudget) { b.Writes = 120 })
	b := s.signedIn(t, s.data.Reader)
	other := s.signedIn(t, s.data.Author)
	initial := []byte("我的初稿\n")
	edited := []byte("我的第二稿\n🙂")
	original := b.saveFile(t, "draft.txt", initial)
	alternate := b.saveFile(t, "other.txt", []byte("别的文件内容"))
	foreign := other.saveFile(t, "notes.txt", []byte("他人的资料"))
	doc := response[docs.Reference](t, b, "POST", docsPath, newDoc(original), 201)
	dst := response[docs.Reference](t, b, "POST", docsPath, newDoc(alternate), 201)
	path := personalDocs + "/" + doc.ID.String()
	filePathV1 := personalContent(personalFiles, original.ID, original.Revision)
	docPathV1 := personalContent(personalDocs, doc.ID, 1)
	_, device := personalDevice(t, b, s.data.Reader, fileGrant())
	_, theirDevice := personalDevice(t, other, s.data.Author, fileGrant())
	_, their := theirDevice.exchange(t, fileGrant())
	their.request(t, "GET", path, nil, 404)
	their.request(t, "GET", filePathV1, nil, 404)
	their.request(t, "POST", personalUploads, personalFileInput(files.DocumentVersion, doc.ID, edited), 404)
	rawScope := access(api.FilesList, api.FilesDownload)
	rawScope.Resources.Files.IDs = []uuid.UUID{original.ID}
	_, raw := device.exchange(t, rawScope)
	fileList := personalResponse[files.FilePage](t, raw, "GET", personalFiles, nil, 200)
	if len(fileList.Items) != 1 || fileList.Items[0].ID != original.ID {
		t.Fatal("incorrect file visibility")
	}
	if !bytes.Equal(raw.request(t, "GET", filePathV1, nil, 200), initial) {
		t.Fatal("original bytes changed")
	}
	raw.request(t, "GET", personalFiles+"/"+alternate.ID.String(), nil, 404)
	raw.request(t, "GET", personalContent(personalFiles, original.ID, 99), nil, 409)
	raw.request(t, "GET", docPathV1, nil, 404)
	raw.request(t, "GET", path, nil, 404)
	raw.request(t, "POST", personalDocs, newDoc(original), 403)
	docScope := access(api.FilesList, api.FilesDownload, api.FilesWrite)
	docScope.Resources.Documents.IDs = []uuid.UUID{doc.ID}
	_, scoped := device.exchange(t, docScope)
	_, neighbor := device.exchange(t, docScope)
	if !bytes.Equal(scoped.request(t, "GET", docPathV1, nil, 200), initial) {
		t.Fatal("bad document content")
	}
	scoped.request(t, "GET", docPathV1+"&version=1", nil, 400)
	scoped.request(t, "GET", filePathV1, nil, 404)
	if list := personalResponse[files.FilePage](t, scoped, "GET", personalFiles, nil, 200); list.Items == nil || len(list.Items) != 0 {
		t.Fatal("raw files disclosed")
	}
	if list := personalResponse[docs.Page](t, scoped, "GET", personalDocs, nil, 200); len(list.Items) != 1 || list.Items[0].ID != doc.ID {
		t.Fatal("documents not narrowed")
	}
	detail := scoped.request(t, "GET", path, nil, 200)
	if bytes.Contains(detail, []byte(original.ID.String())) || bytes.Contains(detail, []byte("objectId")) {
		t.Fatal("raw file ID leaked")
	}
	scoped.request(t, "POST", personalUploads, personalFileInput(files.Standalone, uuid.Nil, edited), 403)
	scoped.request(t, "POST", personalUploads, personalFileInput(files.DocumentVersion, dst.ID, edited), 404)
	scoped.request(t, "POST", path+"/versions", docs.Replace{Change: changeDoc(1), File: alternate}, 404)
	scoped.request(t, "POST", path+"/versions", docs.Replace{Change: changeDoc(1), File: foreign}, 404)
	upload := personalFileInput(files.DocumentVersion, doc.ID, edited)
	version := scoped.uploadFile(t, upload, edited)
	scoped.request(t, "GET", personalFiles+"/"+version.ID.String(), nil, 404)
	neighbor.request(t, "PUT", personalUploads+"/"+version.ID.String()+"/content", edited, 404)
	neighbor.request(t, "POST", path+"/versions", docs.Replace{Change: changeDoc(1), File: version}, 404)
	in := docs.Replace{Change: changeDoc(1), File: version}
	next := personalResponse[docs.Reference](t, scoped, "POST", path+"/versions", in, 200)
	if next.Revision != 2 || next != personalResponse[docs.Reference](t, scoped, "POST", path+"/versions", in, 200) {
		t.Fatal("version replay")
	}
	scoped.request(t, "GET", docPathV1, nil, 409)
	if !bytes.Equal(scoped.request(t, "GET", personalContent(personalDocs, doc.ID, 2), nil, 200), edited) {
		t.Fatal("document bytes changed")
	}
	if !bytes.Equal(raw.request(t, "GET", filePathV1, nil, 200), initial) {
		t.Fatal("original changed after replace")
	}
	if prior, _ := b.request(t, "GET", docsPath+"/"+doc.ID.String()+"/original?revision=2&version=1", nil, 200); !bytes.Equal(prior, initial) {
		t.Fatal("web history changed")
	}
	scoped.request(t, "PATCH", path, docs.Rename{Change: changeDoc(1), Title: "过期修改"}, 409)
	scoped.request(t, "PATCH", path, docs.Rename{Change: changeDoc(2), Title: "第二稿"}, 200)
	summary := personalResponse[docs.Summary](t, scoped, "GET", path, nil, 200)
	if summary.Revision != 3 || summary.Title != "第二稿" || summary.Current.Number != 2 {
		t.Fatal("rename changed current version")
	}
	b.request(t, "PUT", docsPath+"/"+doc.ID.String()+"/trash", docs.Trash{Change: changeDoc(3), Trashed: true}, 200)
	scoped.request(t, "GET", path, nil, 404)
	scoped.request(t, "GET", personalContent(personalDocs, doc.ID, 4), nil, 404)
	scoped.request(t, "POST", personalUploads, personalFileInput(files.DocumentVersion, doc.ID, edited), 404)
}

func TestPersonalUploadPurposes(t *testing.T) {
	t.Parallel()
	s := startConfigured(t, func(c *config.Config) { pause(c); c.AssetQuota = 96 })
	configurePersonal(t, s.owner(t), true, func(b *api.PersonalBudget) { b.Writes = 120 })
	b := s.signedIn(t, s.data.Reader)
	_, d := personalDevice(t, b, s.data.Reader, fileGrant())
	limited := access(api.FilesWrite, api.FilesList, api.FilesDownload)
	limited.Resources.CreateDocuments = true
	limited.Resources.CreateFiles = true
	_, c := d.exchange(t, limited)
	_, other := d.exchange(t, limited)
	sample := []byte("初稿")
	makeFile := func(purpose string, target uuid.UUID) files.Version {
		return c.uploadFile(t, personalFileInput(purpose, target, sample), sample)
	}
	raw := makeFile(files.Standalone, uuid.Nil)
	c.request(t, "GET", personalContent(personalFiles, raw.ID, raw.Revision), nil, 200)
	other.request(t, "GET", personalContent(personalFiles, raw.ID, raw.Revision), nil, 404)
	c.request(t, "POST", personalDocs, newDoc(raw), 404)
	file := makeFile(files.NewDocument, uuid.Nil)
	created := personalResponse[docs.Reference](t, c, "POST", personalDocs, newDoc(file), 201)
	c.request(t, "POST", personalDocs, newDoc(file), 409)
	other.request(t, "POST", personalDocs, newDoc(file), 404)
	path := personalDocs + "/" + created.ID.String()
	c.request(t, "GET", path, nil, 200)
	other.request(t, "GET", path, nil, 404)
	c.request(t, "GET", personalContent(personalDocs, created.ID, 1), nil, 200)
	second := personalResponse[docs.Reference](t, c, "POST", personalDocs, newDoc(makeFile(files.NewDocument, uuid.Nil)), 201)
	appendFile := makeFile(files.DocumentVersion, created.ID)
	c.request(t, "POST", personalDocs+"/"+second.ID.String()+"/versions", docs.Replace{Change: changeDoc(1), File: appendFile}, 404)
	c.request(t, "POST", path+"/versions", docs.Replace{Change: changeDoc(1), File: appendFile}, 200)
	readScope := limited
	readScope.Resources.Files.IDs = []uuid.UUID{raw.ID}
	_, reuse := d.exchange(t, readScope)
	reuse.request(t, "POST", personalDocs, newDoc(raw), 201)
	withoutRead := readScope
	withoutRead.Scopes = []string{api.FilesWrite}
	_, blind := d.exchange(t, withoutRead)
	blind.request(t, "POST", personalDocs, newDoc(raw), 404)
	blind.request(t, "GET", personalContent(personalFiles, raw.ID, raw.Revision), nil, 403)
	res := c.reserve(t, personalFileInput(files.Standalone, uuid.Nil, sample))
	url := personalUploads + "/" + res.ID.String()
	other.request(t, "DELETE", url, nil, 404)
	c.request(t, "DELETE", url, nil, 204)
	c.request(t, "DELETE", url, nil, 204)
	c.request(t, "PUT", url+"/content", sample, 409)
	oversized := personalFileInput(files.Standalone, uuid.Nil, make([]byte, 97))
	c.request(t, "POST", personalUploads, oversized, 409)
	oversized.Size = files.MaxSize + 1
	c.request(t, "POST", personalUploads, oversized, 413)
	bad := personalFileInput(files.Standalone, uuid.Nil, sample)
	bad.SHA256 = ""
	c.request(t, "POST", personalUploads, bad, 400)
	bad = personalFileInput(files.DocumentVersion, uuid.Nil, sample)
	c.request(t, "POST", personalUploads, bad, 400)
	wrong := c.reserve(t, personalFileInput(files.Standalone, uuid.Nil, sample))
	c.request(t, "PUT", personalUploads+"/"+wrong.ID.String()+"/content", bytes.Repeat([]byte("a"), len(sample)), 400)
	b.usage(t, 0, 4*int64(len(sample)))
}
