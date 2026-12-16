package training

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/base64"
	"fmt"
	"image/png"
	"slices"
	"strings"

	"github.com/signintech/gopdf"

	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/renders"
	questioncontent "learnify/shared/question/content"
	qkind "learnify/shared/question/enums"
)

// The static regular face is derived from Google Fonts' ofl/notosanssc source.
//
//go:embed fonts/NotoSansSC-Regular.ttf
var paperFont []byte

func RenderPaperPDF(paper dto.Material, includeAnswers bool) ([]byte, error) {
	return RenderPaperPDFContext(context.Background(), paper, includeAnswers)
}

// Only resolve images on the authorized paper. The answer page is opt-in.
func RenderPaperPDFContext(
	ctx context.Context,
	paper dto.Material,
	includeAnswers bool,
) ([]byte, error) {
	const (
		font        = "NotoSansSC"
		margin      = 54.0
		bottom      = 64.0
		stemInset   = 33.0
		optionInset = 44.0
	)
	page := gopdf.PageSizeA4
	var pdf gopdf.GoPdf
	pdf.Start(gopdf.Config{PageSize: *page})
	if err := pdf.AddTTFFontData(font, paperFont); err != nil {
		return nil, err
	}

	var y float64
	addPage := func() {
		pdf.AddPage()
		y = margin
	}
	addPage()

	type figure struct {
		holder        gopdf.ImageHolder
		width, height float64
	}
	type paragraph struct {
		images                  []figure
		lines                   []string
		inset, size, lineHeight float64
		centered                bool
	}
	wrap := func(value string, inset, size, lineHeight float64) (paragraph, error) {
		if err := pdf.SetFont(font, "", size); err != nil {
			return paragraph{}, err
		}
		value = strings.NewReplacer("\r\n", "\n", "\r", "\n", "\t", "    ").Replace(value)
		p := paragraph{inset: inset, size: size, lineHeight: lineHeight}
		if value == "" {
			p.lines = []string{""}
			return p, nil
		}
		lines, err := pdf.SplitText(value, page.W-2*margin-inset)
		p.lines = lines
		return p, err
	}
	figures := map[string]figure{}
	addImages := func(p *paragraph, doc questioncontent.Document) (float64, error) {
		var height float64
		for _, id := range doc.ImageIDs() {
			f, ok := figures[id]
			if !ok {
				refs, e := renders.PublishedImages(ctx, []string{id})
				if e != nil {
					return 0, e
				}
				if refs[id] == "" {
					continue
				}
				data, e := base64.StdEncoding.DecodeString(
					strings.TrimPrefix(refs[id], "data:image/png;base64,"),
				)
				if e != nil {
					return 0, e
				}
				dimensions, e := png.DecodeConfig(bytes.NewReader(data))
				if e != nil {
					return 0, e
				}
				f.holder, e = gopdf.ImageHolderByBytes(data)
				if e != nil {
					return 0, e
				}
				scale := min(
					0.45,
					(page.W-2*margin-optionInset)/float64(dimensions.Width),
					360/float64(dimensions.Height),
				)
				f.width = float64(dimensions.Width) * scale
				f.height = float64(dimensions.Height) * scale
				figures[id] = f
			}
			p.images = append(p.images, f)
			height += f.height + 6
		}
		return height, nil
	}
	write := func(p paragraph) error {
		if err := pdf.SetFont(font, "", p.size); err != nil {
			return err
		}
		for _, line := range p.lines {
			if y+p.lineHeight > page.H-bottom {
				addPage()
			}
			if line != "" {
				pdf.SetXY(margin+p.inset, y)
				rect := &gopdf.Rect{W: page.W - 2*margin - p.inset, H: p.lineHeight}
				if p.centered {
					if err := pdf.CellWithOption(rect, line, gopdf.CellOption{Align: gopdf.Center | gopdf.Middle}); err != nil {
						return err
					}
				} else if err := pdf.Cell(rect, line); err != nil {
					return err
				}
			}
			y += p.lineHeight
		}
		for _, f := range p.images {
			if y+f.height > page.H-bottom {
				addPage()
			}
			if e := pdf.ImageByHolder(f.holder, margin+p.inset, y, &gopdf.Rect{W: f.width, H: f.height}); e != nil {
				return e
			}
			y += f.height + 6
		}
		return nil
	}

	title, err := wrap(paper.Name, 0, 23, 33)
	if err != nil {
		return nil, err
	}
	title.centered = true
	if err := write(title); err != nil {
		return nil, err
	}
	total := 0
	for _, item := range paper.Items {
		total += item.Points
	}
	summary, err := wrap(fmt.Sprintf("共 %d 题        满分 %d 分", len(paper.Items), total), 0, 11, 20)
	if err != nil {
		return nil, err
	}
	summary.centered = true
	if err := write(summary); err != nil {
		return nil, err
	}
	y += 12
	for i, label := range []string{"姓名", "得分"} {
		x := page.W/2 - 110 + float64(i)*120
		pdf.SetXY(x, y)
		if err := pdf.Cell(&gopdf.Rect{H: 18}, label); err != nil {
			return nil, err
		}
		pdf.SetLineWidth(0.6)
		pdf.Line(x+27, y+15, x+98, y+15)
	}
	y += 32
	pdf.SetLineWidth(1.1)
	pdf.Line(margin, y, page.W-margin, y)
	y += 17

	for index, item := range paper.Items {
		kind := qkind.GetQuestionKindLabel(item.Kind)
		if kind != "" {
			kind += "，"
		}
		marks := fmt.Sprintf("（%s%d 分）", kind, item.Points)
		if len(item.Options) > 0 {
			marks += " （　　）"
		}
		stem, err := wrap(strings.TrimRight(item.Title.Text(), " \r\n\t"), stemInset, 12, 21)
		if err != nil {
			return nil, err
		}
		last := len(stem.lines) - 1
		withMarks := strings.TrimSpace(stem.lines[last] + " " + marks)
		width, err := pdf.MeasureTextWidth(withMarks)
		if err != nil {
			return nil, err
		}
		if width <= page.W-2*margin-stemInset {
			stem.lines[last] = withMarks
		} else {
			stem.lines = append(stem.lines, marks)
		}
		imageHeight, err := addImages(&stem, item.Title)
		if err != nil {
			return nil, err
		}
		question := []paragraph{stem}
		height := float64(len(stem.lines))*stem.lineHeight + imageHeight
		for i, option := range item.Options {
			p, err := wrap(
				fmt.Sprintf("%c. %s", 'A'+rune(i), option.Content.Text()),
				optionInset,
				11,
				18,
			)
			if err != nil {
				return nil, err
			}
			imageHeight, err = addImages(&p, option.Content)
			if err != nil {
				return nil, err
			}
			height += float64(len(p.lines))*p.lineHeight + imageHeight
			question = append(question, p)
		}
		if item.Kind == qkind.QuestionKindEssay {
			space := paragraph{lines: make([]string, 4), size: 12, lineHeight: 21}
			height += float64(len(space.lines)) * space.lineHeight
			question = append(question, space)
		}
		// Keep a question together when it fits on a page. Longer questions can span pages.
		if y+min(height, page.H-margin-bottom) > page.H-bottom {
			addPage()
		}
		if err := pdf.SetFont(font, "", stem.size); err != nil {
			return nil, err
		}
		pdf.SetXY(margin, y)
		if err := pdf.Cell(&gopdf.Rect{H: stem.lineHeight}, fmt.Sprintf("%d.", index+1)); err != nil {
			return nil, err
		}
		for _, p := range question {
			if err := write(p); err != nil {
				return nil, err
			}
		}
		y += 12
	}

	if includeAnswers {
		addPage()
		heading, err := wrap("参考答案", 0, 20, 32)
		if err != nil {
			return nil, err
		}
		heading.centered = true
		if err := write(heading); err != nil {
			return nil, err
		}
		y += 12
		for i, item := range paper.Items {
			var answers []string
			if item.Kind == qkind.QuestionKindEssay {
				reference := item.AnswerKey.Reference.Text()
				if reference == "" {
					reference = "未提供参考答案"
				}
				answers = append(answers, reference)
			}
			for i, id := range item.BlankIDs {
				setting := item.AnswerKey.Blanks[id]
				if setting.Answer == "" {
					setting.Answer = "未提供"
				}
				accepted := append([]string{setting.Answer}, setting.Alternatives...)
				answers = append(
					answers,
					fmt.Sprintf("第 %d 空：%s", i+1, strings.Join(accepted, " / ")),
				)
			}
			for j, option := range item.Options {
				if slices.Contains(item.AnswerKey.OptionIDs, option.ID) {
					label := string('A' + rune(j))
					if item.Kind == qkind.QuestionKindTrueFalse {
						label += "（" + option.Content.Text() + "）"
					}
					answers = append(answers, label)
				}
			}
			if len(answers) == 0 {
				answers = append(answers, "未提供标准答案")
			}
			answer, err := wrap(fmt.Sprintf("%d. %s", i+1, strings.Join(answers, "、")), 0, 12, 21)
			if err != nil {
				return nil, err
			}
			if _, err = addImages(&answer, item.AnswerKey.Reference); err != nil {
				return nil, err
			}
			if err := write(answer); err != nil {
				return nil, err
			}
		}
	}

	if err := pdf.SetFont(font, "", 9); err != nil {
		return nil, err
	}
	pageCount := pdf.GetNumberOfPages()
	for i := 1; i <= pageCount; i++ {
		if err := pdf.SetPage(i); err != nil {
			return nil, err
		}
		pdf.SetLineWidth(0.5)
		pdf.Line(margin, page.H-46, page.W-margin, page.H-46)
		pdf.SetXY(margin, page.H-38)
		if err := pdf.CellWithOption(&gopdf.Rect{W: page.W - 2*margin, H: 16},
			fmt.Sprintf("第 %d 页 / 共 %d 页", i, pageCount),
			gopdf.CellOption{Align: gopdf.Center | gopdf.Middle}); err != nil {
			return nil, err
		}
	}

	var result bytes.Buffer
	if _, err := pdf.WriteTo(&result); err != nil {
		return nil, err
	}
	return result.Bytes(), nil
}
