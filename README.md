# deepin-translator

一个用 Go + Fyne 编写的轻量桌面翻译工具，同时提供 CLI 模式。支持文本翻译、文本转语音、翻译/语音独立 API 配置、窗口置顶和界面缩放。

## 功能

- 桌面端单行翻译窗口：输入、目标语言选择、输出和播放按钮集中在一个固定小窗中。
- 设置页：配置翻译 API、语音 API、模型、窗口置顶和界面缩放。
- CLI 模式：可直接从命令行发起翻译或 TTS，并支持临时覆盖配置。
- TTS 播放：优先使用 `ffplay`，再回退到 `paplay`、`aplay`、`xdg-open`。
- 配置持久化：保存到用户配置目录，不把 API key 写进代码仓库。

## 运行前配置

项目不再内置 API key 或私有默认 endpoint。首次使用前需要在设置页或 CLI 参数中配置：

- 翻译 `base_url`
- 翻译 `key`
- 翻译模型，例如 `mimo-v2.5-pro`
- 语音 `base_url`
- 语音 `key`
- 语音模型，例如 `mimo-v2.5-tts`

配置文件位置由系统用户配置目录决定，Linux 上通常是：

```text
~/.config/deepin-translator/config.json
```

如果翻译和语音使用同一个服务，可以在 CLI 中用 `--base-url` 和 `--key` 一次性覆盖两组配置。

## 桌面模式

直接运行二进制且不传 CLI 任务参数时，会启动桌面窗口：

```bash
go run .
```

或使用打包产物：

```bash
./dist/translator
```

点击齿轮按钮进入设置页，填写 API 配置后保存。

## CLI 模式

翻译文本：

```bash
go run . \
  --translate "你好" \
  --target 英文 \
  --base-url "https://YOUR_API_HOST" \
  --key "YOUR_MIMO_API_KEY"
```

翻译和语音使用独立配置：

```bash
go run . \
  --translate "你好" \
  --target 英文 \
  --translation-base-url "https://YOUR_TRANSLATION_HOST" \
  --translation-key "YOUR_TRANSLATION_KEY" \
  --translation-model "mimo-v2.5-pro"
```

生成语音文件：

```bash
go run . \
  --tts "今天天气不错" \
  --speech-base-url "https://YOUR_TTS_HOST" \
  --speech-key "YOUR_TTS_KEY" \
  --speech-model "mimo-v2.5-tts" \
  --out output.wav
```

查看所有参数：

```bash
go run . --help
```

## 构建与打包

普通构建：

```bash
go build -o dist/translator .
```

推荐使用项目脚本打包：

```bash
./scripts/package.sh
```

脚本会输出：

```text
dist/translator
```

脚本中包含 `libXxf86vm.so` 的兼容处理：部分 Linux 环境只有 `libXxf86vm.so.1`，没有开发链接名 `libXxf86vm.so`，脚本会在临时目录创建链接并通过 `CGO_LDFLAGS` 传给 Go 构建。

## 测试

```bash
go test ./...
```

如果本机缺少 `libXxf86vm.so` 开发链接，可以复用脚本中的方式构建，或先安装系统 OpenGL/X11 开发依赖。

## 项目结构

当前代码保持单个 `main` 包平铺在仓库根目录：

```text
.
├── main.go             # GUI、CLI 参数解析、设置页和 UI 辅助组件
├── client.go           # Mimo/OpenAI-compatible chat completions 客户端、响应解析
├── config.go           # 默认配置、配置文件读写和兼容旧字段
├── audio.go            # TTS 音频写入、WAV 包装和系统播放器调用
├── topmost_linux.go    # Linux + CGO + X11 窗口置顶实现
├── topmost_stub.go     # 非 Linux 或无 CGO 时的置顶空实现
├── *_test.go           # 客户端与 UI 行为测试
└── scripts/package.sh  # 生产二进制打包脚本
```

暂时不拆成多个目录，原因是：

- 这是一个小型单二进制应用，所有 Go 文件都服务于同一个 `main` 包。
- 过早拆到 `internal/client`、`internal/config`、`internal/audio` 会迫使大量函数和类型导出，反而增加 API 面。
- 现有测试可直接覆盖未导出的 helper，保持平铺更利于快速迭代。

建议等到以下情况出现时再拆目录：

- `main.go` 继续增长，UI 页面/组件需要独立维护。
- CLI、GUI 或 API 客户端需要被其他程序复用。
- 客户端、配置、音频播放各自拥有更多独立测试和清晰公共接口。

届时可考虑：

```text
cmd/translator/       # 程序入口
internal/mimo/        # API 客户端
internal/config/      # 配置读写
internal/audio/       # TTS 音频处理
internal/ui/          # Fyne UI
```

## 安全注意事项

- 不要把真实 API key、私有 endpoint、个人配置文件提交到仓库。
- README 和示例统一使用 `YOUR_MIMO_API_KEY`、`YOUR_API_HOST` 这类占位符。
- 打包前如果改过默认配置，建议扫描源码和二进制确认没有嵌入敏感信息。
- 若历史提交曾包含 key，应立即轮换/作废该 key；仅修改当前文件不能清除 Git 历史中的泄露。

## 常见问题

### 设置页保存按钮看不到

设置页使用固定高度，目前高度为 `440`，并有测试覆盖保存按钮不超过设置页边界。如果新增设置项，应同步调整高度或改成可滚动布局。

### 点击播放没有声音

确认系统中至少有一个播放器可用：

- `ffplay`
- `paplay`
- `aplay`
- `xdg-open`

### 窗口置顶不生效

Linux + CGO 构建会通过 X11 `_NET_WM_STATE_ABOVE` 尝试置顶。如果当前桌面不是 X11，或窗口管理器不支持该协议，置顶可能失败。非 Linux 或无 CGO 构建会使用空实现，不会报错。
