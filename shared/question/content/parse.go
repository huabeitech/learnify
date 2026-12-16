package questioncontent

import "encoding/json"

// Node is the validated display structure of a question document.
type Node struct {
	Type    string
	Text    string
	Attrs   Attributes
	Marks   []Mark
	Content []Node
}

type Mark struct {
	Type  string
	Attrs struct{ Color, Href, Target, Title string }
}

type Attributes struct {
	ID                                                 string
	TextAlign, Align, Type, Latex, Alt, Label, AssetID string
	Level, Start, WidthCh, WidthPct, Colspan, Rowspan  int
	Colwidth, Ratios                                   []int
}

// Parse checks the embedded schema even for documents loaded directly from storage.
func (d Document) Parse() (Node, error) {
	var validated Document
	if err := validated.UnmarshalJSON([]byte(d)); err != nil {
		return Node{}, err
	}
	var value struct{ Doc Node }
	err := json.Unmarshal([]byte(validated), &value)
	return value.Doc, err
}

func (d Document) BlankIDs() []string {
	var root struct{ Doc Node }
	if json.Unmarshal([]byte(d), &root) != nil {
		return nil
	}
	var ids []string
	var walk func(Node)
	walk = func(n Node) {
		if n.Type == "blank" {
			ids = append(ids, n.Attrs.ID)
		}
		for _, child := range n.Content {
			walk(child)
		}
	}
	walk(root.Doc)
	return ids
}

// ImageIDs preserves display order, including repeated illustrations.
func (d Document) ImageIDs() []string {
	if d == "" {
		return nil
	}
	var root struct{ Doc Node }
	if json.Unmarshal([]byte(d), &root) != nil {
		return nil
	}
	var ids []string
	var walk func(Node)
	walk = func(n Node) {
		if (n.Type == "inlineImage" || n.Type == "figure") && n.Attrs.AssetID != "" {
			ids = append(ids, n.Attrs.AssetID)
		}
		for _, child := range n.Content {
			walk(child)
		}
	}
	walk(root.Doc)
	return ids
}
