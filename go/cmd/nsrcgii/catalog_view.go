package main

import (
	"fmt"
	"nsrcgii/srcapp"
	"sort"
	"strings"
)

// catalogItemDetails keeps the reference data alongside the purchase controls.
// It deliberately shows the stored values rather than guessing missing stats.
func catalogItemDetails(item srcapp.Item, books []srcapp.Book, linked string) string {
	var out strings.Builder
	fmt.Fprintf(&out, "%s\r\n", item.Name)
	if item.Kind == "skills" {
		fmt.Fprintf(&out, "%s skill\r\n", item.SkillClass())
		if linked != "" {
			fmt.Fprintf(&out, "Linked attribute: %s\r\n", linked)
		}
	} else {
		fmt.Fprintf(&out, "%s\r\n", strings.ReplaceAll(item.Kind, "_", " "))
	}
	if item.Group != "" {
		fmt.Fprintf(&out, "Group: %s\r\n", item.Group)
	} else if item.Kind != "skills" && item.Category != "" {
		fmt.Fprintf(&out, "Category: %s\r\n", item.Category)
	}
	if len(item.Sources) > 0 {
		names := make([]string, 0, len(item.Sources))
		for _, code := range item.Sources {
			name := code
			for _, book := range books {
				if strings.EqualFold(book.Code, code) {
					name = book.Name
					break
				}
			}
			names = append(names, name)
		}
		fmt.Fprintf(&out, "Source: %s\r\n", strings.Join(names, ", "))
	}
	if item.RequiresGMApproval() {
		if item.Kind == "skills" {
			out.WriteString("GM approval required; add through Skill lists…\r\n")
		} else {
			out.WriteString("GM approval required\r\n")
		}
	}
	keys := make([]string, 0, len(item.Fields))
	for key := range item.Fields {
		if strings.HasPrefix(key, "_") || key == "linked_attribute" || key == "GMApprovalRequired" || key == "GMPriceRequired" {
			continue
		}
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		value := catalogFieldText(item.Fields[key])
		if value == "" {
			continue
		}
		label := key
		switch key {
		case "$Cost":
			label = "Cost (¥)"
		case "Book.Page", "page_reference":
			label = "Page"
		case "EssCost":
			label = "Essence cost"
		case "notes":
			label = "Notes"
		case "specializations":
			label = "Catalog specializations"
		}
		fmt.Fprintf(&out, "%s: %s\r\n", label, value)
	}
	return strings.TrimRight(out.String(), "\r\n")
}

func catalogFieldText(value interface{}) string {
	switch v := value.(type) {
	case nil:
		return ""
	case string:
		return strings.TrimSpace(v)
	case []interface{}:
		parts := make([]string, 0, len(v))
		for _, entry := range v {
			part := strings.TrimSpace(fmt.Sprint(entry))
			if part != "" {
				parts = append(parts, part)
			}
		}
		return strings.Join(parts, ", ")
	case []string:
		return strings.Join(v, ", ")
	default:
		return strings.TrimSpace(fmt.Sprint(v))
	}
}
