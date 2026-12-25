# CREDITS & NOTICE · 开源致谢与非官方同人声明

## 1. 上游工程致谢

- **[brocketdesign/cat-cursor](https://github.com/brocketdesign/cat-cursor)**
  - 本项目 `Moe AI Cursor` Fork 自 `brocketdesign/cat-cursor`，沿用了其 macOS 指针隐藏/语义光标透传框架（`Overlay`）与鼠标物理追逐状态机（`Follower`）。
  - 本分支已完全移除原版 3D 动物胶囊骨骼与 Metal SDF 着色器（`Rig.swift` / `Renderer.swift`），替换为纯 2D 二次元动态精灵图集引擎（`SpriteAtlas.swift`），并使用独立的应用名称、Bundle ID（`local.moeaicursor`）、全局热键（`⌃⌥⌘M`）与本地存储目录，不与原版产生任何冲突。

## 2. AI 娘角色原设与社区参考致谢

- **DeepSeek 鲸鱼娘（蓝色大肥鱼）原型设定**：
  - 初始原型「溟月」由 **上善无形** 创作（遵循 **CC BY-NC-SA 4.0**）。
  - 蓝鲸女仆装及多 AI 模型拟人化群像（白发龙娘、橙书娘、暗金哥特娘、月影女仆、千问学者、珊瑚技术娘等）设定主要由社区创作者 **ZipZipPipe** 及社区同人画师确立与推广。
  - Q 版角色设定参考自 **[Gender Swap AI · AI Gijinka 图鉴](https://genderswapai.com/zh-CN/ai-gijinka/deepseek)** 与社区资料库 **[TreapGoGo/deepseek-whale-girl](https://github.com/TreapGoGo/deepseek-whale-girl)**（MIT）。

## 3. 内置动态精灵图集与语录来源

1. **[fywdy/chatgpt-chibi-pets](https://github.com/fywdy/chatgpt-chibi-pets)**
   - 提供内置的 **8 套 Q 版 AI 模型娘 Codex v2 动态图集（`1536×2288`, 9 动作 + 16 方位注视）及中文性格语录**：
     - `deepseek-whale-maid-chibi-v4`（DeepSeek 蓝鲸女仆 Q 版）
     - `chatgpt-white-dragon-chibi-v5`（ChatGPT 白发龙娘 Q 版）
     - `claude-orange-scholar-chibi-v3`（Claude 橙书娘 Q 版）
     - `gemini-star-cat-chibi-v1`（Gemini 星猫娘 Q 版）
     - `grok-gothic-chibi-v1`（Grok 暗金哥特娘 Q 版）
     - `kimi-moon-maid-chibi-v2`（Kimi 月影娘 Q 版）
     - `qwen-chibi-scholar-v3`（Qwen 蓝发学者娘 Q 版）
     - `zhipu-chibi-tech-v2`（智谱 珊瑚技术娘 Q 版）
   - **许可协议**：代码工具采用 **MIT License**；角色图集资产采用 **[CC BY-NC 4.0](https://creativecommons.org/licenses/by-nc/4.0/)**（署名-非商业性使用 4.0 国际）。

2. **[Chih-Kai-Wang/deepseek-girl-codex-pet](https://github.com/Chih-Kai-Wang/deepseek-girl-codex-pet) / [dsh-deepseek-girl-pet](https://github.com/Chih-Kai-Wang/dsh-deepseek-girl-pet)**
   - 提供内置彩蛋角色 **DeepSeek 举牌娘（「区 / 凶」）** Codex v2 动态图集。
   - **许可协议**：**MIT License**。

3. **社区生态兼容致谢**：
   - Codex Pet v2 图集规范参考自 [legeling/awesome-codex-pet](https://github.com/legeling/awesome-codex-pet)（MIT）与 [crafter-station/petdex](https://github.com/crafter-station/petdex)（MIT）。

## 4. 非官方同人与非商用声明

- 本项目及内置角色资产**仅供个人学习、桌面美化与非商业同人交流使用**（衍生分发角色美术资产请遵守 **CC BY-NC-SA 4.0 / CC BY-NC 4.0** 协议并保留完整署名）。
- 本项目与 **DeepSeek、OpenAI（ChatGPT）、Anthropic（Claude）、Google（Gemini）、xAI（Grok）、Moonshot AI（Kimi）、阿里巴巴（Qwen）、智谱 AI（GLM）** 等公司或品牌**无任何官方关联、授权或背书**。角色名称中提及的模型名仅用于标识同人拟人化对象来源。
