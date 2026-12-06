//go:build windows

package main

import (
	"fmt"
	"nsrcgii/srcapp"
	"strconv"
	"strings"
)

func loadInitiativeContents() {
	labels := map[int]string{10: "Wired active level (blank = full installed rating)", 11: "Matrix MPCP (blank = no profile)", 12: "Response Increase (0–3)", 13: "ASIST: hot or cold", 14: "Connection: pure DNI, manual, or trodes", 15: "Undamaged mode profiles (Matrix setup is manual)", 16: "Reality filter active: yes/no"}
	for id := 10; id <= 17; id++ {
		show := uintptr(0)
		if label, ok := labels[id]; ok {
			show = 5
			set(contentsLabels[id], label)
		}
		procShow.Call(contentsLabels[id], show)
		procShow.Call(contentsFields[id], show)
	}
	if n := app.char.WiredActiveLevel; n != nil {
		set(contentsFields[10], strconv.Itoa(*n))
	}
	set(contentsFields[12], "0")
	set(contentsFields[13], "cold")
	set(contentsFields[14], "manual")
	set(contentsFields[16], "no")
	if m := app.char.MatrixSetup; m != nil {
		set(contentsFields[11], strconv.Itoa(m.MPCP))
		set(contentsFields[12], strconv.Itoa(m.ResponseIncrease))
		set(contentsFields[13], m.Interface)
		set(contentsFields[14], m.Connection)
		if m.RealityFilter {
			set(contentsFields[16], "yes")
		}
	}
	set(contentsFields[15], app.char.InitiativeModesSummary())
	send(contentsFields[15], 0x00CF, 1, 0)
}
func applyInitiativeContents() error {
	value := func(id int) string { return strings.ToLower(strings.TrimSpace(get(contentsFields[id]))) }
	var level *int
	var m *srcapp.MatrixSetup
	if value(10) != "" {
		n, e := strconv.Atoi(value(10))
		if e != nil {
			return fmt.Errorf("enter an installed wired reflex level or leave blank")
		}
		level = &n
	}
	if value(11) != "" {
		n, e := strconv.Atoi(value(11))
		if e != nil {
			return fmt.Errorf("enter an MPCP rating")
		}
		r, e := strconv.Atoi(value(12))
		if e != nil {
			return fmt.Errorf("enter a Response Increase rating")
		}
		v := value(16)
		if v != "yes" && v != "no" {
			return fmt.Errorf("reality filter: enter yes or no")
		}
		m = &srcapp.MatrixSetup{MPCP: n, ResponseIncrease: r, Interface: value(13), Connection: value(14), RealityFilter: v == "yes"}
	}
	if err := app.char.ConfigureInitiative(level, m); err != nil {
		return err
	}
	app.dirty = true
	app.update()
	contentsRefresh()
	return nil
}
