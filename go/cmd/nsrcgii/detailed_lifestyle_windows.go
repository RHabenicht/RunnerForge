//go:build windows

package main

import (
	"fmt"
	"nsrcgii/srcapp"
	"strconv"
	"strings"
)

func lifestyleDraft() (srcapp.DetailedLifestyle, error) {
	values := [7]int{}
	for i, id := range []int{11, 12, 13, 14, 15, 16, 17} {
		n, err := strconv.Atoi(strings.TrimSpace(get(contentsFields[id])))
		if err != nil {
			return srcapp.DetailedLifestyle{}, fmt.Errorf("enter whole-number category points and paid months")
		}
		values[i] = n
	}
	return srcapp.DetailedLifestyle{Name: strings.TrimSpace(get(contentsFields[10])),
		Area: values[0], Comforts: values[1], Entertainment: values[2],
		Furnishings: values[3], Security: values[4], Space: values[5], Months: values[6]}, nil
}

func previewDetailedLifestyleContents() {
	d, err := lifestyleDraft()
	if err == nil {
		var cost int
		cost, err = d.MonthlyCost()
		if err == nil {
			set(contentsFields[116], fmt.Sprintf("%d points • ¥%d/month\r\n%d paid months • ¥%d total", d.Points(), cost, d.Months, cost*d.Months))
			return
		}
	}
	set(contentsFields[116], "Enter valid points to preview cost.\r\n"+err.Error())
}

func loadDetailedLifestyleContents() {
	labels := []string{"Lifestyle name", "Area: -1 (Z) to 6 (AAA)", "Comforts: 0–5", "Entertainment: 0–5", "Furnishings: 0–5", "Security: 0–5", "Space: 0–5", "Paid months: 1–1200"}
	for i, label := range labels {
		id := 10 + i
		set(contentsLabels[id], label)
		procShow.Call(contentsLabels[id], SW_SHOW)
		procShow.Call(contentsFields[id], SW_SHOW)
	}
	d := srcapp.DetailedLifestyle{Area: 3, Comforts: 3, Entertainment: 3, Furnishings: 3, Security: 3, Space: 3, Months: 1}
	if contentsIndex >= 0 && contentsIndex < len(app.char.Lifestyles) {
		p := app.char.Lifestyles[contentsIndex]
		if p.DetailedLifestyle != nil {
			d = *p.DetailedLifestyle
		} else {
			d.Name = p.Name
		}
	}
	set(contentsFields[10], d.Name)
	for i, n := range []int{d.Area, d.Comforts, d.Entertainment, d.Furnishings, d.Security, d.Space, d.Months} {
		set(contentsFields[11+i], strconv.Itoa(n))
	}
	previewDetailedLifestyleContents()
}

func applyDetailedLifestyleContents() error {
	d, err := lifestyleDraft()
	if err != nil {
		return err
	}
	p, err := d.Possession()
	if err != nil {
		return err
	}
	if contentsIndex < 0 {
		app.char.Lifestyles = append(app.char.Lifestyles, p)
	} else if err := app.char.ReplacePossession("Lifestyles", contentsIndex, &p); err != nil {
		return err
	}
	app.dirty = true
	app.update()
	contentsRefresh()
	return nil
}
