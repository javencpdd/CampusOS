package http_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/publishing/api"
)

func TestArticlesEditAndReportOrder(t *testing.T) {
	t.Parallel()
	s := startConfigured(t, pause)
	author := s.signedIn(t, s.data.Author)
	reader := s.signedIn(t, s.data.Reader)
	f := author.saveFile(t, "讲义.txt", []byte("content"))
	for _, order := range []string{"report", "edit"} {
		t.Run(order+"-first", func(t *testing.T) {
			input := s.article(f)
			v := response[api.Version](t, author, "POST", articles, input, 201)
			complaint := s.report()
			complaint.ID = v.ID
			edit := api.Revise{CommandID: uuid.New(), ExpectedRevision: 1, Manuscript: input.Manuscript}
			edit.Title = "更改后的标题"
			edit.Files = []api.Selection{}
			ctx := t.Context()
			doEdit := func() <-chan int { return sendCommand(t, author, "PUT", articlePath(v.ID), edit, nil) }
			doReport := func() <-chan int { return sendCommand(t, reader, "POST", "/api/reports", complaint, nil) }
			first, second, want := doEdit, doReport, 200
			if order == "report" {
				first, second, want = doReport, doEdit, 201
			}
			if x, y := s.orderedThreadCommands(t, v.ID, first, second); x != want || y != 409 {
				t.Fatalf("first=%d second=%d", x, y)
			}
			var rev, cases int
			if err := s.pool.QueryRow(ctx, `SELECT t.revision,(SELECT count(*) FROM moderation.cases c WHERE c.target_id=t.id)
   FROM community.threads t WHERE t.id=$1`, v.ID).Scan(&rev, &cases); err != nil {
				t.Fatal(err)
			}
			if order == "report" && (rev != 1 || cases != 1) || order == "edit" && (rev != 2 || cases != 0) {
				t.Fatal(rev, cases)
			}
		})
	}
}
