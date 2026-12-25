#!/bin/zsh
# Cross-compiles standalone Windows 10/11 packages (x64 + arm64) directly from macOS/Linux (zero CGO, zero runtime dependencies).
set -euo pipefail
cd "$(dirname "$0")"

mkdir -p build
echo "==> Running headless Windows engine self-tests..."
(cd windows && go test -v ./...)

echo "==> Generating multi-res DeepSeek Whale Maid Windows icon (Moe.ico)..."
(cd windows && go run . --ico ../build/Moe.ico && go run . --sheet ../build/windows-preview-sheet.png)

package_win() {
  local arch="$1" label="$2"
  local stage="build/win-$label/Moe AI Cursor"
  rm -rf "build/win-$label"
  mkdir -p "$stage"

  echo "==> Embedding .ico & Per-Monitor-V2 High-DPI manifest for windows/$arch..."
  (
    cd windows
    rm -f rsrc_windows_amd64.syso rsrc_windows_arm64.syso
    go run github.com/akavel/rsrc@v0.10.2 -ico ../build/Moe.ico -manifest MoeAICursor.exe.manifest -arch "$arch" -o "rsrc_windows_${arch}.syso" || true
    CGO_ENABLED=0 GOOS=windows GOARCH="$arch" go build -trimpath -ldflags="-H=windowsgui -s -w" -o "../$stage/MoeAICursor.exe" .
    rm -f rsrc_windows_amd64.syso rsrc_windows_arm64.syso
  )

  cp -R Pets "$stage/"
  cp -R Sounds "$stage/"
  cp CREDITS.md "$stage/"
  cp -R ThirdPartyNotices "$stage/"
  cat > "$stage/使用说明-Windows.txt" <<'TXT'
Moe AI Cursor · 二次元 AI 娘鼠标指针伴侣 (Windows 10 / 11 免安装绿色版)
====================================================================

1. 启动方式
   解压整个文件夹后，直接双击运行 MoeAICursor.exe（无需安装任何运行库，无需管理员权限）。
   启动后会自动打开「角色工坊」，并在右下角系统托盘生成当前 AI 娘头像图标。

2. 全局快捷键与托盘操作
   • Ctrl + Alt + Shift + M ：随时随地一键开启 / 暂停指针替换（立即恢复系统默认箭头）。
   • 右键右下角托盘图标：快速切换 9 款内置 Q 版 AI 娘、投喂大白米饭碗/「区」字牌、开关音效、立即恢复默认光标或退出。
   • 双击右下角托盘图标：重新打开「角色工坊」设置界面。

3. 安全与零干扰设计
   • 仅替换标准箭头光标（OCR_NORMAL），遇到文本输入 I-Beam、网页链接手型、窗口缩放箭头时自动显示原生系统光标。
   • 程序退出、关机或按下快捷键暂停时，自动调用 SPI_SETCURSORS 完整还原 Windows 原有光标方案（也可在命令行执行 MoeAICursor.exe --restore-cursor 手动复位）。
   • 独立配置目录：%APPDATA%\Moe AI Cursor，支持一键导入社区 400+ 款 Codex Pet v2/v1 与 Petdex 角色包。
TXT

  (cd "build/win-$label" && zip -qr "../Moe-AI-Cursor-Windows-$label.zip" "Moe AI Cursor")
  echo "Built: build/Moe-AI-Cursor-Windows-$label.zip"
}

package_win "amd64" "x64"
package_win "arm64" "arm64"
