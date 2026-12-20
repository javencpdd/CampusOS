package threadfeature

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/campusos/CampusOS/internal/modules/core/community/domain"
	identityport "github.com/campusos/CampusOS/internal/modules/core/identity/port"
	"github.com/campusos/CampusOS/pkg/apperror"
	"github.com/gin-gonic/gin"
)

func TestCreateRejectsMissingIdentityAndForgedDTOBeforeCallingTheOwner(t *testing.T) {
	gin.SetMode(gin.TestMode)
	type request struct {
		Title string `json:"title"`
	}
	for _, mode := range []string{"missing-identity", "forged-owner", "valid"} {
		t.Run(mode, func(t *testing.T) {
			proofCalls, ownerCalls := 0, 0
			r := gin.New()
			r.POST("/create", func(c *gin.Context) {
				if mode != "missing-identity" {
					c.Set("user_id", "1001")
					c.Set("username", "handle")
					c.Set("nickname", "Current Display")
				}
				Create(c, func(*gin.Context) identityport.SessionPrincipalResolver {
					proofCalls++
					return nil
				}, func(ctx context.Context, name string, req request, proof identityport.SessionPrincipalResolver) (request, error) {
					ownerCalls++
					if name != "Current Display" || req.Title != "owned input" {
						t.Fatal("request/display data changed")
					}
					return req, nil
				}, func(*gin.Context, error) { t.Fatal("unexpected service error") })
			})
			body := `{"title":"owned input"}`
			if mode == "forged-owner" {
				body = `{"title":"owned input","created_by":"1002"}`
			}
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, "/create?owner_id=1002", strings.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			r.ServeHTTP(rec, req)
			want := map[string]int{"missing-identity": 401, "forged-owner": 400, "valid": 201}[mode]
			if rec.Code != want || (ownerCalls == 1) != (mode == "valid") || proofCalls != ownerCalls {
				t.Fatalf("untrusted input reached the owner: status=%d owner=%d proof=%d", rec.Code, ownerCalls, proofCalls)
			}
		})
	}
}

func TestListPublicKeepsFiltersAndRejectsUnboundedPagination(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, query := range []string{"?page=2&page_size=2&category_id=%201%20&keyword=%20word%20&tag=%20tag%20", "?page_size=101"} {
		r := gin.New()
		called := false
		r.GET("/list", func(c *gin.Context) {
			ListPublic(c, func(ctx context.Context, filter domain.ThreadListFilter) ([]string, int64, error) {
				called = true
				if filter.Page != 2 || filter.PageSize != 2 || filter.CategoryID != "1" || filter.Keyword != "word" || filter.Tag != "tag" {
					t.Fatal("list filters changed", filter)
				}
				return []string{"owned-row"}, 5, nil
			}, func(*gin.Context, error) { t.Fatal("unexpected service error") })
		})
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/list"+query, nil))
		if query == "?page_size=101" {
			if rec.Code != 400 || called {
				t.Fatal("invalid pagination reached list")
			}
		} else if rec.Code != 200 || !called || !strings.Contains(rec.Body.String(), `"total_pages":3`) {
			t.Fatal("list response changed", rec.Body.String())
		}
	}
}

func TestWriteErrorPreservesOwningTranslatorAndConflictPrecedence(t *testing.T) {
	gin.SetMode(gin.TestMode)
	denied := errors.New("owned domain denial")
	for _, descriptor := range []apperror.Descriptor{apperror.MutualAidForbidden, apperror.SecondhandForbidden} {
		translator := apperror.MustTranslator("owned.threadfeature", apperror.InternalError, apperror.Rule{Target: denied, Descriptor: descriptor})
		rec := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(rec)
		WriteError(c, denied, translator)
		var body struct {
			Code int `json:"code"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || body.Code != descriptor.LegacyCode || rec.Code != descriptor.HTTPStatus {
			t.Fatal("module-specific translation changed", rec.Code, rec.Body.String(), err)
		}
	}
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	WriteError(c, errors.Join(identityport.ErrPolicyFactsChanged, denied), nil)
	if rec.Code != 409 {
		t.Fatal("current-fact conflict was hidden by a domain error", rec.Code)
	}
	rec = httptest.NewRecorder()
	c, _ = gin.CreateTestContext(rec)
	WriteError(c, errors.New("database private-path sentinel"), nil)
	if rec.Code != 500 || strings.Contains(rec.Body.String(), "private-path") {
		t.Fatal("unexpected error leaked internal details", rec.Body.String())
	}
}
