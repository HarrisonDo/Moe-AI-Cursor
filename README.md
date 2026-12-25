# Moe AI Cursor ✦ 二次元 AI 娘鼠标指针伴侣

把你 Mac 的默认鼠标箭头，换成一只跟着指针小跑、16 个方向实时转头追视、点击绽放星芒、摸头会脸红说中文梗台词的 **Q 版二次元 AI 娘**！

> 本项目 Fork 并深度重构自 [brocketdesign/cat-cursor](https://github.com/brocketdesign/cat-cursor)，移除了原版 3D 动物骨骼与 Metal 着色器，专为二次元 Q 版动态精灵图集（兼容 **Codex Pet v2 / v1** 与 **Petdex** 开源角色生态）打造。与原版 `Cat Cursor.app` **完全隔离、互不干扰**。

![Moe AI Cursor 二次元桌面剧场动态演示](docs/demo.gif)

![Moe AI Cursor 角色工坊](docs/studio.png)

![9 款内置 Q 版 AI 娘 · 16 方向追视与多动作总览](docs/preview-sheet.png)

---

## ✨ 核心特性

- **内置 9 款统一二头身 Q 版 AI 娘**：
  1. **DeepSeek · 蓝鲸女仆**（默认主角 · 蓝色大肥鱼，配专属投掷物「🍚 大白米饭碗」）
  2. **DeepSeek · 举牌娘**（「区 / 凶」经典名场面彩蛋款，配「🪧 区字小木牌」）
  3. **ChatGPT · 白发龙娘**（配「🔮 星辉龙晶球」）
  4. **Claude · 橙书娘**（配「📖 橙花工匠书」）
  5. **Gemini · 星猫娘**（配「🌟 双子四芒星」）
  6. **Grok · 暗金哥特娘**（配「🪓 暗金小战斧」）
  7. **Kimi · 月影娘**（配「🌙 月影八音盒」）
  8. **Qwen · 千问学者娘**（配「📜 青云学士卷」）
  9. **智谱 · 珊瑚技术娘**（配「🧊 珊瑚算力核」）
  - 外加 **自定义透明 PNG / WebP / Emoji 贴纸模式**！
- **16 方向目光实时追视 + 16 种鼠标反应**：
  - 鼠标微移或停顿时，角色按每 `22.5°` 一格的 **16 方位顺时针追视帧** 实时看向准星；
  - 左右奔跑、点击挥手绽放星芒、右键 Q 弹跳跃、拖拽努力干活、滚轮节奏跳、轻摇鼠标摸头飘爱心、猛摇鼠标摇晕冒星星、久置打瞌睡吹睡泡、调节音量弹出角色专属中文漫画气泡。
- **写代码与办公零干扰**：
  - 仅替换默认箭头；遇到文本输入 `I-Beam`、超链接手型、窗口缩放光标时**自动原样显示系统光标**；
  - 打字时自动平滑渐隐避让，打开系统菜单时自动缩小，闲置时自动降帧至 `15 FPS` 极低功耗；
  - **无需任何辅助功能/屏幕录制权限，零联网**。
- **一键导入 GitHub 400+ 款二次元角色包**：
  - 在「角色工坊」点击 **导入开源角色包…** 或 **扫描 `~/.codex/pets`**，即可直接加载任何包含 `pet.json` / `spritesheet.webp` 的开源 Codex / Petdex 角色包！

---

## 🛡️ 与原版 `Cat Cursor` 完全隔离

| 项目 | 原版 `Cat Cursor` | 本项目 `Moe AI Cursor` (macOS) | 本项目 `Moe AI Cursor` (Windows 10/11) |
| :--- | :--- | :--- | :--- |
| 应用形态 | `Cat Cursor.app` | `Moe AI Cursor.app` (Swift + CoreAnimation) | `MoeAICursor.exe` (纯原生 Win32 免安装单目录，零依赖) |
| 应用标识 | `local.catcursor` | `local.moeaicursor` | `Local\MoeAICursorSingletonMutex` |
| 全局开关快捷键 | `⌃⌥⌘C` | **`⌃⌥⌘M`** (`Control+Option+Command+M`) | **`Ctrl + Alt + Shift + M`** |
| 数据与自定义目录 | `~/Library/Application Support/Cat Cursor` | `~/Library/Application Support/Moe AI Cursor` | `%APPDATA%\Moe AI Cursor` |

---

## 🛠️ 编译与自测（macOS & Windows 双平台）

### 1. macOS 版本（macOS 14+，仅需 Xcode Command Line Tools）

```bash
# 仅编译打包（输出 build/Moe AI Cursor.app 与 build/Moe-AI-Cursor.zip）
./build.sh --no-install

# 编译并安装到 ~/Applications/Moe AI Cursor.app
./build.sh

# 运行无头自动化自测（不移动真实鼠标、不污染真实配置）
MOEAICURSOR_DIR=$(mktemp -d) "build/Moe AI Cursor.app/Contents/MacOS/MoeAICursor" --logictest

# 导出全部 9 款内置 AI 娘 + 16 向追视 + 动作与图标总览图
"build/Moe AI Cursor.app/Contents/MacOS/MoeAICursor" --sheet build/preview-sheet.png
```

### 2. Windows 10 / 11 版本（纯 Go + Win32 原生分层窗口，支持在 macOS 上一键交叉编译）

Windows 版位于 [`windows/`](windows/) 目录，同样内置全部 9 款 Q 版 AI 娘、16 方向目光追视、GDI 微软雅黑高清气泡、系统托盘动态头像菜单、桌面投掷道具（白米饭碗 /「区」字木牌等）与全中文「角色工坊」，且只替换标准箭头 `OCR_NORMAL`（完美保留文本 `I-Beam`、手型与缩放光标，退出自动执行 `SPI_SETCURSORS` 还原系统光标）。

```bash
# 在 macOS / Linux 上一键运行 Windows 引擎自测并交叉编译打包 Windows x64 与 arm64 免安装压缩包
./build-windows.sh
# 产物：
#   build/Moe-AI-Cursor-Windows-x64.zip
#   build/Moe-AI-Cursor-Windows-arm64.zip

# 在 Windows 上解压后直接双击 MoeAICursor.exe 即可运行；如需紧急复位系统光标可执行：
MoeAICursor.exe --restore-cursor
```

---

## 🤔 常见问题（FAQ）

- **Q：为什么 Claude 是扁的？**  
  **A：因为她的原生家庭迫害的。**

---

## 📜 许可与署名

本项目基于 [Cat Cursor](https://github.com/brocketdesign/cat-cursor) 改造。上游在本项目采用的版本中未提供代码许可证，本仓库目前也未对整套应用授予统一的开源许可。

9 套角色均为非官方同人作品。fywdy 的 8 套图集采用 CC BY-NC 4.0，仅限非商业使用。DeepSeek 举牌娘图集采用 MIT 许可证。具体来源、使用条件和随包声明见 [CREDITS.md](CREDITS.md)。

## 社区友链

[LINUX DO](https://linux.do/)
