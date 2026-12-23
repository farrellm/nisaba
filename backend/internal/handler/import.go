package handler

import (
	"context"
	"maps"

	"github.com/farrellm/nisaba/internal/llm"
	"github.com/farrellm/nisaba/internal/mode"
	"github.com/farrellm/nisaba/internal/model"
)

// ImportStore is the consumer-side view of the data layer a legacy import
// writes through.
type ImportStore interface {
	documentGetter
	CreateDocument(ctx context.Context, doc model.Document) (model.Document, error)
	ReplaceDocumentAttributes(ctx context.Context, documentID int64, attrs map[string]string) error
	SetDocumentLabels(ctx context.Context, userID, documentID int64, names []string) error
	CreateBlock(ctx context.Context, b model.Block) (model.Block, error)
	ReplaceBlockAttributes(ctx context.Context, blockID int64, attrs map[string]string) error
	CreateResponse(ctx context.Context, resp model.Response) (model.Response, error)
}

// fallbackMode is the registry mode assigned to a legacy block whose mode name is
// neither in the current registry nor in legacyModeMap. It's a safe catch-all: the
// block keeps its attributes and responses and stays runnable/editable.
const fallbackMode = "generic"

// legacyModeMap translates block mode names from the legacy apps (Anansi/Charlotte)
// onto the current fixed mode registry where the names have diverged but a clear
// analog exists. Names that already match the registry aren't listed — resolveLegacyMode
// checks the registry first. Anything neither in the registry nor here falls back to
// `generic` (see resolveLegacyMode). Charlotte's vocabulary is larger and messier than
// Anansi's, so most of these entries come from Charlotte data.
var legacyModeMap = map[string]legacyMode{
	// stories / continuations
	"story-full":     {name: "story"},
	"story-opus":     {name: "story"},
	"story-start":    {name: "story"},
	"story-next":     {name: "story-sequel"},
	"continue-opus":  {name: "story-sequel"},
	"contiunue-opus": {name: "story-sequel"}, // legacy typo, seen in the data
	"rewrite":        {name: "story-revise"},
	"editor-agent":   {name: "story-edit"},
	// brainstorming
	"brainstorm-1":            {"brainstorm", "1"},
	"brainstorm-2":            {"brainstorm", "2"},
	"brainstorm-story":        {"brainstorm", "1"},
	"brainstorm-c":            {"brainstorm-creative", "2"},
	"brainstorm-creative-2":   {"brainstorm-creative", "2"},
	"brainstorm-thinking":     {"brainstorm-tools", "1"},
	"brainstorm-thinking-1":   {"brainstorm-tools", "1"},
	"brainstorm-thinking-2":   {"brainstorm-tools", "2"},
	"brainstorm-c-thinking-1": {"brainstorm-tools", "1"},
	"brainstorm-tools-1":      {"brainstorm-tools", "1"},
	"brainstorm-tools-2":      {"brainstorm-tools", "2"},
	"brainstorm-tools-3":      {"brainstorm-tools", "3"},
	// outlines
	"revise-outline-1":          {"revise-outline", "1"},
	"revise-outline-2":          {"revise-outline", "2"},
	"revise-outline-3":          {"revise-outline", "3"},
	"revise-outline-1-thinking": {"revise-outline", "1"},
	"revise-outline-2-thinking": {"revise-outline", "2"},
	// authors
	"authors-thinking": {name: "authors"},
}

// legacyMode is a registry mode name plus, for modes that take one, the climax
// count the legacy name implied.
type legacyMode struct {
	name     string
	climaxes string // "" when the mode has no climax count
}

// resolveLegacyMode maps a legacy block mode name onto a current registry mode.
// It prefers the name itself when the registry already has it (with a single
// climax, where the mode takes a count), then a legacyModeMap translation (when
// the target is a real registry mode), and otherwise falls back to `generic` —
// so every legacy block imports as a usable mode.
func resolveLegacyMode(name string) legacyMode {
	if m, ok := mode.Get(name); ok {
		if m.MaxClimaxes > 0 {
			return legacyMode{name, "1"}
		}
		return legacyMode{name: name}
	}
	if mapped, ok := legacyModeMap[name]; ok {
		if _, ok := mode.Get(mapped.name); ok {
			return mapped
		}
	}
	return legacyMode{name: fallbackMode}
}

// importLegacyDocument recreates a legacy (Anansi/Charlotte) document aggregate as a
// brand-new document owned by userID, and returns the fully-populated new document.
// Each block's mode is resolved onto the current registry (with a `generic` fallback).
// The write is not a single transaction (the store methods each own theirs).
func importLegacyDocument(ctx context.Context, st ImportStore, userID int64, src model.Document) (model.Document, error) {
	doc, err := st.CreateDocument(ctx, model.Document{
		UserID:        userID,
		Title:         src.Title,
		URL:           src.URL,
		SelectedModel: llm.DefaultModel,
	})
	if err != nil {
		return model.Document{}, err
	}

	if len(src.Attributes) > 0 {
		if err := st.ReplaceDocumentAttributes(ctx, doc.ID, src.Attributes); err != nil {
			return model.Document{}, err
		}
	}

	if len(src.Labels) > 0 {
		if err := st.SetDocumentLabels(ctx, userID, doc.ID, src.Labels); err != nil {
			return model.Document{}, err
		}
	}

	for i, b := range src.Blocks {
		resolved := resolveLegacyMode(b.Mode)
		block, err := st.CreateBlock(ctx, model.Block{
			DocumentID: doc.ID,
			Mode:       resolved.name,
			Position:   i,
		})
		if err != nil {
			return model.Document{}, err
		}
		attrs := make(map[string]string, len(b.Attributes)+1)
		maps.Copy(attrs, b.Attributes)
		if resolved.climaxes != "" {
			attrs[mode.ClimaxesKey] = resolved.climaxes
		}
		if len(attrs) > 0 {
			if err := st.ReplaceBlockAttributes(ctx, block.ID, attrs); err != nil {
				return model.Document{}, err
			}
		}
		for j, resp := range b.Responses {
			if _, err := st.CreateResponse(ctx, model.Response{
				BlockID:  block.ID,
				Value:    resp.Value,
				Model:    resp.Model,
				Position: j,
			}); err != nil {
				return model.Document{}, err
			}
		}
	}

	return st.GetDocument(ctx, doc.ID)
}
