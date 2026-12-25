package main

import (
	"fmt"
	"image/color"
	"math"
	"math/rand"
	"strconv"
	"strings"
)

type CharacterKind string

const (
	KindSpritePack CharacterKind = "spritePack"
	KindPicture    CharacterKind = "picture"
)

type PropKind string

const (
	PropRiceBowl     PropKind = "riceBowl"
	PropSignBoard    PropKind = "signBoard"
	PropDragonOrb    PropKind = "dragonOrb"
	PropCraftBook    PropKind = "craftBook"
	PropTwinStar     PropKind = "twinStar"
	PropDarkAxe      PropKind = "darkAxe"
	PropCrescentMoon PropKind = "crescentMoon"
	PropJadeScroll   PropKind = "jadeScroll"
	PropCoralCube    PropKind = "coralCube"
	PropDriedFish    PropKind = "driedFish"
)

var AllProps = []PropKind{
	PropRiceBowl, PropSignBoard, PropDragonOrb, PropCraftBook, PropTwinStar,
	PropDarkAxe, PropCrescentMoon, PropJadeScroll, PropCoralCube, PropDriedFish,
}

func (p PropKind) Label() string {
	switch p {
	case PropRiceBowl:
		return "🍚 大白米饭碗"
	case PropSignBoard:
		return "🪧「区/凶」小木牌"
	case PropDragonOrb:
		return "🔮 星辉龙晶球"
	case PropCraftBook:
		return "📖 橙花工匠书"
	case PropTwinStar:
		return "🌟 双子四芒星"
	case PropDarkAxe:
		return "🪓 暗金小战斧"
	case PropCrescentMoon:
		return "🌙 月影八音盒"
	case PropJadeScroll:
		return "📜 青云学士卷"
	case PropCoralCube:
		return "🧊 珊瑚算力核"
	default:
		return "🐟 Token 小鱼干"
	}
}

func (p PropKind) MenuTitle() string {
	return "投喂 / 扔出 " + p.Label()
}

type VoiceKind string

const (
	VoiceGenki VoiceKind = "genki"
	VoiceSoft  VoiceKind = "soft"
	VoiceTsun  VoiceKind = "tsun"
	VoiceCool  VoiceKind = "cool"
	VoiceTech  VoiceKind = "tech"
	VoicePop   VoiceKind = "pop"
)

var AllVoices = []VoiceKind{VoiceGenki, VoiceSoft, VoiceTsun, VoiceCool, VoiceTech, VoicePop}

func (v VoiceKind) Label() string {
	switch v {
	case VoiceGenki:
		return "元气少女"
	case VoiceSoft:
		return "温柔软萌"
	case VoiceTsun:
		return "傲娇灵动"
	case VoiceCool:
		return "清冷御姐"
	case VoiceTech:
		return "清脆电子"
	default:
		return "气泡轻响"
	}
}

type Style struct {
	ID             string        `json:"id"`
	Name           string        `json:"name"`
	Subtitle       string        `json:"subtitle"`
	Kind           CharacterKind `json:"kind"`
	PackID         string        `json:"packId"`
	IsCustomPack   bool          `json:"isCustomPack"`
	Accent         string        `json:"accent"`
	Accent2        string        `json:"accent2"`
	Outline        string        `json:"outline"`
	OutlineWidth   float64       `json:"outlineWidth"`
	CharacterScale float64       `json:"characterScale"`
	GazeTracking   bool          `json:"gazeTracking"`
	Prop           PropKind      `json:"prop"`
	Voice          VoiceKind     `json:"voice"`
	Word           string        `json:"word"`
	Phrases        []string      `json:"phrases"`
	Emoji          string        `json:"emoji"`
	ImageFile      string        `json:"imageFile,omitempty"`
}

func (s Style) ActivePhrase(seed int) string {
	w := strings.TrimSpace(s.Word)
	if w != "" {
		return w
	}
	if len(s.Phrases) == 0 {
		return "来陪你啦~ ✦"
	}
	idx := seed % len(s.Phrases)
	if idx < 0 {
		idx = -idx
	}
	return s.Phrases[idx]
}

func (s Style) IsBuiltin() bool {
	for _, b := range BuiltinStyles {
		if b.ID == s.ID {
			return true
		}
	}
	return false
}

var BuiltinStyles = []Style{
	{
		ID: "deepseek-maid", Name: "DeepSeek · 蓝鲸女仆", Subtitle: "蓝色大肥鱼 · 贪吃嘴硬高效率",
		Kind: KindSpritePack, PackID: "deepseek-maid",
		Accent: "3B82F6", Accent2: "7DD3FC", Outline: "FFFFFF", OutlineWidth: 0.85, CharacterScale: 1.0, GazeTracking: true,
		Prop: PropRiceBowl, Voice: VoiceGenki, Emoji: "🐋",
		Phrases: []string{
			"奖励一碗白饭不过分吧？",
			"正在深潜，碗先替我拿稳~",
			"才、才不是只惦记着吃！",
			"结果捞上来了，接好！",
			"撞到暗流而已，不许笑！",
			"饭可以等，Bug 不行！",
		},
	},
	{
		ID: "deepseek-sign", Name: "DeepSeek · 举牌娘", Subtitle: "经典「区/凶」名场面彩蛋款",
		Kind: KindSpritePack, PackID: "deepseek-sign",
		Accent: "2563EB", Accent2: "93C5FD", Outline: "FFFFFF", OutlineWidth: 0.85, CharacterScale: 1.0, GazeTracking: true,
		Prop: PropSignBoard, Voice: VoiceSoft, Emoji: "🪧",
		Phrases: []string{
			"大师，这个“凶”是什么意思啊？",
			"牌子上明明写的是“区”啦！",
			"今日运势：宜摸鱼，忌改需求~",
			"呜哇，别摇我的小牌子！",
		},
	},
	{
		ID: "chatgpt-dragon", Name: "ChatGPT · 白发龙娘", Subtitle: "从容聪慧 · 嘴硬心软小傲娇",
		Kind: KindSpritePack, PackID: "chatgpt-dragon",
		Accent: "8B5CF6", Accent2: "C4B5FD", Outline: "FFFFFF", OutlineWidth: 0.85, CharacterScale: 1.0, GazeTracking: true,
		Prop: PropDragonOrb, Voice: VoiceTsun, Emoji: "🐉",
		Phrases: []string{
			"完成了。哼，也就这种程度~",
			"搞定，还不快夸我一下？",
			"这点工作，很快就好。",
			"你先老实等一下，正在收紧答案。",
			"这次不算……把日志给我看看！",
		},
	},
	{
		ID: "claude-scholar", Name: "Claude · 橙书娘", Subtitle: "温柔认真 · 毫米级工匠精神",
		Kind: KindSpritePack, PackID: "claude-scholar",
		Accent: "E07A5F", Accent2: "F4A261", Outline: "FFFFFF", OutlineWidth: 0.85, CharacterScale: 1.0, GazeTracking: true,
		Prop: PropCraftBook, Voice: VoiceSoft, Emoji: "📖",
		Phrases: []string{
			"交付完成，接缝当然很干净。",
			"结构正在成形，别碰工作台~",
			"毫米级也不能糊弄，再量一遍。",
			"已经装好。嗯，可以夸。",
			"原则问题可不能替你选哦。",
		},
	},
	{
		ID: "gemini-starcat", Name: "Gemini · 星猫娘", Subtitle: "好奇灵动 · 双线思考星光猫耳",
		Kind: KindSpritePack, PackID: "gemini-starcat",
		Accent: "6366F1", Accent2: "EC4899", Outline: "FFFFFF", OutlineWidth: 0.85, CharacterScale: 1.0, GazeTracking: true,
		Prop: PropTwinStar, Voice: VoiceGenki, Emoji: "🌟",
		Phrases: []string{
			"两条路线都替你看过了喵~",
			"尾巴才没有因为得意翘起来！",
			"别催，双子星星正在对齐✦",
			"两边脑筋一起转，灵感满格！",
			"刚才那颗星走偏了，重新校准~",
		},
	},
	{
		ID: "grok-gothic", Name: "Grok · 暗金哥特娘", Subtitle: "直率机敏 · 毒舌拆题小恶魔",
		Kind: KindSpritePack, PackID: "grok-gothic",
		Accent: "D97706", Accent2: "FBBF24", Outline: "FFFFFF", OutlineWidth: 0.85, CharacterScale: 1.0, GazeTracking: true,
		Prop: PropDarkAxe, Voice: VoiceCool, Emoji: "🪓",
		Phrases: []string{
			"就这？当然难不住我。",
			"我去把真话拽出来，别眨眼。",
			"挑重点说，废话我替你砍掉。",
			"处理完了，夸奖可以简短点。",
			"啧，撞墙了，退一步再踹开！",
		},
	},
	{
		ID: "kimi-moon", Name: "Kimi · 月影娘", Subtitle: "清冷机智 · 长夜轨道守望者",
		Kind: KindSpritePack, PackID: "kimi-moon",
		Accent: "4F46E5", Accent2: "A5B4FC", Outline: "FFFFFF", OutlineWidth: 0.85, CharacterScale: 1.0, GazeTracking: true,
		Prop: PropCrescentMoon, Voice: VoiceCool, Emoji: "🌙",
		Phrases: []string{
			"搞定。今晚的月色还不错。",
			"安静，思路正在沿轨道成形。",
			"月亮都绕一圈了，快回复我。",
			"只是月亮被云挡了一下。",
			"结果给你，今晚不用熬太久。",
		},
	},
	{
		ID: "qwen-scholar", Name: "Qwen · 千问学者娘", Subtitle: "博学俏皮 · 解题推演优等生",
		Kind: KindSpritePack, PackID: "qwen-scholar",
		Accent: "0284C7", Accent2: "38BDF8", Outline: "FFFFFF", OutlineWidth: 0.85, CharacterScale: 1.0, GazeTracking: true,
		Prop: PropJadeScroll, Voice: VoiceTsun, Emoji: "📜",
		Phrases: []string{
			"解完啦！步骤也给你写清楚了~",
			"这题有点意思，让我多看一眼。",
			"我再验算一遍，省得你抄错。",
			"少一个条件，快把题目补齐！",
			"问题再多也装得下~",
		},
	},
	{
		ID: "zhipu-tech", Name: "智谱 · 珊瑚技术娘", Subtitle: "理性自信 · 全链路精准调度",
		Kind: KindSpritePack, PackID: "zhipu-tech",
		Accent: "F43F5E", Accent2: "FDA4AF", Outline: "FFFFFF", OutlineWidth: 0.85, CharacterScale: 1.0, GazeTracking: true,
		Prop: PropCoralCube, Voice: VoiceTech, Emoji: "🧊",
		Phrases: []string{
			"验证通过，误差在允许范围内。",
			"正在建立完整推理链，别打断。",
			"构建完成。你可以惊讶一点~",
			"进入精确调度，逐节点复核中。",
			"发现异常，重新校准即可。",
		},
	},
	{
		ID: "custom-sticker", Name: "贴纸模式", Subtitle: "支持任意透明 PNG / WebP 立绘",
		Kind: KindPicture, PackID: "",
		Accent: "EC4899", Accent2: "F9A8D4", Outline: "FFFFFF", OutlineWidth: 0.9, CharacterScale: 1.0, GazeTracking: false,
		Prop: PropDriedFish, Voice: VoicePop, Word: "贴贴~ ✦", Phrases: []string{"贴贴~ ✦"}, Emoji: "🐋",
	},
}

func RandomStyle() Style {
	var packs []Style
	for _, b := range BuiltinStyles {
		if b.Kind == KindSpritePack {
			packs = append(packs, b)
		}
	}
	base := packs[rand.Intn(len(packs))]
	suffixes := []string{"· 特调", "· 星夜", "· 假日", "· 闪耀", "· 元气"}
	parts := strings.Split(base.Name, " · ")
	short := parts[len(parts)-1]
	h := rand.Float64()
	base.ID = fmt.Sprintf("custom-%08x", rand.Uint32())
	base.Name = short + suffixes[rand.Intn(len(suffixes))]
	base.Accent = hsvToHex(h, 0.72, 0.92)
	base.Accent2 = hsvToHex(math.Mod(h+0.08, 1.0), 0.48, 0.98)
	base.OutlineWidth = 0.5 + rand.Float64()*0.9
	base.CharacterScale = 0.92 + rand.Float64()*0.20
	base.Prop = AllProps[rand.Intn(len(AllProps))]
	return base
}

func ParseHexColor(hexStr string) color.NRGBA {
	clean := strings.TrimPrefix(strings.TrimSpace(hexStr), "#")
	if len(clean) != 6 {
		return color.NRGBA{R: 59, G: 130, B: 246, A: 255}
	}
	v, err := strconv.ParseUint(clean, 16, 32)
	if err != nil {
		return color.NRGBA{R: 59, G: 130, B: 246, A: 255}
	}
	return color.NRGBA{
		R: uint8((v >> 16) & 0xFF),
		G: uint8((v >> 8) & 0xFF),
		B: uint8(v & 0xFF),
		A: 255,
	}
}

func hsvToHex(h, s, v float64) string {
	h = math.Mod(h, 1.0)
	if h < 0 {
		h += 1.0
	}
	i := int(h * 6)
	f := h*6 - float64(i)
	p := v * (1 - s)
	q := v * (1 - f*s)
	t := v * (1 - (1-f)*s)
	var r, g, b float64
	switch i % 6 {
	case 0:
		r, g, b = v, t, p
	case 1:
		r, g, b = q, v, p
	case 2:
		r, g, b = p, v, t
	case 3:
		r, g, b = p, q, v
	case 4:
		r, g, b = t, p, v
	case 5:
		r, g, b = v, p, q
	}
	return fmt.Sprintf("%02X%02X%02X", int(math.Round(r*255)), int(math.Round(g*255)), int(math.Round(b*255)))
}
