package srcapp

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const SkillListSchema = "runnerforge.skill-list.v1"

// A skill list belongs to a GM, rather than to an individual character.
// Mode selects bundled skills, adds/replaces them with this list, or uses only
// this list. Characters keep their chosen category and linked attribute.
type SkillList struct {
	Schema string            `json:"schema"`
	Name   string            `json:"name"`
	Mode   string            `json:"mode"`
	Skills []SkillDefinition `json:"skills"`
}

type SkillDefinition struct {
	Name            string `json:"name"`
	Category        string `json:"category"`
	LinkedAttribute string `json:"linked_attribute,omitempty"`
	Group           string `json:"group,omitempty"`
}

func (item Item) SkillClass() string {
	switch strings.ToLower(item.Category) {
	case "kno", "knowledge":
		return "Knowledge"
	case "lan", "language":
		return "Language"
	}
	return "Active"
}

func NewSkillList() SkillList {
	return SkillList{Schema: SkillListSchema, Name: "Custom skills", Mode: "extend", Skills: []SkillDefinition{}}
}

func (list SkillList) Clone() SkillList {
	list.Skills = append([]SkillDefinition(nil), list.Skills...)
	return list
}

func linkedAttributeName(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "bod", "body":
		return "Body"
	case "qck", "quickness":
		return "Quickness"
	case "str", "strength":
		return "Strength"
	case "cha", "charisma":
		return "Charisma"
	case "int", "intelligence":
		return "Intelligence"
	case "wil", "willpower":
		return "Willpower"
	case "rea", "reaction":
		return "Reaction"
	}
	return ""
}

func (list SkillList) Validated() (SkillList, error) {
	if list.Schema != "" && list.Schema != SkillListSchema {
		return list, fmt.Errorf("unsupported skill list schema: %s", list.Schema)
	}
	list.Schema = SkillListSchema
	list.Name = strings.TrimSpace(list.Name)
	if list.Name == "" {
		list.Name = "Custom skills"
	}
	list.Mode = strings.ToLower(strings.TrimSpace(list.Mode))
	if list.Mode == "" {
		list.Mode = "extend"
	}
	if list.Mode != "bundled" && list.Mode != "extend" && list.Mode != "replace" {
		return list, fmt.Errorf("skill list mode must be bundled, extend, or replace")
	}
	if len(list.Skills) > 5000 {
		return list, fmt.Errorf("skill list exceeds 5,000 entries")
	}
	seen := map[string]bool{}
	for i := range list.Skills {
		s := &list.Skills[i]
		s.Name = strings.TrimSpace(s.Name)
		s.Group = strings.TrimSpace(s.Group)
		if s.Name == "" || len([]rune(s.Name)) > 120 || strings.ContainsAny(s.Name, "\r\n\x00") {
			return list, fmt.Errorf("skill %d needs a name (up to 120 characters)", i+1)
		}
		key := strings.ToLower(s.Name)
		if seen[key] {
			return list, fmt.Errorf("duplicate skill name: %s", s.Name)
		}
		seen[key] = true
		switch strings.ToLower(strings.TrimSpace(s.Category)) {
		case "active":
			s.Category = "Active"
		case "knowledge":
			s.Category = "Knowledge"
		case "language":
			s.Category = "Language"
		default:
			return list, fmt.Errorf("%s: category must be Active, Knowledge, or Language", s.Name)
		}
		if _, area := AreaKnowledgePlace(s.Name); area {
			if s.Category != "Knowledge" {
				return list, fmt.Errorf("%s: Area Knowledge is a Knowledge skill", s.Name)
			}
			if _, err := AreaKnowledgeName(s.Name); err != nil {
				return list, err
			}
		}
		if s.Category == "Active" && strings.TrimSpace(s.LinkedAttribute) == "" {
			return list, fmt.Errorf("%s: choose a linked attribute", s.Name)
		}
		if s.LinkedAttribute != "" {
			linked := linkedAttributeName(s.LinkedAttribute)
			if linked == "" || (s.Category != "Active" && linked != "Intelligence") {
				return list, fmt.Errorf("%s: invalid linked attribute for %s", s.Name, s.Category)
			}
			s.LinkedAttribute = linked
		}
		if s.Category != "Active" {
			s.LinkedAttribute = "Intelligence"
		}
		if s.Group == "" {
			s.Group = "Custom " + s.Category + " skills"
		}
	}
	return list, nil
}

func LoadSkillList(path string) (SkillList, error) {
	info, err := os.Stat(path)
	if err != nil {
		return SkillList{}, err
	}
	if info.Size() > 2<<20 {
		return SkillList{}, fmt.Errorf("skill list is larger than 2 MB")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return SkillList{}, err
	}
	raw = bytes.TrimPrefix(raw, []byte{0xef, 0xbb, 0xbf})
	list := NewSkillList()
	list.Name = strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	switch strings.ToLower(filepath.Ext(path)) {
	case ".json":
		if err = json.Unmarshal(raw, &list); err != nil {
			return SkillList{}, err
		}
	case ".csv":
		reader := csv.NewReader(bytes.NewReader(raw))
		reader.FieldsPerRecord = -1
		rows, readErr := reader.ReadAll()
		if readErr != nil {
			return SkillList{}, readErr
		}
		if len(rows) == 0 {
			return SkillList{}, fmt.Errorf("CSV skill list has no header")
		}
		columns := map[string]int{}
		for i, title := range rows[0] {
			columns[strings.ToLower(strings.TrimSpace(title))] = i
		}
		column := func(names ...string) int {
			for _, name := range names {
				if index, ok := columns[name]; ok {
					return index
				}
			}
			return -1
		}
		nameCol, categoryCol := column("name", "skill"), column("category", "type")
		if nameCol < 0 || categoryCol < 0 {
			return SkillList{}, fmt.Errorf("CSV needs name and category columns")
		}
		get := func(row []string, index int) string {
			if index < 0 || index >= len(row) {
				return ""
			}
			return row[index]
		}
		for _, row := range rows[1:] {
			if strings.TrimSpace(strings.Join(row, "")) == "" {
				continue
			}
			list.Skills = append(list.Skills, SkillDefinition{
				Name: get(row, nameCol), Category: get(row, categoryCol),
				LinkedAttribute: get(row, column("linked_attribute", "attribute", "linked attribute")),
				Group:           get(row, column("group")),
			})
		}
	default:
		return SkillList{}, fmt.Errorf("skill lists must be .json or .csv")
	}
	return list.Validated()
}

func SaveSkillList(path string, list SkillList) error {
	list, err := list.Validated()
	if err != nil {
		return err
	}
	var raw []byte
	switch strings.ToLower(filepath.Ext(path)) {
	case ".json":
		raw, err = json.MarshalIndent(list, "", "  ")
		raw = append(raw, '\n')
	case ".csv":
		var buffer bytes.Buffer
		writer := csv.NewWriter(&buffer)
		_ = writer.Write([]string{"name", "category", "linked_attribute", "group"})
		for _, skill := range list.Skills {
			_ = writer.Write([]string{skill.Name, skill.Category, skill.LinkedAttribute, skill.Group})
		}
		writer.Flush()
		err = writer.Error()
		raw = buffer.Bytes()
	default:
		return fmt.Errorf("skill lists must be .json or .csv")
	}
	if err != nil {
		return err
	}
	return os.WriteFile(path, raw, 0600)
}

func StoredSkillListPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "RunnerForge", "skill-list.json"), nil
}

func LoadStoredSkillList() (SkillList, error) {
	path, err := StoredSkillListPath()
	if err != nil {
		return SkillList{}, err
	}
	list, err := LoadSkillList(path)
	if os.IsNotExist(err) {
		return NewSkillList(), nil
	}
	return list, err
}

func SaveStoredSkillList(list SkillList) error {
	path, err := StoredSkillListPath()
	if err != nil {
		return err
	}
	if err = os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	return SaveSkillList(path, list)
}

func (c *Catalogue) WithSkillList(list SkillList) (*Catalogue, error) {
	list, err := list.Validated()
	if err != nil {
		return nil, err
	}
	result := *c
	result.Entries = make([]Item, 0, len(c.Entries)+len(list.Skills))
	overrides := map[string]bool{}
	if list.Mode == "extend" {
		for _, skill := range list.Skills {
			overrides[strings.ToLower(skill.Name)] = true
		}
	}
	for _, item := range c.Entries {
		if item.Kind == "skills" && (list.Mode == "replace" || overrides[strings.ToLower(item.Name)]) {
			continue
		}
		result.Entries = append(result.Entries, item)
	}
	if list.Mode == "bundled" {
		return &result, nil
	}
	for index, skill := range list.Skills {
		result.Entries = append(result.Entries, Item{
			ID: 1000000 + index, Name: skill.Name, Kind: "skills",
			Group: skill.Group, Category: skill.Category,
			Fields:  map[string]interface{}{"linked_attribute": skill.LinkedAttribute},
			Sources: []string{list.Name}, Origin: "Custom skill list",
		})
	}
	return &result, nil
}
