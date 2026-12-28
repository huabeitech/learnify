package services

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"learnify/server/internal/pkg/dto"
	"learnify/shared/agentapi"
	kind "learnify/shared/question/enums"
	gen "learnify/shared/questiongen"
)

func sampleItem() gen.Item {
	return gen.Item{
		Kind:        kind.QuestionKindSingleChoice,
		Stem:        "一加一",
		Options:     []string{"一", "二"},
		Correct:     []int{2},
		Explanation: "两个一合成二",
		Points:      5,
	}
}

func TestStudioEvidenceAndLimits(t *testing.T) {
	in := studioInput{
		GenerateQuestionsRequest: dto.GenerateQuestionsRequest{
			Counts: map[kind.QuestionKind]int{kind.QuestionKindSingleChoice: 1},
			Total:  5,
		},
		Sources: []studioSource{{Attachment: 1}},
	}
	item := sampleItem()
	item.Source, item.Quote = 1, "两个一合成二"
	c := agentapi.ProjectCandidate{
		Output: json.RawMessage(`{"mode":"replace","reply":"完成"}`),
		Files:  map[string]string{changesFile: jsonText(item)},
	}
	if _, err := in.evaluate(c, true); err == nil {
		t.Fatal("accepted a quote without a source snapshot")
	}
	c.Sources = []agentapi.SourceBlock{
		{MaterialKey: "1", Page: 1, Text: "第一章"},
		{MaterialKey: "1", Page: 2, Text: "两个一\n合成二"},
	}
	out, err := in.evaluate(c, false)
	if err != nil || out.Items[0].Page != 2 || out.Items[0].Excluded {
		t.Fatalf("valid quote rejected: %+v %v", out, err)
	}
	item.Page = 1
	c.Files[changesFile] = jsonText(item)
	if _, err = in.evaluate(c, false); err == nil {
		t.Fatal("no diagnostic for wrong page")
	}
	out, err = in.evaluate(c, true)
	if err != nil || !out.Items[0].Excluded || out.Items[0].Quote != "" {
		t.Fatal("unverified quote adopted")
	}
	c.Sources[0].Text = ""
	out, err = in.evaluate(c, false)
	if err != nil || !out.Items[0].Excluded || out.Items[0].Issue != visualEvidence {
		t.Fatal("image-only page needs teacher review")
	}
	c.Sources[0].Text = strings.Repeat("字", maxStudioText+1)
	if _, err = in.evaluate(c, true); err == nil {
		t.Fatal("snapshot over budget")
	}
	c.Sources[0].Text = item.Quote
	in.Total = 10
	if _, err = in.evaluate(c, false); err == nil || !strings.Contains(err.Error(), "实际 5 分") {
		t.Fatal(err)
	}
	in.Counts[kind.QuestionKindSingleChoice] = 2
	out, err = in.evaluate(c, true)
	if err != nil || !strings.Contains(out.Reply, "实际 1 道") {
		t.Fatal(out.Reply, err)
	}
}

func TestStudioEditScope(t *testing.T) {
	a, b := sampleItem(), sampleItem()
	a.Key, a.Manual = "a", true
	b.Key, b.Stem, b.Excluded = "b", "二加零", true
	in := studioInput{
		studioDraft: studioDraft{
			Items: []gen.Item{a, b},
			Edits: map[string]dto.Question{"a": studioQuestion(a), "b": studioQuestion(b)},
		},
		GenerateQuestionsRequest: dto.GenerateQuestionsRequest{Focus: b.Key},
	}
	c := agentapi.ProjectCandidate{
		Output: json.RawMessage(`{"mode":"edit","reply":"完成"}`),
		Files:  map[string]string{},
	}
	for _, line := range []string{jsonText(a), jsonText(sampleItem()), jsonText(b) + "\n" + jsonText(b)} {
		c.Files[changesFile] = line
		if _, err := in.evaluate(c, true); err == nil {
			t.Fatal("accepted an out-of-scope change")
		}
	}
	b.Excluded, b.Points = false, 10
	c.Files[changesFile] = jsonText(b)
	out, err := in.evaluate(c, false)
	if err != nil || !reflect.DeepEqual(out.Items[0], a) || !out.Items[1].Excluded ||
		len(
			out.Edits,
		) != 1 || out.Edits["a"].Stem != in.Edits["a"].Stem || out.Items[1].Points != 10 {
		t.Fatal("incorrect merge", out, err)
	}
	for _, mode := range []studioMode{rewrite, extend, discuss} {
		c.Output = json.RawMessage(jsonText(studioReply{Mode: mode, Reply: "完成"}))
		if _, err = in.evaluate(c, true); err == nil {
			t.Fatal("accepted draft changes in mode", mode)
		}
	}
	c.Files[changesFile] = ""
	if out, err = in.evaluate(c, false); err != nil || len(out.Items) > 0 {
		t.Fatal("discussion modified paper")
	}
}
