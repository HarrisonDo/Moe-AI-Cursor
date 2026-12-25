import SwiftUI
import UniformTypeIdentifiers

private let pageBG = Color(nsColor: NSColor(hex: "F1F4FA"))
private let cardBG = Color(nsColor: NSColor(hex: "FFFFFF"))

struct Pill: ButtonStyle {
    var on = false
    var accent = Color(nsColor: NSColor(hex: "3B82F6"))
    func makeBody(configuration c: Configuration) -> some View {
        c.label
            .font(.system(size: 12, weight: on ? .semibold : .medium))
            .lineLimit(1)
            .fixedSize()
            .padding(.horizontal, 11)
            .frame(height: 27)
            .background(Capsule().fill(on ? accent : (c.isPressed ? Color.black.opacity(0.09) : cardBG)))
            .foregroundStyle(on ? .white : .primary)
            .overlay(Capsule().strokeBorder(Color.black.opacity(on ? 0 : 0.07), lineWidth: 1))
            .contentShape(Capsule())
    }
}

/// Drives the interactive Studio preview stage.
final class Stage: ObservableObject {
    let anim = Animator()
    @Published var act = Act.idle
    @Published var showGuide = false
    var gait: Float { act == .run ? 2.6 : 1.5 }

    func play(_ a: Act) {
        act = a
        anim.idleSeconds = a == .gaze ? 0.1 : 2.0
        anim.play(a, restart: true)
    }
}

struct StageView: NSViewRepresentable {
    let stage: Stage, model: Model
    final class Host: NSView {
        let cat = CatView(frame: .zero)
        var link: CADisplayLink?, last: CFTimeInterval = 0, stage: Stage!, model: Model!
        override init(frame: NSRect) { super.init(frame: frame); addSubview(cat) }
        required init?(coder: NSCoder) { fatalError() }
        override func layout() { super.layout(); cat.frame = bounds }
        override func viewDidMoveToWindow() {
            link?.invalidate(); link = nil
            if window != nil {
                link = displayLink(target: self, selector: #selector(tick(_:)))
                link?.add(to: .main, forMode: .common)
            }
        }
        override func mouseDragged(with e: NSEvent) {
            let h = wrapAngle(stage.anim.heading - Float(e.deltaX) * 0.018)
            stage.anim.heading = h
            stage.anim.gazeHeading = h
            stage.anim.idleSeconds = 0.0
        }
        override func acceptsFirstMouse(for event: NSEvent?) -> Bool { true }
        override var mouseDownCanMoveWindow: Bool { false }
        @objc func tick(_ l: CADisplayLink) {
            let dt = last == 0 ? 1 / 60.0 : min(0.05, l.timestamp - last); last = l.timestamp
            stage.anim.gait = stage.gait
            stage.anim.idleSeconds += dt
            if stage.anim.finished { stage.anim.play(stage.act, restart: true) }
            stage.anim.step(Float(dt))
            cat.render(stage.anim, model.current, showGuide: stage.showGuide)
        }
    }
    func makeNSView(context: Context) -> Host {
        let h = Host(frame: .zero); h.stage = stage; h.model = model; return h
    }
    func updateNSView(_ v: Host, context: Context) {}
}

struct Flow: Layout {
    var gap: CGFloat = 6
    private func place(_ w: CGFloat, _ s: Subviews) -> (CGSize, [CGRect]) {
        var rows: [[(Int, CGSize)]] = [[]], x: CGFloat = 0
        for (i, v) in s.enumerated() {
            let z = v.sizeThatFits(.unspecified)
            if x + z.width > w, x > 0 { rows.append([]); x = 0 }
            rows[rows.count - 1].append((i, z))
            x += z.width + gap
        }
        var out = [CGRect](repeating: .zero, count: s.count), y: CGFloat = 0
        for r in rows {
            let total = r.reduce(0) { $0 + $1.1.width } + gap * CGFloat(max(0, r.count - 1))
            var px = (w - total) / 2
            let h = r.map(\.1.height).max() ?? 0
            for (i, z) in r {
                out[i] = CGRect(x: px, y: y, width: z.width, height: z.height)
                px += z.width + gap
            }
            y += h + gap
        }
        return (CGSize(width: w, height: max(0, y - gap)), out)
    }
    func sizeThatFits(proposal p: ProposedViewSize, subviews: Subviews, cache: inout ()) -> CGSize {
        place(p.width ?? 480, subviews).0
    }
    func placeSubviews(in b: CGRect, proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) {
        for (i, r) in place(b.width, subviews).1.enumerated() {
            subviews[i].place(at: CGPoint(x: b.minX + r.minX, y: b.minY + r.minY), proposal: .init(r.size))
        }
    }
}

enum Thumbs {
    private static var cache: [String: NSImage] = [:]
    static func invalidate() { cache.removeAll() }
    static func image(_ s: Style) -> NSImage {
        let key = "\(s.id)|\(s.packId)|\(s.kind.rawValue)|\(s.emoji)|\(s.imageFile ?? "")|\(s.outline)|\(Int(s.outlineWidth * 10))"
        if let i = cache[key] { return i }
        if cache.count > 160 { cache.removeAll() }
        let crop = CGRect(x: 48, y: 38, width: 144, height: 144)
        let i = Still.image(s, act: .idle, t: 0.05, idleSeconds: 2.5, scale: 1.5, crop: crop)
            .map { NSImage(cgImage: $0, size: NSSize(width: 72, height: 72)) } ?? NSImage()
        cache[key] = i
        return i
    }
}

struct Studio: View {
    @ObservedObject var model: Model
    @StateObject var stage = Stage()
    @State private var tab = CommandLine.arguments.contains("--cursortab") ? 1 : 0
    @State private var confirmDelete: Style?
    var onTossProp: (() -> Void)? = nil

    private var theme: Color { Color(nsColor: NSColor(hex: model.current.accent)) }

    var body: some View {
        VStack(spacing: 0) {
            header
            HStack(alignment: .top, spacing: 18) {
                stageColumn
                inspectorColumn
            }
            .padding(.horizontal, 20)
            gallery.padding(.top, 12)
        }
        .frame(minWidth: 920, minHeight: 720)
        .background(pageBG)
        .preferredColorScheme(.light)
        .tint(theme)
        .confirmationDialog("确定删除「\(confirmDelete?.name ?? "")」吗？", isPresented: Binding(get: { confirmDelete != nil }, set: { if !$0 { confirmDelete = nil } })) {
            Button("删除角色", role: .destructive) {
                if let s = confirmDelete { model.remove(s) }
                confirmDelete = nil
            }
        } message: { Text("删除后无法恢复（内置 9 款 AI 娘不受影响）。") }
    }

    private var header: some View {
        HStack(spacing: 10) {
            Image(nsImage: Still.head(model.current, px: 72).map { NSImage(cgImage: $0, size: NSSize(width: 34, height: 34)) } ?? NSImage())
                .accessibilityHidden(true)
            VStack(alignment: .leading, spacing: 1) {
                HStack(spacing: 8) {
                    Text("Moe AI Cursor").font(.system(size: 17, weight: .bold))
                    Text(model.current.name)
                        .font(.system(size: 11.5, weight: .semibold))
                        .padding(.horizontal, 8).padding(.vertical, 2)
                        .background(Capsule().fill(theme.opacity(0.15)))
                        .foregroundStyle(theme)
                }
                Text(model.current.subtitle)
                    .font(.system(size: 11))
                    .foregroundStyle(.secondary)
            }
            Spacer()
            if let onTossProp {
                Button(model.current.prop.menuActionTitle) { onTossProp() }
                    .buttonStyle(Pill(on: false, accent: theme))
                    .disabled(!model.enabled)
            }
            Toggle(isOn: $model.enabled) {
                Text(model.enabled ? "已开启" : "已暂停").font(.system(size: 13, weight: .semibold))
            }
            .toggleStyle(.switch)
            .tint(theme)
            .accessibilityLabel("启用 Moe AI Cursor")
        }
        .padding(.horizontal, 20).padding(.top, 14).padding(.bottom, 8)
    }

    private var stageColumn: some View {
        VStack(spacing: 10) {
            ZStack(alignment: .bottomTrailing) {
                ZStack {
                    RoundedRectangle(cornerRadius: 18)
                        .fill(
                            LinearGradient(
                                colors: [cardBG, theme.opacity(0.08)],
                                startPoint: .top,
                                endPoint: .bottom
                            )
                        )
                    Ellipse()
                        .fill(theme.opacity(0.10))
                        .frame(width: 280, height: 110)
                        .offset(y: 78)
                    StageView(stage: stage, model: model)
                        .frame(width: 440, height: 400)
                        .offset(y: -16)
                }
                .frame(maxWidth: .infinity)
                .frame(height: 332)
                .clipShape(RoundedRectangle(cornerRadius: 18))
                .overlay(RoundedRectangle(cornerRadius: 18).strokeBorder(Color.black.opacity(0.06), lineWidth: 1))

                HStack(spacing: 6) {
                    Text("左右拖动体验 16 方向追视").font(.system(size: 11)).foregroundStyle(.secondary)
                    Button("追视罗盘") { stage.showGuide.toggle() }
                        .buttonStyle(Pill(on: stage.showGuide, accent: theme))
                }
                .padding(10)
            }

            Flow {
                ForEach(Act.allCases) { a in
                    Button(a.label) {
                        stage.play(a)
                        model.sound(a)
                    }
                    .buttonStyle(Pill(on: stage.act == a, accent: theme))
                }
            }
        }
        .frame(maxWidth: .infinity)
    }

    private var inspectorColumn: some View {
        VStack(spacing: 10) {
            Picker("", selection: $tab) {
                Text("角色工坊").tag(0)
                Text("指针设置").tag(1)
                Text("关于与署名").tag(2)
            }
            .pickerStyle(.segmented)
            .labelsHidden()

            ScrollView {
                Group {
                    if tab == 0 {
                        StyleEditor(model: model, stage: stage)
                    } else if tab == 1 {
                        CursorSettings(model: model)
                    } else {
                        CreditsView()
                    }
                }
                .padding(14)
            }
            .background(RoundedRectangle(cornerRadius: 14).fill(cardBG))
            .overlay(RoundedRectangle(cornerRadius: 14).strokeBorder(Color.black.opacity(0.06), lineWidth: 1))
        }
        .frame(width: 332)
    }

    private var gallery: some View {
        VStack(alignment: .leading, spacing: 6) {
            HStack(spacing: 8) {
                Text("AI 娘角色库（\(model.all.count)）").font(.system(size: 13, weight: .bold))
                Spacer()
                Button("导入开源角色包…") { model.importPetPack() }.buttonStyle(Pill(accent: theme))
                Button("随机特调") { model.add(.random()) }.buttonStyle(Pill(accent: theme))
                Button("复制当前") { model.duplicate() }.buttonStyle(Pill(accent: theme))
                if !model.current.isBuiltin {
                    Button("删除") { confirmDelete = model.current }.buttonStyle(Pill(accent: theme))
                }
            }
            .padding(.horizontal, 20)

            ScrollViewReader { sc in
                ScrollView(.horizontal, showsIndicators: false) {
                    HStack(spacing: 9) {
                        ForEach(model.custom.reversed() + Style.builtins) { s in
                            let active = s.id == model.selected
                            let itemAccent = Color(nsColor: NSColor(hex: s.accent))
                            Button { model.selected = s.id } label: {
                                VStack(spacing: 3) {
                                    Image(nsImage: Thumbs.image(s))
                                        .frame(width: 84, height: 74)
                                    Text(s.name)
                                        .font(.system(size: 11, weight: active ? .bold : .medium))
                                        .lineLimit(1)
                                        .minimumScaleFactor(0.80)
                                        .frame(width: 102)
                                }
                                .padding(.vertical, 6).padding(.horizontal, 4)
                                .background(
                                    RoundedRectangle(cornerRadius: 12)
                                        .fill(active ? itemAccent.opacity(0.18) : cardBG)
                                )
                                .overlay(
                                    RoundedRectangle(cornerRadius: 12)
                                        .strokeBorder(active ? itemAccent : Color.black.opacity(0.06), lineWidth: active ? 2 : 1)
                                )
                                .contentShape(Rectangle())
                            }
                            .buttonStyle(.plain)
                            .id(s.id)
                            .accessibilityLabel(s.name)
                        }
                    }
                    .padding(.horizontal, 20).padding(.bottom, 16)
                }
                .onChange(of: model.selected) { _, n in
                    withAnimation { sc.scrollTo(n, anchor: .center) }
                }
            }
        }
    }
}

struct StyleEditor: View {
    @ObservedObject var model: Model
    @ObservedObject var stage: Stage

    private func bind<T>(_ k: WritableKeyPath<Style, T>) -> Binding<T> {
        Binding(get: { model.current[keyPath: k] }, set: { v in model.edit { $0[keyPath: k] = v } })
    }
    private func color(_ t: String, _ k: WritableKeyPath<Style, String>) -> some View {
        HStack {
            Text(t)
            Spacer()
            ColorPicker(t, selection: Binding(
                get: { Color(nsColor: NSColor(hex: model.current[keyPath: k])) },
                set: { c in let h = NSColor(c).hex; model.edit { $0[keyPath: k] = h } }
            ), supportsOpacity: false).labelsHidden()
        }
    }
    private func slider(_ t: String, _ k: WritableKeyPath<Style, Float>, _ r: ClosedRange<Float>) -> some View {
        HStack {
            Text(t).frame(width: 82, alignment: .leading)
            Slider(value: bind(k), in: r).accessibilityLabel(t)
        }
    }
    private func sectionTitle(_ t: String) -> some View {
        Text(t).font(.system(size: 12, weight: .bold)).padding(.top, 6)
    }

    var body: some View {
        let s = model.current
        let theme = Color(nsColor: NSColor(hex: s.accent))
        VStack(alignment: .leading, spacing: 9) {
            HStack { Text("角色名称"); TextField("名称", text: bind(\.name)).textFieldStyle(.roundedBorder) }
            HStack { Text("个性签名"); TextField("简介", text: bind(\.subtitle)).textFieldStyle(.roundedBorder) }
            if s.isBuiltin {
                Text("提示：修改任意参数会自动另存为你的专属副本，不会破坏内置预设。")
                    .font(.system(size: 11)).foregroundStyle(.secondary)
            }

            Picker("渲染模式", selection: bind(\.kind)) {
                ForEach(CharacterKind.allCases) { Text($0.label).tag($0) }
            }

            if s.kind == .picture {
                HStack {
                    Text("Emoji")
                    TextField("🐋", text: Binding(
                        get: { s.emoji },
                        set: { v in model.edit { $0.emoji = v.last.map(String.init) ?? ""; $0.imageFile = nil } }
                    ))
                    .textFieldStyle(.roundedBorder).frame(width: 58)
                    Spacer()
                    Button("表情面板") { NSApp.orderFrontCharacterPalette(nil) }
                }
                Button("选择本地透明 PNG / WebP 图片…") { model.choosePicture() }
            } else {
                Toggle("启用 16 方向鼠标追视", isOn: bind(\.gazeTracking))
                VStack(alignment: .leading, spacing: 6) {
                    HStack(spacing: 6) {
                        Button("导入 Codex/Petdex 包…") { model.importPetPack() }
                        Button("扫描 ~/.codex/pets") { model.scanCodexPets() }
                    }
                    .controlSize(.small)
                    if let msg = model.importStatus {
                        Text(msg).font(.system(size: 11)).foregroundStyle(theme)
                    }
                }
            }

            sectionTitle("体型与二次元贴纸描边")
            slider("体型缩放", \.characterScale, 0.75...1.35)
            color("描边颜色", \.outline)
            slider("描边粗细", \.outlineWidth, 0...1.8)

            sectionTitle("互动道具与音色")
            Picker("桌面投掷物", selection: bind(\.prop)) {
                ForEach(PropKind.allCases) { Text($0.label).tag($0) }
            }
            Picker("说话音色", selection: bind(\.voice)) {
                ForEach(VoiceKind.allCases) { Text($0.label).tag($0) }
            }
            color("主题主色", \.accent)
            color("光效副色", \.accent2)

            sectionTitle("漫画气泡台词")
            HStack {
                Text("自定义台词")
                TextField("留空则随机说角色语录", text: Binding(
                    get: { s.word },
                    set: { v in model.edit { $0.word = String(v.prefix(26)) } }
                ))
                .textFieldStyle(.roundedBorder)
            }
            HStack {
                Text("内置语录 \(s.phrases.count) 条").font(.system(size: 11)).foregroundStyle(.secondary)
                Spacer()
                Button("试听一句气泡台词") {
                    stage.play(.meow)
                    model.sound(.meow)
                }
                .controlSize(.small)
            }
        }
        .font(.system(size: 12.5))
        .frame(maxWidth: .infinity, alignment: .leading)
    }
}

struct CursorSettings: View {
    @ObservedObject var model: Model
    var body: some View {
        VStack(alignment: .leading, spacing: 11) {
            HStack { Text("指针大小").frame(width: 64, alignment: .leading); Slider(value: $model.size, in: 40...150) }
            HStack { Text("不透明度").frame(width: 64, alignment: .leading); Slider(value: $model.opacity, in: 0.3...1.0) }
            Divider()
            Toggle("隐藏系统默认黑色箭头", isOn: $model.hidePointer)
            Toggle("显示主题色点击定位圆点", isOn: $model.showDot).disabled(!model.hidePointer)
            Text("文本输入光标（I-Beam）、链接手型与窗口缩放光标会自动原样保留，写代码办公零干扰。")
                .font(.system(size: 11)).foregroundStyle(.secondary)
            Toggle("键盘打字时自动渐隐避让", isOn: $model.hideTyping)
            Toggle("长时间离开时自动打瞌睡", isOn: $model.naps)
            Divider()
            Toggle("启用软萌交互音效", isOn: Binding(get: { model.sounds }, set: { model.sounds = $0; model.sound(.meow) }))
            HStack {
                Text("音效音量").frame(width: 64, alignment: .leading)
                Slider(value: $model.soundVolume, in: 0.05...1.0) { if !$0 { model.sound(.meow) } }
            }.disabled(!model.sounds)
            Divider()
            Toggle("登录 macOS 时自动启动", isOn: Binding(get: { model.atLogin }, set: { model.atLogin = $0 }))
            if let e = model.loginError { Text(e).font(.system(size: 11)).foregroundStyle(.red) }
            Divider()
            Text("AI 娘鼠标动作一览").font(.system(size: 12, weight: .bold))
            Text("• 微移/停顿：16 方位实时转头看准星\n• 移动鼠标：左右自动迈步 / 加速小跑\n• 左键 / 右键：挥手星芒 / Q 弹小跳\n• 按住拖拽：切换认真干活姿态\n• 滚动滚轮：节奏跳跃\n• 轻摇鼠标：摸头贴贴飘爱心 + 语录气泡\n• 猛摇鼠标：摇到头晕眼花冒星星\n• 调节音量键：弹出角色专属中文台词")
                .font(.system(size: 11.5)).lineSpacing(3.5).foregroundStyle(.secondary)
            Text("全局快捷键：Control + Option + Command + M 随时一键开关（与原版 Cat Cursor 独立不冲突）。")
                .font(.system(size: 11.5, weight: .medium)).foregroundStyle(.primary)
        }
        .font(.system(size: 12.5))
        .toggleStyle(.checkbox)
        .frame(maxWidth: .infinity, alignment: .leading)
    }
}

struct CreditsView: View {
    var body: some View {
        VStack(alignment: .leading, spacing: 10) {
            Text("关于 Moe AI Cursor").font(.system(size: 13, weight: .bold))
            Text("本项目是基于开源项目 brocketdesign/cat-cursor 深度改造的纯二次元 AI 娘指针伴侣版本。")
                .font(.system(size: 12)).foregroundStyle(.secondary)

            Divider()
            Text("与原版完全隔离 · 互不干扰").font(.system(size: 12, weight: .bold))
            Text("• 独立 Bundle ID：local.moeaicursor\n• 独立配置目录：~/Library/Application Support/Moe AI Cursor\n• 独立全局热键：⌃⌥⌘M（原版为 ⌃⌥⌘C）\n• 已移除原版 3D 猫狗骨骼与着色器，专注二次元 Q 版动态精灵图集引擎。")
                .font(.system(size: 11.5)).lineSpacing(3).foregroundStyle(.secondary)

            Divider()
            Text("角色设定与开源图集致谢").font(.system(size: 12, weight: .bold))
            Text("• 指针跟随引擎上游：brocketdesign/cat-cursor\n• AI 娘社区原设致谢：上善无形（DeepSeek 鲸鱼娘原型「溟月」）、ZipZipPipe（蓝鲸女仆、白发龙娘等 AI 娘拟人设定）及 GenderSwapAI 社区图鉴\n• 内置 8 款 Q 版 AI 娘图集与语录：fywdy/chatgpt-chibi-pets（CC BY-NC 4.0）\n• DeepSeek 举「区/凶」牌图集：Chih-Kai-Wang/deepseek-girl-codex-pet（MIT）\n• 兼容格式：全面支持导入 Codex Pet v2/v1 与 Petdex 开源社区角色包。")
                .font(.system(size: 11.5)).lineSpacing(3).foregroundStyle(.secondary)

            Divider()
            Text("非官方同人声明").font(.system(size: 12, weight: .bold))
            Text("本软件收录的 AI 娘形象均为非商业社区同人二创（遵循 CC BY-NC-SA 4.0 / CC BY-NC 4.0 非商业署名共享），与 DeepSeek、OpenAI、Anthropic、Google、xAI、Moonshot、阿里巴巴、智谱 AI 等官方品牌无任何关联。")
                .font(.system(size: 11)).lineSpacing(2.5).foregroundStyle(.secondary)
        }
        .frame(maxWidth: .infinity, alignment: .leading)
    }
}
