package main

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/tui-tools/tui-kit/ui"
)

func TestChinesePickerPreservesSelection(t *testing.T) {
	a, _ := newTestApp(t, 42, 12)
	a.lang = chinese
	send(t, a, "p")
	if a.pickerFor != pickerPolicySlot || !strings.Contains(a.View(), "入站") {
		t.Fatalf("policy menu:\n%s", a.View())
	}
	slot := a.picker.Selected()
	send(t, a, "enter")
	if a.pickerFor != pickerPolicyValue || string(a.pendingSlot) != slot {
		t.Fatal("translated policy slot changed selection")
	}
	if got := a.View(); lipgloss.Width(got) > 42 || !strings.Contains(got, "取消") {
		t.Fatalf("narrow policy menu:\n%s", got)
	}
}

func TestChineseMenuPreservesGroupNames(t *testing.T) {
	a, _ := newNftablesApp(t, 80, 20)
	a.lang = chinese
	a.pickerFor = pickerGroup
	a.picker = ui.NewPicker("Chain", []string{"input", "drop"}, "drop")
	a.mode = modePicker
	got := a.View()
	if !strings.Contains(got, "选择链或视图") || !strings.Contains(got, "drop") || a.picker.Selected() != "drop" {
		t.Fatal(got)
	}
	a.pickerFor = pickerStagingAction
	a.picker = ui.NewPicker("Staged changes", []string{"Apply 2 staged change(s) atomically"}, "")
	if !strings.Contains(a.View(), "应用 2 项暂存更改") || a.picker.Selected() != "Apply 2 staged change(s) atomically" {
		t.Fatal(a.View())
	}
}
