//go:build windows

package main

import (
	"fmt"
	"nsrcgii/srcapp"
	"strconv"
	"strings"
)

func loadDeckContents() {
	labels := map[int]string{10: "Deck name (blank clears loadout)", 11: "MPCP/Bod/Evasion/Masking/Sensor", 12: "Active/Storage/I/O Mp (blank = stock)", 13: "Hardening/Response (blank = stock)", 14: "Other data in storage (Mp)", 15: "Utilities: name|rating|Mp/auto|active or stored", 16: "Record missing standard purchases? (yes/no)", 17: "Construction quote (use Construction options… or enter existing format)"}
	for id := 10; id <= 17; id++ {
		show := uintptr(0)
		if label, ok := labels[id]; ok {
			show = 5
			set(contentsLabels[id], label)
		}
		procShow.Call(contentsLabels[id], show)
		procShow.Call(contentsFields[id], show)
	}
	set(contentsFields[14], "0")
	set(contentsFields[16], "no")
	set(contentsFields[17], "")
	if d := app.char.DeckLoadout; d != nil {
		set(contentsFields[10], d.Name)
		if d.Construction != nil {
			set(contentsFields[17], d.Construction.String())
		}
		set(contentsFields[11], fmt.Sprintf("%d/%d/%d/%d/%d", d.MPCP, d.Bod, d.Evasion, d.Masking, d.Sensor))
		set(contentsFields[12], fmt.Sprintf("%d/%d/%d", d.ActiveMP, d.StorageMP, d.IOSpeed))
		set(contentsFields[13], fmt.Sprintf("%d/%d", d.Hardening, d.ResponseIncrease))
		set(contentsFields[14], strconv.Itoa(d.DataMP))
		var lines []string
		for _, u := range d.Utilities {
			mode := "stored"
			if u.Active {
				mode = "active"
			}
			lines = append(lines, fmt.Sprintf("%s|%d|%d|%s", u.Name, u.Rating, u.MP, mode))
		}
		set(contentsFields[15], strings.Join(lines, "\r\n"))
	}
}
func deckInts(s string, n int) ([]int, error) {
	parts := strings.Split(s, "/")
	if len(parts) != n {
		return nil, fmt.Errorf("enter %d slash-separated numbers", n)
	}
	a := make([]int, n)
	for i, p := range parts {
		v, e := strconv.Atoi(strings.TrimSpace(p))
		if e != nil {
			return nil, e
		}
		a[i] = v
	}
	return a, nil
}
func applyDeckContents() error {
	value := func(i int) string { return strings.TrimSpace(get(contentsFields[i])) }
	name := value(10)
	if name == "" {
		if err := app.char.ConfigureDeck(nil); err != nil {
			return err
		}
	} else {
		d, stock := srcapp.StockDeck(name)
		d.Name = name
		persona, err := deckInts(value(11), 5)
		if err != nil {
			return fmt.Errorf("persona: %w", err)
		}
		if stock && (value(12) == "" || value(13) == "") && persona[0] != d.MPCP {
			return fmt.Errorf("MPCP differs from stock hardware; enter custom memory and hardening/Response")
		}
		d.MPCP, d.Bod, d.Evasion, d.Masking, d.Sensor = persona[0], persona[1], persona[2], persona[3], persona[4]
		if value(12) != "" || !stock {
			v, e := deckInts(value(12), 3)
			if e != nil {
				return fmt.Errorf("memory: %w", e)
			}
			d.ActiveMP, d.StorageMP, d.IOSpeed = v[0], v[1], v[2]
		}
		if value(13) != "" || !stock {
			v, e := deckInts(value(13), 2)
			if e != nil {
				return fmt.Errorf("hardening/Response: %w", e)
			}
			d.Hardening, d.ResponseIncrease = v[0], v[1]
		}
		d.DataMP, err = strconv.Atoi(value(14))
		if err != nil {
			return fmt.Errorf("enter stored data Mp (0 if none)")
		}
		d.Utilities, err = srcapp.ParseDeckUtilities(get(contentsFields[15]))
		if err != nil {
			return err
		}
		d.Construction, err = srcapp.ParseDeckConstruction(value(17))
		if err != nil {
			return err
		}
		switch strings.ToLower(value(16)) {
		case "yes":
			err = app.char.ConfigureDeckWithPurchases(d, app.catalog)
		case "no", "":
			err = app.char.ConfigureDeck(&d)
		default:
			return fmt.Errorf("record purchases: enter yes or no")
		}
		if err != nil {
			return err
		}
	}
	app.dirty = true
	app.update()
	contentsRefresh()
	return nil
}
