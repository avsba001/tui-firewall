package main

import (
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
)

func TestPreviewLanguage(t *testing.T) {
	opts, err := parseFlags(nil, os.Stderr)
	if err != nil || opts.lang != "en" {
		t.Fatalf("expected default English: %q, %v", opts.lang, err)
	}
	opts, err = parseFlags([]string{"--lang", "zh-CN", "--demo=nftables"}, os.Stderr)
	if err != nil || opts.lang != string(chinese) || !opts.demo.on {
		t.Fatalf("Chinese demo flags: %+v, %v", opts, err)
	}
	if err := run([]string{"--lang", "invalid", "--version"}); err == nil {
		t.Fatal("invalid language accepted")
	}
	if chinese.text("untranslated") != "untranslated" {
		t.Fatal("missing English fallback")
	}
}

func TestChineseStagingStatus(t *testing.T) {
	a, _ := newIptablesApp(t, 120, 34)
	a.lang = chinese
	send(t, a, "s")
	if !a.stagingOn {
		t.Fatal("staging did not turn on")
	}
	want := "已开启暂存：更改只暂存，不立即应用  ·  0 项待应用"
	if !strings.Contains(a.View(), want) {
		t.Fatalf("missing staging status: %s", a.View())
	}
	if fact, ok := a.stagingFact(); !ok || fact.Label != "暂存" || fact.Value != "已开启，0 项待应用" {
		t.Fatalf("unexpected header: %+v", fact)
	}
	send(t, a, "s")
	if a.stagingOn || !strings.Contains(a.View(), "已关闭暂存：后续更改确认后直接应用") {
		t.Fatal("missing staging-off message")
	}
	a.lang = "en"
	send(t, a, "s")
	if !strings.Contains(a.View(), "staging on: changes are collected, not applied  ·  0 pending") {
		t.Fatal("English staging output changed")
	}
}

func TestLocalizedPreviewDoesNotChangeCommand(t *testing.T) {
	var baseline string
	var payload any
	for _, lang := range []uiLanguage{"en", chinese} {
		a, fake := newTestApp(t, 100, 34)
		a.lang = lang
		if got := a.View(); !strings.Contains(got, lang.text("status")) || !strings.Contains(got, lang.text("ACTION")) {
			t.Fatalf("main screen in %s:\n%s", lang, got)
		}
		send(t, a, "?")
		if got := a.View(); !strings.Contains(got, lang.text("delete the selected rule")) {
			t.Fatalf("help in %s:\n%s", lang, got)
		}
		send(t, a, "esc")
		send(t, a, "a")
		a.form.setFieldForTest("ports", "8080")
		if got := a.View(); !strings.Contains(got, lang.text("Add rule")) {
			t.Fatalf("form in %s:\n%s", lang, got)
		}
		if a.form.title != "Add rule" || a.form.fields[0].label != "Action" {
			t.Fatal("render changed form data")
		}
		send(t, a, "ctrl+s")
		if a.mode != modeConfirm || !strings.Contains(a.confirm.Command, "ufw allow 8080") {
			t.Fatalf("unexpected confirm: %+v", a.confirm)
		}
		if got := a.View(); !strings.Contains(got, lang.text("The firewall will be changed as follows.")) {
			t.Fatalf("confirmation in %s:\n%s", lang, got)
		}
		if lang == chinese {
			if a.confirm.Command != baseline || !reflect.DeepEqual(a.confirm.Payload, payload) {
				t.Fatal("localization changed the command or payload")
			}
			a.width, a.height = 44, 12
			got := a.View()
			if lipgloss.Width(got) > a.width || !strings.Contains(got, "confirm") || !strings.Contains(got, "cancel") {
				t.Fatalf("narrow confirmation:\n%s", got)
			}
		} else {
			baseline, payload = a.confirm.Command, a.confirm.Payload
		}
		send(t, a, "n")
		if len(fake.Log) != 0 {
			t.Fatal("preview/cancel ran a change")
		}
	}
}
