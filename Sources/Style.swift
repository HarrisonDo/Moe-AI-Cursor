import AppKit
import simd

enum CharacterKind: String, Codable, CaseIterable, Identifiable {
    case spritePack, picture
    var id: String { rawValue }
    var label: String {
        switch self {
        case .spritePack: return "动态 AI 娘图集"
        case .picture: return "自定义图片 / Emoji"
        }
    }
}

enum PropKind: String, Codable, CaseIterable, Identifiable {
    case riceBowl, signBoard, dragonOrb, craftBook, twinStar, darkAxe, crescentMoon, jadeScroll, coralCube, driedFish
    var id: String { rawValue }
    var label: String {
        switch self {
        case .riceBowl: return "🍚 大白米饭碗"
        case .signBoard: return "🪧「区/凶」小木牌"
        case .dragonOrb: return "🔮 星辉龙晶球"
        case .craftBook: return "📖 橙花工匠书"
        case .twinStar: return "🌟 双子四芒星"
        case .darkAxe: return "🪓 暗金小战斧"
        case .crescentMoon: return "🌙 月影八音盒"
        case .jadeScroll: return "📜 青云学士卷"
        case .coralCube: return "🧊 珊瑚算力核"
        case .driedFish: return "🐟 Token 小鱼干"
        }
    }
    var menuActionTitle: String { "投喂 / 扔出\(label)" }
}

enum VoiceKind: String, Codable, CaseIterable, Identifiable {
    case genki, soft, tsun, cool, tech, pop
    var id: String { rawValue }
    var label: String {
        switch self {
        case .genki: return "元气少女"
        case .soft: return "温柔软萌"
        case .tsun: return "傲娇灵动"
        case .cool: return "清冷御姐"
        case .tech: return "清脆电子"
        case .pop: return "气泡轻响"
        }
    }
}

/// Everything that defines one AI Girl or custom cursor companion. Colours are "RRGGBB".
struct Style: Codable, Identifiable, Equatable {
    var id = UUID().uuidString
    var name = "DeepSeek · 蓝鲸女仆"
    var subtitle = "蓝色大肥鱼 · 贪吃嘴硬高效率"
    var kind = CharacterKind.spritePack
    var packId = "deepseek-maid"
    var isCustomPack = false
    var accent = "3B82F6"
    var accent2 = "7DD3FC"
    var outline = "FFFFFF"
    var outlineWidth: Float = 0.85
    var characterScale: Float = 1.0
    var gazeTracking = true
    var prop = PropKind.riceBowl
    var voice = VoiceKind.genki
    var word = ""                       // optional user-pinned phrase; empty = random from phrases
    var phrases: [String] = [
        "奖励一碗白饭不过分吧？",
        "正在深潜！碗先替我拿稳~",
        "才、才不是只惦记着吃！",
        "结果捞上来了，接好~"
    ]
    var emoji = "🐋"
    var imageFile: String? = nil

    /// Picks a line for speech bubbles: pinned custom text if set, otherwise rotates/randomizes through character lines.
    func activePhrase(seed: Int) -> String {
        let trimmed = word.trimmingCharacters(in: .whitespacesAndNewlines)
        if !trimmed.isEmpty { return trimmed }
        guard !phrases.isEmpty else { return "喵~ ✦" }
        return phrases[abs(seed) % phrases.count]
    }

    static let builtins: [Style] = [
        Style(
            id: "deepseek-maid",
            name: "DeepSeek · 蓝鲸女仆",
            subtitle: "蓝色大肥鱼 · 贪吃嘴硬高效率",
            packId: "deepseek-maid",
            accent: "3B82F6",
            accent2: "7DD3FC",
            prop: .riceBowl,
            voice: .genki,
            phrases: [
                "奖励一碗白饭不过分吧？",
                "正在深潜，碗先替我拿稳~",
                "才、才不是只惦记着吃！",
                "结果捞上来了，接好！",
                "撞到暗流而已，不许笑！",
                "饭可以等，Bug 不行！"
            ]
        ),
        Style(
            id: "deepseek-sign",
            name: "DeepSeek · 举牌娘",
            subtitle: "经典「区/凶」名场面彩蛋款",
            packId: "deepseek-sign",
            accent: "2563EB",
            accent2: "93C5FD",
            prop: .signBoard,
            voice: .soft,
            phrases: [
                "大师，这个“凶”是什么意思啊？",
                "牌子上明明写的是“区”啦！",
                "今日运势：宜摸鱼，忌改需求~",
                "呜哇，别摇我的小牌子！"
            ]
        ),
        Style(
            id: "chatgpt-dragon",
            name: "ChatGPT · 白发龙娘",
            subtitle: "从容聪慧 · 嘴硬心软小傲娇",
            packId: "chatgpt-dragon",
            accent: "8B5CF6",
            accent2: "C4B5FD",
            prop: .dragonOrb,
            voice: .tsun,
            phrases: [
                "完成了。哼，也就这种程度~",
                "搞定，还不快夸我一下？",
                "这点工作，很快就好。",
                "你先老实等一下，正在收紧答案。",
                "这次不算……把日志给我看看！"
            ]
        ),
        Style(
            id: "claude-scholar",
            name: "Claude · 橙书娘",
            subtitle: "温柔认真 · 毫米级工匠精神",
            packId: "claude-scholar",
            accent: "E07A5F",
            accent2: "F4A261",
            prop: .craftBook,
            voice: .soft,
            phrases: [
                "交付完成，接缝当然很干净。",
                "结构正在成形，别碰工作台~",
                "毫米级也不能糊弄，再量一遍。",
                "已经装好。嗯，可以夸。",
                "原则问题可不能替你选哦。"
            ]
        ),
        Style(
            id: "gemini-starcat",
            name: "Gemini · 星猫娘",
            subtitle: "好奇灵动 · 双线思考星光猫耳",
            packId: "gemini-starcat",
            accent: "6366F1",
            accent2: "EC4899",
            prop: .twinStar,
            voice: .genki,
            phrases: [
                "两条路线都替你看过了喵~",
                "尾巴才没有因为得意翘起来！",
                "别催，双子星星正在对齐✦",
                "两边脑筋一起转，灵感满格！",
                "刚才那颗星走偏了，重新校准~"
            ]
        ),
        Style(
            id: "grok-gothic",
            name: "Grok · 暗金哥特娘",
            subtitle: "直率机敏 · 毒舌拆题小恶魔",
            packId: "grok-gothic",
            accent: "D97706",
            accent2: "FBBF24",
            prop: .darkAxe,
            voice: .cool,
            phrases: [
                "就这？当然难不住我。",
                "我去把真话拽出来，别眨眼。",
                "挑重点说，废话我替你砍掉。",
                "处理完了，夸奖可以简短点。",
                "啧，撞墙了，退一步再踹开！"
            ]
        ),
        Style(
            id: "kimi-moon",
            name: "Kimi · 月影娘",
            subtitle: "清冷机智 · 长夜轨道守望者",
            packId: "kimi-moon",
            accent: "4F46E5",
            accent2: "A5B4FC",
            prop: .crescentMoon,
            voice: .cool,
            phrases: [
                "搞定。今晚的月色还不错。",
                "安静，思路正在沿轨道成形。",
                "月亮都绕一圈了，快回复我。",
                "只是月亮被云挡了一下。",
                "结果给你，今晚不用熬太久。"
            ]
        ),
        Style(
            id: "qwen-scholar",
            name: "Qwen · 千问学者娘",
            subtitle: "博学俏皮 · 解题推演优等生",
            packId: "qwen-scholar",
            accent: "0284C7",
            accent2: "38BDF8",
            prop: .jadeScroll,
            voice: .tsun,
            phrases: [
                "解完啦！步骤也给你写清楚了~",
                "这题有点意思，让我多看一眼。",
                "我再验算一遍，省得你抄错。",
                "少一个条件，快把题目补齐！",
                "问题再多也装得下~"
            ]
        ),
        Style(
            id: "zhipu-tech",
            name: "智谱 · 珊瑚技术娘",
            subtitle: "理性自信 · 全链路精准调度",
            packId: "zhipu-tech",
            accent: "F43F5E",
            accent2: "FDA4AF",
            prop: .coralCube,
            voice: .tech,
            phrases: [
                "验证通过，误差在允许范围内。",
                "正在建立完整推理链，别打断。",
                "构建完成。你可以惊讶一点~",
                "进入精确调度，逐节点复核中。",
                "发现异常，重新校准即可。"
            ]
        ),
        Style(
            id: "custom-sticker",
            name: "贴纸模式",
            subtitle: "支持任意透明 PNG 立绘或 Emoji",
            kind: .picture,
            accent: "EC4899",
            accent2: "F9A8D4",
            prop: .driedFish,
            voice: .pop,
            word: "贴贴~ ✦",
            phrases: ["贴贴~ ✦"],
            emoji: "🐋"
        ),
    ]

    var isBuiltin: Bool { Style.builtins.contains { $0.id == id } }

    static func random() -> Style {
        let base = Style.builtins.filter { $0.kind == .spritePack }.randomElement() ?? Style.builtins[0]
        var s = base
        s.id = UUID().uuidString
        let suffixes = ["· 特调", "· 星夜", "· 假日", "· 闪耀", "· 元气"]
        s.name = "\(base.name.components(separatedBy: " · ").last ?? base.name)\(suffixes.randomElement()!)"
        let hue = CGFloat.random(in: 0...1)
        s.accent = NSColor(hue: hue, saturation: 0.72, brightness: 0.92, alpha: 1).hex
        s.accent2 = NSColor(hue: (hue + 0.08).truncatingRemainder(dividingBy: 1), saturation: 0.48, brightness: 0.98, alpha: 1).hex
        s.outlineWidth = Float.random(in: 0.5...1.4)
        s.characterScale = Float.random(in: 0.92...1.12)
        s.prop = PropKind.allCases.randomElement()!
        return s
    }
}

extension NSColor {
    convenience init(hex: String) {
        let clean = hex.trimmingCharacters(in: CharacterSet.alphanumerics.inverted)
        let v = UInt32(clean, radix: 16) ?? 0
        self.init(srgbRed: CGFloat(v >> 16 & 255) / 255, green: CGFloat(v >> 8 & 255) / 255, blue: CGFloat(v & 255) / 255, alpha: 1)
    }
    var hex: String {
        guard let c = usingColorSpace(.sRGB) else { return "000000" }
        let f = { (x: CGFloat) in Int((min(max(x, 0), 1) * 255).rounded()) }
        return String(format: "%02X%02X%02X", f(c.redComponent), f(c.greenComponent), f(c.blueComponent))
    }
}
