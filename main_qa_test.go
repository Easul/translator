package main

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

func TestQASettingsAlwaysOnTopToggleSaves(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	a := test.NewApp()
	defer a.Quit()

	w := test.NewWindow(nil)
	page := buildConfigPage(w, DefaultConfig(), defaultUIScale, func() {}, nil)
	w.SetContent(page)

	alwaysOnTop := findCheck(page, "永远在屏幕最前方")
	if alwaysOnTop == nil {
		t.Fatal("always-on-top checkbox not found")
	}
	save := findButton(page, "保存")
	if save == nil {
		t.Fatal("save button not found")
	}

	test.Tap(alwaysOnTop)
	if !alwaysOnTop.Checked {
		t.Fatal("always-on-top checkbox did not toggle on")
	}
	test.Tap(save)

	if !LoadConfig().AlwaysOnTop {
		t.Fatal("always-on-top setting was not saved")
	}
}

func TestQASettingsSaveButtonFitsFixedHeight(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()

	w := test.NewWindow(nil)
	fixedSize := scaledSize(homeWidth, settingsHeight, defaultUIScale)
	page := buildConfigPage(w, DefaultConfig(), defaultUIScale, func() {}, nil)
	w.Resize(fixedSize)
	w.SetContent(page)
	page.Resize(fixedSize)
	page.Refresh()

	save := findButton(page, "保存")
	if save == nil {
		t.Fatal("save button not found")
	}
	position, size, ok := objectBounds(page, save)
	if !ok {
		t.Fatal("save button bounds not found")
	}
	if bottom := position.Y + size.Height; bottom > fixedSize.Height {
		t.Fatalf("save button bottom %.1f exceeds fixed settings height %.1f", bottom, fixedSize.Height)
	}
}

func findCheck(obj fyne.CanvasObject, text string) *widget.Check {
	var result *widget.Check
	walkCanvas(obj, func(candidate fyne.CanvasObject) {
		check, ok := candidate.(*widget.Check)
		if ok && check.Text == text {
			result = check
		}
	})
	return result
}

func findButton(obj fyne.CanvasObject, text string) *widget.Button {
	var result *widget.Button
	walkCanvas(obj, func(candidate fyne.CanvasObject) {
		button, ok := candidate.(*widget.Button)
		if ok && button.Text == text {
			result = button
		}
	})
	return result
}

func walkCanvas(obj fyne.CanvasObject, visit func(fyne.CanvasObject)) {
	visit(obj)
	container, ok := obj.(*fyne.Container)
	if !ok {
		return
	}
	for _, child := range container.Objects {
		walkCanvas(child, visit)
	}
}

func objectBounds(root fyne.CanvasObject, target fyne.CanvasObject) (fyne.Position, fyne.Size, bool) {
	var position fyne.Position
	var size fyne.Size
	var walk func(fyne.CanvasObject, fyne.Position) bool
	walk = func(obj fyne.CanvasObject, offset fyne.Position) bool {
		objPosition := obj.Position()
		current := fyne.NewPos(offset.X+objPosition.X, offset.Y+objPosition.Y)
		if obj == target {
			position = current
			size = obj.Size()
			return true
		}
		container, ok := obj.(*fyne.Container)
		if !ok {
			return false
		}
		for _, child := range container.Objects {
			if walk(child, current) {
				return true
			}
		}
		return false
	}
	return position, size, walk(root, fyne.NewPos(0, 0))
}
