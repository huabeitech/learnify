package renders

import (
	"context"
	"encoding/json"
	jsonv2 "encoding/json/v2"

	"learnify/server/internal/pkg/questioncontent/view"
	questioncontent "learnify/shared/question/content"
)

// QuestionView renders question documents in a permission-filtered response.
// Persistence, frozen exam snapshots and authoring use the original document format.
func QuestionView(ctx context.Context, data any) (json.RawMessage, error) {
	return renderQuestions(ctx, data, imageSet{}.resolve)
}

func QuestionViewWithImages(
	ctx context.Context,
	data any,
	images map[string]string,
) (json.RawMessage, error) {
	// Never fall back from a scoped draft to arbitrary permanent assets.
	return renderQuestions(ctx, data, func(_ context.Context, ref string) (string, error) {
		return images[ref], nil
	})
}

func renderQuestions(
	ctx context.Context,
	data any,
	resolve func(context.Context, string) (string, error),
) (json.RawMessage, error) {
	marshalDocument := jsonv2.MarshalFunc(func(doc questioncontent.Document) ([]byte, error) {
		if doc == "" {
			return json.Marshal("")
		}
		body, err := view.Render(ctx, doc, view.Options{ResolveAssetURL: resolve})
		if err != nil {
			return nil, err
		}
		return json.Marshal(body)
	})
	return jsonv2.Marshal(data, json.DefaultOptionsV1(), jsonv2.WithMarshalers(marshalDocument))
}
