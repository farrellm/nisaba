package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/farrellm/nisaba/internal/mode"
	"github.com/farrellm/nisaba/internal/model"
)

// fakeBlockStore serves one document and records the created block's
// attributes; any other method panics.
type fakeBlockStore struct {
	BlockStore

	doc   model.Document
	attrs map[string]string
}

func (f *fakeBlockStore) GetDocument(context.Context, int64) (model.Document, error) {
	return f.doc, nil
}

func (f *fakeBlockStore) CreateBlock(_ context.Context, b model.Block) (model.Block, error) {
	return b, nil
}

func (f *fakeBlockStore) ReplaceBlockAttributes(_ context.Context, _ int64, attrs map[string]string) error {
	f.attrs = attrs
	return nil
}

func (f *fakeBlockStore) GetBlock(context.Context, int64) (model.Block, error) {
	return model.Block{Attributes: f.attrs}, nil
}

func TestCreateBlockClimaxes(t *testing.T) {
	cases := []struct {
		name, body, docValue string
		wantStatus           int
		want                 string
	}{
		{"explicit", `{"mode":"brainstorm","climaxes":3}`, "2", http.StatusCreated, "3"},
		{"from document", `{"mode":"revise-outline"}`, "2", http.StatusCreated, "2"},
		{"default", `{"mode":"brainstorm"}`, "", http.StatusCreated, "1"},
		{"bad document value", `{"mode":"brainstorm"}`, "lots", http.StatusCreated, "1"},
		{"out of range", `{"mode":"brainstorm","climaxes":4}`, "", http.StatusBadRequest, ""},
		{"not applicable", `{"mode":"story","climaxes":1}`, "", http.StatusBadRequest, ""},
		{"mode without count", `{"mode":"story"}`, "2", http.StatusCreated, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			st := &fakeBlockStore{doc: model.Document{
				ID: 5, UserID: 1, Attributes: map[string]string{mode.ClimaxesKey: c.docValue},
			}}
			r := chi.NewRouter()
			r.Post("/documents/{id}/blocks", CreateBlock(st))
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, asUser(httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/documents/5/blocks", strings.NewReader(c.body)), 1))
			if rec.Code != c.wantStatus {
				t.Fatalf("status = %d, want %d: %s", rec.Code, c.wantStatus, rec.Body)
			}
			if got := st.attrs[mode.ClimaxesKey]; got != c.want {
				t.Errorf("climaxes = %q, want %q", got, c.want)
			}
		})
	}
}
