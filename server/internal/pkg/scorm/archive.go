// Package scorm reads the default organization of a SCORM package.
package scorm

import (
	"archive/zip"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/url"
	"path"
	"strings"
)

type Item struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Entry string `json:"entry"`
}
type Manifest struct {
	Title   string   `json:"title"`
	Version string   `json:"version"`
	Items   []Item   `json:"items"`
	Files   []string `json:"files"`
	Size    int64    `json:"size"`
}
type node struct {
	ID       string `xml:"identifier,attr"`
	Ref      string `xml:"identifierref,attr"`
	Title    string `xml:"title"`
	Params   string `xml:"parameters,attr"`
	Children []node `xml:"item"`
}
type resource struct {
	ID     string `xml:"identifier,attr"`
	Href   string `xml:"href,attr"`
	Base   string `xml:"base,attr"`
	Kind   string `xml:"scormtype,attr"`
	Kind04 string `xml:"scormType,attr"`
}
type manifestXML struct {
	XMLName xml.Name `xml:"manifest"`
	Base    string   `xml:"base,attr"`
	Version string   `xml:"metadata>schemaversion"`
	Orgs    struct {
		Default string `xml:"default,attr"`
		List    []node `xml:"organization"`
	} `xml:"organizations"`
	Resources struct {
		Base string     `xml:"base,attr"`
		List []resource `xml:"resource"`
	} `xml:"resources"`
}

func ValidPath(p string) bool {
	return fs.ValidPath(p) && p != "." && !strings.ContainsAny(p, "\\:\x00\r\n") && len(p) <= 1024
}
func Parse(z *zip.Reader, count int, total, maxFile int64) (Manifest, error) {
	var m Manifest
	files := map[string]*zip.File{}
	if len(z.File) > count {
		return m, errors.New("课件文件数量超过限制")
	}
	for _, f := range z.File {
		if f.FileInfo().IsDir() {
			if !ValidPath(strings.TrimSuffix(f.Name, "/")) {
				return m, errors.New("课件包含非法目录")
			}
			continue
		}
		if !f.Mode().IsRegular() || !ValidPath(f.Name) || files[f.Name] != nil || f.Flags&1 != 0 {
			return m, errors.New("课件包含重复、加密或非法文件")
		}
		if f.UncompressedSize64 > uint64(maxFile) || f.UncompressedSize64 > uint64(total-m.Size) {
			return m, errors.New("课件解压后超过大小限制")
		}
		m.Size += int64(f.UncompressedSize64)
		files[f.Name] = f
		m.Files = append(m.Files, f.Name)
	}
	f := files["imsmanifest.xml"]
	if f == nil || f.UncompressedSize64 > 4<<20 {
		return m, errors.New("ZIP 根目录缺少有效的 imsmanifest.xml")
	}
	r, err := f.Open()
	if err != nil {
		return m, err
	}
	defer r.Close()
	b, err := io.ReadAll(io.LimitReader(r, 4<<20+1))
	if err != nil {
		return m, err
	}
	err = m.parseXML(b, files)
	return m, err
}
func (m *Manifest) parseXML(b []byte, files map[string]*zip.File) error {
	var doc manifestXML
	d := xml.NewDecoder(strings.NewReader(string(b)))
	depth := 0
	for {
		tok, e := d.Token()
		if e == io.EOF {
			break
		}
		if e != nil {
			return errors.New("课件清单格式错误")
		}
		switch t := tok.(type) {
		case xml.StartElement:
			depth++
			if depth > 64 {
				return errors.New("课件目录层级过深")
			}
			switch t.Name.Local {
			case "sequencingRules", "rollupRules", "limitConditions", "sequencingCollection", "randomizationControls":
				return errors.New("暂不支持复杂的 SCORM 2004 学习编排")
			case "controlMode":
				for _, a := range t.Attr {
					if a.Name.Local == "choice" && a.Value == "false" || a.Name.Local == "forwardOnly" && a.Value == "true" {
						return errors.New("暂不支持强制顺序编排")
					}
				}
			}
		case xml.EndElement:
			depth--
		case xml.Directive:
			return errors.New("课件清单不允许外部声明")
		}
	}
	if xml.Unmarshal(b, &doc) != nil || len(doc.Orgs.List) == 0 {
		return errors.New("课件缺少有效的学习目录")
	}
	switch v := strings.TrimSpace(doc.Version); {
	case v == "1.2":
		m.Version = "1.2"
	case v == "2004" || strings.HasPrefix(v, "2004 ") || v == "1.3":
		m.Version = "2004"
	default:
		return errors.New("仅支持 SCORM 1.2 和 2004")
	}
	org := doc.Orgs.List[0]
	for _, o := range doc.Orgs.List {
		if o.ID == doc.Orgs.Default {
			org = o
			break
		}
	}
	if doc.Orgs.Default != "" && org.ID != doc.Orgs.Default {
		return errors.New("未找到默认学习目录")
	}
	m.Title = strings.TrimSpace(org.Title)
	resources := map[string]resource{}
	for _, res := range doc.Resources.List {
		if _, ok := resources[res.ID]; ok || res.ID == "" {
			return errors.New("课件资源标识缺失或重复")
		}
		resources[res.ID] = res
	}
	seen := map[string]bool{}
	var visit func(node) error
	visit = func(n node) error {
		if n.Ref != "" {
			res, ok := resources[n.Ref]
			if !ok || !strings.EqualFold(res.Kind+res.Kind04, "sco") {
				return errors.New("学习单元缺少可运行的 SCO 资源")
			}
			if n.ID == "" || seen[n.ID] || len(n.ID) > 255 {
				return errors.New("学习单元标识缺失或重复")
			}
			seen[n.ID] = true
			u, e := url.Parse(res.Href)
			if e != nil || u.IsAbs() || u.Host != "" || strings.HasPrefix(u.Path, "/") {
				return errors.New("课件启动路径无效")
			}
			u.Path = path.Join(doc.Base, doc.Resources.Base, res.Base, u.Path)
			u.RawPath = ""
			if !ValidPath(u.Path) || files[u.Path] == nil {
				return fmt.Errorf("找不到课件入口 %s", u.Path)
			}
			if n.Params != "" {
				if u.RawQuery != "" {
					u.RawQuery += "&"
				}
				u.RawQuery += strings.TrimLeft(n.Params, "?&")
			}
			title := strings.TrimSpace(n.Title)
			if title == "" {
				title = n.ID
			}
			m.Items = append(m.Items, Item{n.ID, title, u.String()})
		}
		for _, child := range n.Children {
			if err := visit(child); err != nil {
				return err
			}
		}
		return nil
	}
	if err := visit(org); err != nil {
		return err
	}
	if len(m.Items) == 0 {
		return errors.New("课件没有可学习的单元")
	}
	return nil
}
