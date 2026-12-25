# Moe AI Cursor · 许可、署名与非官方同人声明

## 1. 上游工程致谢

- **[brocketdesign/cat-cursor](https://github.com/brocketdesign/cat-cursor)**
  - 本项目采用的 [上游版本 42724147](https://github.com/brocketdesign/cat-cursor/tree/42724147e107a2d4d756f99a33a9127cf332d706) 未附代码许可证。涉及上游代码的修改和再分发权限仍需向权利人确认。本项目暂未为整套应用指定统一的代码许可证，以下第三方许可仅适用于相应组件。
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
   - 以上 8 套图集和 `pet.json` 与 [fywdy 发布的版本](https://github.com/fywdy/chatgpt-chibi-pets/tree/d5bbb27c79e5c08e8b8ab44d4023cd35a67418e2) 文件内容一致。本项目调整了存放目录，并将角色用于指针动画和演示图。
   - 美术资产采用 [CC BY-NC 4.0](ThirdPartyNotices/fywdy/LICENSE)，请保留署名和[原作者声明](ThirdPartyNotices/fywdy/NOTICE.md)，仅供非商业使用。JSON 工具产物适用 [MIT 许可证](ThirdPartyNotices/fywdy/LICENSE-MIT)。

2. **[Chih-Kai-Wang/deepseek-girl-codex-pet](https://github.com/Chih-Kai-Wang/deepseek-girl-codex-pet) / [dsh-deepseek-girl-pet](https://github.com/Chih-Kai-Wang/dsh-deepseek-girl-pet)**
   - 提供内置彩蛋角色 **DeepSeek 举牌娘（「区 / 凶」）** Codex v2 动态图集。
   - `Pets/deepseek-sign/spritesheet.webp` 与[原图集](https://github.com/Chih-Kai-Wang/deepseek-girl-codex-pet/tree/c1c8ccd58374ce1eae70797b3565ef4b2c5f9df2/pet)一致。本项目修改了 `pet.json` 的角色 ID、显示名称和描述。保留原作者 [MIT 许可证及版权声明](ThirdPartyNotices/deepseek-girl-codex-pet/LICENSE)。

3. **社区生态兼容致谢**：
   - Codex Pet v2 图集规范参考自 [legeling/awesome-codex-pet](https://github.com/legeling/awesome-codex-pet)（MIT）与 [crafter-station/petdex](https://github.com/crafter-station/petdex)（MIT）。

## 4. Windows 运行组件

Windows 版使用 Go 运行时和 `golang.org/x/image/webp` 解码器。二者的 [BSD 三条款许可和版权声明](ThirdPartyNotices/go/LICENSE) 一并随包提供。

## 5. 非官方同人声明

- 本项目面向个人桌面美化和非商业同人交流。分发包含角色的图集、截图或演示时，请按对应素材的许可保留署名和声明。
- 本项目与 **DeepSeek、OpenAI（ChatGPT）、Anthropic（Claude）、Google（Gemini）、xAI（Grok）、Moonshot AI（Kimi）、阿里巴巴（Qwen）、智谱 AI（GLM）** 等公司或品牌**无任何官方关联、授权或背书**。角色名称中提及的模型名仅用于标识同人拟人化对象来源。
