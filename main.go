package main

import (
	"context"
	"flag"
	"fmt"
	"image/color"
	"os"
	"strings"
	"time"
	"unicode"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

var targetLanguages = []string{"中文", "英文", "日文", "韩文", "法文", "德文", "西班牙文", "俄文"}
var translationModels = []string{"mimo-v2.5-pro", "mimo-v2.5", "mimo-v2-flash"}
var speechModels = []string{"mimo-v2.5-tts-voicedesign", "mimo-v2.5-tts", "mimo-v2-tts", "mimo-v2.5-tts-voiceclone"}

const (
	homeWidth          = 896
	homeHeight         = 76
	settingsHeight     = 440
	textBoxWidth       = 388
	actionButtonHeight = 52
)

func runCLI(args []string) bool {
	if len(args) == 0 {
		return false
	}

	flags := flag.NewFlagSet("deepin-translator", flag.ContinueOnError)
	text := flags.String("translate", "", "翻译指定文本并输出结果")
	ttsText := flags.String("tts", "", "将指定文本转为语音，保存到 wav 文件")
	target := flags.String("target", "", "目标语言，默认按输入自动判断")
	baseURL := flags.String("base-url", "", "API base_url（兼容旧参数，同时应用到翻译和语音）")
	apiKey := flags.String("key", "", "API key（兼容旧参数，同时应用到翻译和语音）")
	translationBaseURL := flags.String("translation-base-url", "", "翻译 API base_url")
	translationKey := flags.String("translation-key", "", "翻译 API key")
	translationModel := flags.String("translation-model", "", "翻译模型")
	speechBaseURL := flags.String("speech-base-url", "", "语音 API base_url")
	speechKey := flags.String("speech-key", "", "语音 API key")
	speechModel := flags.String("speech-model", "", "语音模型")
	out := flags.String("out", "", "语音输出 wav 路径")
	if err := flags.Parse(args); err != nil {
		return true
	}

	if strings.TrimSpace(*text) == "" && strings.TrimSpace(*ttsText) == "" {
		return false
	}

	cfg := LoadConfig()
	if strings.TrimSpace(*baseURL) != "" {
		cfg.TranslationBaseURL = strings.TrimSpace(*baseURL)
		cfg.SpeechBaseURL = strings.TrimSpace(*baseURL)
	}
	if strings.TrimSpace(*apiKey) != "" {
		cfg.TranslationAPIKey = strings.TrimSpace(*apiKey)
		cfg.SpeechAPIKey = strings.TrimSpace(*apiKey)
	}
	if strings.TrimSpace(*translationBaseURL) != "" {
		cfg.TranslationBaseURL = strings.TrimSpace(*translationBaseURL)
	}
	if strings.TrimSpace(*translationKey) != "" {
		cfg.TranslationAPIKey = strings.TrimSpace(*translationKey)
	}
	if strings.TrimSpace(*translationModel) != "" {
		cfg.TranslationModel = strings.TrimSpace(*translationModel)
	}
	if strings.TrimSpace(*speechBaseURL) != "" {
		cfg.SpeechBaseURL = strings.TrimSpace(*speechBaseURL)
	}
	if strings.TrimSpace(*speechKey) != "" {
		cfg.SpeechAPIKey = strings.TrimSpace(*speechKey)
	}
	if strings.TrimSpace(*speechModel) != "" {
		cfg.SpeechModel = strings.TrimSpace(*speechModel)
	}
	cfg = normalizeConfig(cfg)

	if strings.TrimSpace(*ttsText) != "" {
		ctx, cancel := context.WithTimeout(context.Background(), requestTimeout())
		defer cancel()
		audio, err := NewMimoClient().TextToSpeech(ctx, cfg, *ttsText)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		path := strings.TrimSpace(*out)
		if path == "" {
			var err error
			path, err = writeTempAudio(audio)
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
		} else if err := writeAudioFile(path, audio); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println(path)
		return true
	}

	targetLanguage := strings.TrimSpace(*target)
	if targetLanguage == "" {
		targetLanguage = defaultTargetFor(*text)
	}

	ctx, cancel := context.WithTimeout(context.Background(), requestTimeout())
	defer cancel()
	result, err := NewMimoClient().Translate(ctx, cfg, targetLanguage, *text)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println(result)
	return true
}

func main() {
	if handled := runCLI(os.Args[1:]); handled {
		return
	}

	cfg := LoadConfig()
	mimo := NewMimoClient()

	a := app.NewWithID("top.iqach.deepin-translator")
	uiScale := cfg.UIScale
	appTheme := lightTheme{Theme: theme.DefaultTheme(), scale: uiScale}
	a.Settings().SetTheme(appTheme)
	w := a.NewWindow("翻译")
	w.SetPadded(false)
	w.Resize(scaledSize(homeWidth, homeHeight, uiScale))
	w.SetFixedSize(true)

	input := widget.NewEntry()
	output := widget.NewEntry()
	output.TextStyle = fyne.TextStyle{Bold: true}

	playInput := widget.NewButtonWithIcon("", theme.MediaPlayIcon(), nil)
	playOutput := widget.NewButtonWithIcon("", theme.MediaPlayIcon(), nil)
	settings := widget.NewButtonWithIcon("", theme.SettingsIcon(), nil)
	target := newLanguageSelector(w.Canvas(), targetLanguages, cfg.TargetLanguage)

	translate := func() {
		text := strings.TrimSpace(input.Text)
		if text == "" {
			return
		}
		selectedTarget := target.Selected()
		if selectedTarget == "" {
			selectedTarget = defaultTargetFor(text)
			target.SetSelected(selectedTarget)
		}

		cfg := LoadConfig()
		cfg.TargetLanguage = selectedTarget
		cfg = normalizeConfig(cfg)

		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), requestTimeout())
			defer cancel()
			translated, err := mimo.Translate(ctx, cfg, selectedTarget, text)
			fyne.Do(func() {
				if err != nil {
					showError(w, fmt.Errorf("翻译失败：%w", err))
					return
				}
				output.SetText(translated)
			})
		}()
	}

	input.OnSubmitted = func(_ string) { translate() }

	play := func(text string) {
		text = strings.TrimSpace(text)
		if text == "" {
			return
		}
		cfg := LoadConfig()
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), requestTimeout())
			defer cancel()
			audio, err := mimo.TextToSpeech(ctx, cfg, text)
			if err == nil {
				playCtx, playCancel := playbackContext()
				err = PlayAudio(playCtx, audio)
				playCancel()
			}
			if err != nil {
				fyne.Do(func() { showError(w, fmt.Errorf("播放失败：%w", err)) })
			}
		}()
	}

	playInput.OnTapped = func() { play(input.Text) }
	playOutput.OnTapped = func() { play(output.Text) }
	var showHome func()
	var showSettings func()
	buildHome := func() fyne.CanvasObject {
		largeTextTheme := textSizeTheme{Theme: appTheme, delta: 2 * uiScale}
		inputBox := container.NewGridWrap(scaledSize(textBoxWidth, actionButtonHeight, uiScale), container.NewBorder(nil, nil, nil, playInput, container.NewThemeOverride(input, largeTextTheme)))
		targetBox := container.NewGridWrap(scaledSize(56, actionButtonHeight, uiScale), target)
		outputBox := container.NewGridWrap(scaledSize(textBoxWidth, actionButtonHeight, uiScale), container.NewBorder(nil, nil, nil, playOutput, container.NewThemeOverride(output, largeTextTheme)))
		settingsBox := container.NewGridWrap(scaledSize(actionButtonHeight, actionButtonHeight, uiScale), settings)
		row := container.NewBorder(nil, nil, nil, settingsBox, container.NewHBox(inputBox, targetBox, outputBox))
		return container.NewBorder(nil, nil, nil, nil, row)
	}
	showSettings = func() {
		cfgNow := LoadConfig()
		showFixedContent(w, buildConfigPage(w, cfgNow, uiScale, func() {
			if showHome != nil {
				showHome()
			}
		}, func(saved Config) {
			uiScale = saved.UIScale
			appTheme = lightTheme{Theme: theme.DefaultTheme(), scale: uiScale}
			a.Settings().SetTheme(appTheme)
			if showSettings != nil {
				showSettings()
			}
		}), scaledSize(homeWidth, settingsHeight, uiScale))
	}
	settings.OnTapped = showSettings

	showHome = func() {
		showFixedContent(w, buildHome(), scaledSize(homeWidth, homeHeight, uiScale))
	}
	go func() {
		time.Sleep(250 * time.Millisecond)
		_ = setAlwaysOnTop(w, cfg.AlwaysOnTop)
	}()

	showHome()
	w.ShowAndRun()
}

func buildConfigPage(w fyne.Window, cfg Config, uiScale float32, onBack func(), onSaved func(Config)) fyne.CanvasObject {
	translationBaseURL := widget.NewEntry()
	translationBaseURL.SetText(cfg.TranslationBaseURL)

	translationKey := widget.NewPasswordEntry()
	translationKey.SetText(cfg.TranslationAPIKey)

	translationModel := widget.NewSelectEntry(translationModels)
	translationModel.SetText(cfg.TranslationModel)

	speechBaseURL := widget.NewEntry()
	speechBaseURL.SetText(cfg.SpeechBaseURL)

	speechKey := widget.NewPasswordEntry()
	speechKey.SetText(cfg.SpeechAPIKey)

	speechModel := widget.NewSelectEntry(speechModels)
	speechModel.SetText(cfg.SpeechModel)

	alwaysOnTop := widget.NewCheck("永远在屏幕最前方", nil)
	alwaysOnTop.SetChecked(cfg.AlwaysOnTop)
	alwaysOnTop.OnChanged = func(enabled bool) {
		if err := setAlwaysOnTop(w, enabled); err != nil {
			showError(w, fmt.Errorf("设置最前方失败：%w", err))
		}
	}
	uiScaleLabel := widget.NewLabel(formatUIScale(cfg.UIScale))
	uiScaleSlider := widget.NewSlider(0.75, 1.5)
	uiScaleSlider.Step = 0.05
	uiScaleSlider.SetValue(float64(cfg.UIScale))
	uiScaleSlider.OnChanged = func(value float64) {
		uiScaleLabel.SetText(formatUIScale(float32(value)))
	}

	save := func() {
		saved := normalizeConfig(Config{
			TranslationBaseURL: strings.TrimSpace(translationBaseURL.Text),
			TranslationAPIKey:  strings.TrimSpace(translationKey.Text),
			TranslationModel:   strings.TrimSpace(translationModel.Text),
			SpeechBaseURL:      strings.TrimSpace(speechBaseURL.Text),
			SpeechAPIKey:       strings.TrimSpace(speechKey.Text),
			SpeechModel:        strings.TrimSpace(speechModel.Text),
			TargetLanguage:     cfg.TargetLanguage,
			AlwaysOnTop:        alwaysOnTop.Checked,
			UIScale:            float32(uiScaleSlider.Value),
		})
		err := SaveConfig(saved)
		if err != nil {
			showError(w, fmt.Errorf("保存配置失败：%w", err))
			return
		}
		if onSaved != nil {
			onSaved(saved)
		}
	}

	back := widget.NewButtonWithIcon("", theme.NavigateBackIcon(), func() { onBack() })
	settingsPage := container.NewBorder(
		container.NewHBox(back, widget.NewLabel("API 配置")),
		nil,
		nil,
		nil,
		container.NewVBox(
			widget.NewForm(
				widget.NewFormItem("翻译 base_url", translationBaseURL),
				widget.NewFormItem("翻译 key", translationKey),
				widget.NewFormItem("翻译模型", translationModel),
				widget.NewFormItem("语音 base_url", speechBaseURL),
				widget.NewFormItem("语音 key", speechKey),
				widget.NewFormItem("语音模型", speechModel),
				widget.NewFormItem("界面缩放", container.NewBorder(nil, nil, nil, uiScaleLabel, uiScaleSlider)),
			),
			alwaysOnTop,
			widget.NewButton("保存", save),
		),
	)
	return container.NewGridWrap(scaledSize(homeWidth, settingsHeight, uiScale), settingsPage)
}

func showFixedContent(w fyne.Window, content fyne.CanvasObject, size fyne.Size) {
	w.SetFixedSize(false)
	w.Resize(size)
	w.SetContent(content)
	w.Resize(size)
	w.SetFixedSize(true)
}

type lightTheme struct {
	fyne.Theme
	scale float32
}

func (t lightTheme) Color(name fyne.ThemeColorName, _ fyne.ThemeVariant) color.Color {
	return t.Theme.Color(name, theme.VariantLight)
}

func (t lightTheme) Size(name fyne.ThemeSizeName) float32 {
	return t.Theme.Size(name) * t.scale
}

func scaledSize(width float32, height float32, scale float32) fyne.Size {
	return fyne.NewSize(width*scale, height*scale)
}

func formatUIScale(scale float32) string {
	return fmt.Sprintf("%.0f%%", scale*100)
}

type textSizeTheme struct {
	fyne.Theme
	delta float32
}

func (t textSizeTheme) Size(name fyne.ThemeSizeName) float32 {
	size := t.Theme.Size(name)
	if name == theme.SizeNameText {
		return size + t.delta
	}
	return size
}

type languageSelector struct {
	widget.Button
	canvas    fyne.Canvas
	languages []string
	selected  string
}

func newLanguageSelector(canvas fyne.Canvas, languages []string, selected string) *languageSelector {
	selector := &languageSelector{canvas: canvas, languages: languages}
	selector.ExtendBaseWidget(selector)
	selector.Importance = widget.LowImportance
	selector.OnTapped = selector.showMenu
	selector.SetSelected(selected)
	return selector
}

func (s *languageSelector) Selected() string {
	return s.selected
}

func (s *languageSelector) SetSelected(language string) {
	if language == "" && len(s.languages) > 0 {
		language = s.languages[0]
	}
	s.selected = language
	s.SetText(twoRuneLabel(language))
	s.Refresh()
}

func (s *languageSelector) Scrolled(event *fyne.ScrollEvent) {
	if event.Scrolled.DY == 0 || len(s.languages) == 0 {
		return
	}
	index := 0
	for i, language := range s.languages {
		if language == s.selected {
			index = i
			break
		}
	}
	if event.Scrolled.DY < 0 {
		index++
	} else {
		index--
	}
	if index < 0 {
		index = len(s.languages) - 1
	}
	if index >= len(s.languages) {
		index = 0
	}
	s.SetSelected(s.languages[index])
}

func (s *languageSelector) showMenu() {
	items := make([]*fyne.MenuItem, 0, len(s.languages))
	for _, language := range s.languages {
		items = append(items, fyne.NewMenuItem(language, func() {
			s.SetSelected(language)
		}))
	}
	menu := fyne.NewMenu("", items...)
	widget.ShowPopUpMenuAtRelativePosition(menu, s.canvas, fyne.NewPos(0, s.Size().Height), s)
}

func twoRuneLabel(text string) string {
	runes := []rune(text)
	if len(runes) <= 2 {
		return text
	}
	return string(runes[:2])
}

var _ fyne.Scrollable = (*languageSelector)(nil)

func showError(w fyne.Window, err error) {
	dialog.ShowError(err, w)
}

func defaultTargetFor(text string) string {
	chinese := 0
	latin := 0
	for _, r := range text {
		if unicode.Is(unicode.Han, r) {
			chinese++
			continue
		}
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') {
			latin++
		}
	}
	if chinese >= latin {
		return "英文"
	}
	return "中文"
}

func requestTimeout() time.Duration {
	return 90 * time.Second
}
