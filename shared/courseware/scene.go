package courseware

import (
	"bytes"
	"errors"
	"fmt"
	"image/jpeg"
	"regexp"
	"slices"
)

const Version = 4
const MaxScenes = 20
const MaxImageBytes = 112 << 10
const MaxAssetBytes = 640 << 10

var Themes = []string{"ocean", "jade", "sunset", "iris", "ink", "sand", "rose", "night"}
var identifier = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_-]{0,39}$`)

type Scene struct {
	ID     string  `json:"id"`
	Title  string  `json:"title"`
	Goal   string  `json:"goal"`
	Blocks []Block `json:"blocks"`
	Visual *Visual `json:"visual,omitempty"`
}

type Marker struct {
	X      int    `json:"x"`
	Y      int    `json:"y"`
	Label  string `json:"label"`
	Detail string `json:"detail"`
}

// A visual belongs to a scene. Source identifies an uploaded figure; otherwise
// Description is a brief for the illustration service.
type Visual struct {
	Markers     []Marker `json:"markers,omitempty"`
	Source      string   `json:"source,omitempty"`
	Description string   `json:"description"`
	Image       []byte   `json:"image,omitempty"`
}

func (c Content) Validate() error {
	if c.Version != Version || !slices.Contains(Themes, c.Theme) || !has(c.Title, 100) ||
		!fits(c.Subtitle, 300) ||
		c.Minutes < 1 ||
		c.Minutes > 120 ||
		c.Passing < 1 ||
		c.Passing > 100 ||
		len(c.Scenes) < 1 ||
		len(c.Scenes) > MaxScenes {
		return errors.New("请检查课程名称、目标、主题、时长和场景数量")
	}
	seen := map[string]bool{}
	size := 0
	for i, s := range c.Scenes {
		if seen[s.ID] {
			return errors.New("场景编号重复")
		}
		seen[s.ID] = true
		if err := s.Validate(); err != nil {
			return fmt.Errorf("场景 %d：%w", i+1, err)
		}
		if s.Visual != nil {
			size += len(s.Visual.Image)
		}
	}
	if size > MaxAssetBytes {
		return errors.New("课件图片总大小超限")
	}
	return nil
}

func (s Scene) ValidHeader() bool {
	return identifier.MatchString(s.ID) && has(s.Title, 80) && has(s.Goal, 240)
}

func (s Scene) Validate() error {
	if !s.ValidHeader() ||
		len(s.Blocks) < 1 ||
		len(s.Blocks) > 8 {
		return errors.New("需要场景编号、标题、目标与 1 至 8 个内容块")
	}
	if v := s.Visual; v != nil {
		if !has(v.Description, 300) || !fits(v.Source, 80) {
			return errors.New("请检查图片说明")
		}
		if len(v.Markers) > 6 || len(v.Markers) > 0 && v.Source == "" {
			return errors.New("仅原图可标注，最多六处")
		}
		for _, m := range v.Markers {
			if m.X < 0 || m.X > 100 || m.Y < 0 || m.Y > 100 || !has(m.Label, 60) ||
				!has(m.Detail, 240) {
				return errors.New("图片标注需要有效的百分比位置、名称及说明")
			}
		}
		if len(v.Image) > 0 {
			info, err := jpeg.DecodeConfig(bytes.NewReader(v.Image))
			if err != nil || len(v.Image) > MaxImageBytes || info.Width > 1280 ||
				info.Height > 1280 {
				return errors.New("图片无效或过大")
			}
		}
	}
	seen := map[string]bool{}
	for i, b := range s.Blocks {
		if seen[b.ID] || !identifier.MatchString(b.ID) {
			return errors.New("内容块编号无效或重复")
		}
		seen[b.ID] = true
		if err := b.Validate(); err != nil {
			return fmt.Errorf("内容块 %d：%w", i+1, err)
		}
	}
	return nil
}

// Steps uses stable control IDs, independent of the shuffled presentation order.
func (c Content) Steps() []string {
	var steps []string
	for _, s := range c.Scenes {
		for _, b := range s.Blocks {
			for _, action := range b.actions() {
				steps = append(steps, b.ID+"."+action)
			}
		}
		steps = append(steps, "next")
	}
	return steps
}

func (s Scene) HasExercise() bool {
	return slices.ContainsFunc(s.Blocks, func(b Block) bool {
		return b.Choice != nil || b.Range != nil || b.Order != nil || b.Match != nil
	})
}
