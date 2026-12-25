import AppKit
import Foundation

/// Procedural 60fps 1280x720 anime desktop promo renderer using the real Moe AI Cursor engine.
/// Writes raw RGBA frames to stdout so ffmpeg can encode 1080p/720p H.264 MP4 and palette-optimized GIF directly.
@main
enum PromoDirector {
    static func main() { run() }
    static let W = 1280
    static let H = 720
    static let FPS = 60
    static let duration = 16.0
    static let totalFrames = Int(duration * Double(FPS))

    struct TrailPoint {
        var p: CGPoint
        var color: NSColor
    }

    static func run() {
        let dt = 1.0 / Double(FPS)
        guard let ctx = CGContext(
            data: nil, width: W, height: H, bitsPerComponent: 8, bytesPerRow: W * 4,
            space: CGColorSpace(name: CGColorSpace.sRGB)!,
            bitmapInfo: CGImageAlphaInfo.premultipliedLast.rawValue
        ), let rawPtr = ctx.data else {
            fputs("Failed to allocate CGContext\n", stderr)
            exit(1)
        }
        ctx.interpolationQuality = .high

        let styles = Style.builtins.filter { $0.kind == .spritePack }
        func style(_ id: String) -> Style { styles.first { $0.id == id } ?? styles[0] }

        let dsMaid = style("deepseek-maid")
        let dsSign = style("deepseek-sign")
        let gpt = style("chatgpt-dragon")
        let claude = style("claude-scholar")
        let gemini = style("gemini-starcat")
        let grok = style("grok-gothic")

        // Pre-warm all 9 sprite atlases
        for s in styles { _ = SpriteAtlas.load(for: s) }

        let follower = Follower()
        follower.size = 1.38
        follower.jump(to: CGPoint(x: 420, y: 360))

        // Secondary actors for Scene 2 cameo & Scene 4 9-character grand finale
        let signAnim = Animator()
        let paradeAnims: [Animator] = styles.enumerated().map { idx, _ in
            let a = Animator()
            let acts: [Act] = [.meow, .wavingOrIdle(idx), .idle, .drag, .rightPaw, .run, .sit, .sleep, .loading]
            a.play(acts[idx % acts.count], restart: true)
            a.heading = idx == 5 ? 0.0 : -2.2
            a.gait = 2.2
            a.seek(Float(idx) * 0.23)
            return a
        }

        var trail: [TrailPoint] = []
        var morphBurstAt: Double = -10
        var morphBurstPos = CGPoint(x: 640, y: 360)
        var morphBurstColor = NSColor(hex: dsMaid.accent)
        var lastStyleId = dsMaid.id

        // Bouncing rice bowl state in Scene 2
        var ricePos = CGPoint(x: 310, y: 420)
        var riceVel = CGVector(dx: 320, dy: 210)
        var riceSpin: CGFloat = 0

        let outHandle = FileHandle.standardOutput
        let byteCount = W * H * 4

        for frameIdx in 0..<totalFrames {
            let t = Double(frameIdx) * dt

            // Choose active style & scripted mouse sample
            var activeStyle = dsMaid
            var showCompass = false
            var sample = MouseSample()
            var subtitle = ""
            var sceneTag = ""

            if t < 3.8 {
                activeStyle = dsMaid
                sceneTag = "SCENE 01 · 16 方向目光追视 & 灵敏追逐点击"
                subtitle = "✦ 16 方位顺时针转头追视准星  ·  移动自动小跑跟手  ·  文本/手型光标自动原样保留"
                if t < 1.85 {
                    showCompass = true
                    let ang = .pi * 0.75 - (t / 1.85) * 2.0 * .pi
                    sample.p = CGPoint(x: 420 + 125 * cos(ang), y: 285 + 78 * sin(ang))
                } else if t < 2.75 {
                    let u = smooth01((t - 1.85) / 0.80)
                    sample.p = CGPoint(x: mix(508, 885, u), y: mix(340, 295, u))
                } else {
                    sample.p = CGPoint(x: 885, y: 295)
                    if frameIdx == Int(2.78 * Double(FPS)) { sample.leftClicks = 1 }
                    sample.left = t >= 2.78 && t < 2.95
                }
            } else if t < 7.8 {
                activeStyle = dsMaid
                sceneTag = "SCENE 02 · 摸头贴贴气泡 · 桌面投喂白米饭 · 举「区」牌摇晕彩蛋"
                subtitle = "♥ 轻摇鼠标摸头飘心说台词  ·  猛摇晕头冒金星  ·  10 款角色专属桌面弹跳小道具"
                if t < 5.6 {
                    // Gentle patting oscillation triggers Follower's .purr + speech bubble!
                    let osc = sin((t - 3.8) * 2 * .pi * 3.4) * 38
                    let u = smooth01(min(1, (t - 3.8) / 0.45))
                    sample.p = CGPoint(x: mix(885, 415, u) + osc * u, y: mix(295, 262, u))
                } else {
                    sample.p = CGPoint(x: 415, y: 262)
                }

                // Step bouncing rice bowl inside window bounds (170..1110, 150..565)
                ricePos.x += riceVel.dx * dt
                ricePos.y += riceVel.dy * dt
                riceSpin -= riceVel.dx * dt * 0.025
                if ricePos.x < 210 { ricePos.x = 210; riceVel.dx = abs(riceVel.dx) }
                if ricePos.x > 1060 { ricePos.x = 1060; riceVel.dx = -abs(riceVel.dx) }
                if ricePos.y < 185 { ricePos.y = 185; riceVel.dy = abs(riceVel.dy) }
                if ricePos.y > 530 { ricePos.y = 530; riceVel.dy = -abs(riceVel.dy) }

                // Secondary actor: DeepSeek Sign Girl cameo on the right side
                if t < 6.45 {
                    signAnim.play(.idle)
                    signAnim.idleSeconds = 2.5
                } else {
                    signAnim.play(.fall)
                }
                signAnim.step(Float(dt))
            } else if t < 11.8 {
                sceneTag = "SCENE 03 · 多 AI 娘无缝切换 · 专属主题光效与傲娇语录"
                subtitle = "✨ 内置 9 款 Q 版 AI 娘  ·  支持一键导入 GitHub 400+ 款 Codex / Petdex 开源角色包"
                let subT = t - 7.8
                let idx = min(3, Int(subT / 1.0))
                let localT = subT - Double(idx) * 1.0
                let relay = [gpt, claude, gemini, grok]
                activeStyle = relay[idx]
                let cardCenters: [CGPoint] = [
                    CGPoint(x: 302, y: 268),
                    CGPoint(x: 527, y: 274),
                    CGPoint(x: 752, y: 268),
                    CGPoint(x: 977, y: 274)
                ]
                let prevPt = idx == 0 ? CGPoint(x: 225, y: 268) : cardCenters[idx - 1]
                let curPt = cardCenters[idx]
                let moveU = smooth01(min(1, localT / 0.36))
                sample.p = CGPoint(x: mix(prevPt.x, curPt.x, moveU), y: mix(prevPt.y, curPt.y, moveU))
                if abs(localT - 0.38) < dt * 0.6 {
                    if idx == 2 {
                        sample.rightClicks = 1
                    } else {
                        sample.volume = 0.85
                    }
                }
                if idx == 1 && localT > 0.42 && localT < 0.85 {
                    sample.left = true
                    sample.p.x += (localT - 0.42) * 85
                }
            } else {
                activeStyle = dsMaid
                sceneTag = "SCENE 04 · 九大内置 AI 娘全员集结 · macOS & Windows 双端原生"
                subtitle = "🚀 零权限 · 零联网 · 极低功耗  |  macOS (⌃⌥⌘M)  &  Windows 10/11 免安装绿色版 (Ctrl+Alt+Shift+M)"
                let u = (t - 11.8) / 4.2
                sample.p = CGPoint(
                    x: 640 + cos(u * 2 * .pi) * 440,
                    y: 330 + sin(u * 2 * .pi) * 115
                )
            }

            if activeStyle.id != lastStyleId {
                lastStyleId = activeStyle.id
                morphBurstAt = t
                morphBurstPos = follower.pos
                morphBurstColor = NSColor(hex: activeStyle.accent)
            }

            follower.size = t >= 11.8 ? 1.05 : 1.38
            follower.step(dt, sample)

            trail.append(TrailPoint(p: sample.p, color: NSColor(hex: activeStyle.accent)))
            if trail.count > 16 { trail.removeFirst(trail.count - 16) }

            // ==================== RENDER FRAME ====================
            drawWallpaper(ctx, t: t, style: activeStyle)
            drawTopBar(ctx, sceneTag: sceneTag, style: activeStyle)

            if t < 11.8 {
                drawWorkspaceWindow(ctx, t: t, style: activeStyle)
            }

            if t < 3.8 {
                drawScene1Widgets(ctx, t: t, style: activeStyle)
            } else if t < 7.8 {
                drawScene2Widgets(ctx, t: t, ricePos: ricePos, riceSpin: riceSpin, signAnim: signAnim, signStyle: dsSign)
            } else if t < 11.8 {
                drawScene3Cards(ctx, t: t, styles: [gpt, claude, gemini, grok])
            } else {
                drawScene4GrandParade(ctx, t: t, dt: Float(dt), styles: styles, anims: paradeAnims)
            }

            // Morph star burst when switching AI girls
            let burstAge = t - morphBurstAt
            if burstAge >= 0 && burstAge < 0.55 {
                drawMorphBurst(ctx, at: morphBurstPos, progress: CGFloat(burstAge / 0.55), color: morphBurstColor)
            }

            // Live Follower AI Girl + real Effects (hidden during Scene 4 where all 9 AI girls are already on stage)
            if t < 11.8 {
                drawCharacter(ctx, anim: follower.anim, style: activeStyle, feet: follower.pos, scale: follower.size * follower.shrink, showGuide: showCompass)
            }

            // Comet trail & glowing precision cursor hotspot dot
            drawCursorTrailAndDot(ctx, trail: trail, pointer: sample.p, clicking: sample.left || sample.leftClicks > 0 || sample.rightClicks > 0, accent: NSColor(hex: activeStyle.accent))

            // Bottom anime subtitle bar
            drawSubtitlePill(ctx, text: subtitle, accent: NSColor(hex: activeStyle.accent))

            // Seamless loop cross-fade at final 0.3s
            if t > duration - 0.30 {
                let a = CGFloat((t - (duration - 0.30)) / 0.30) * 0.25
                ctx.setFillColor(NSColor(hex: "EEF3FF").withAlphaComponent(a).cgColor)
                ctx.fill(CGRect(x: 0, y: 0, width: W, height: H))
            }

            let data = Data(bytesNoCopy: rawPtr, count: byteCount, deallocator: .none)
            try? outHandle.write(contentsOf: data)
        }
    }

    private static func mix(_ a: CGFloat, _ b: CGFloat, _ t: CGFloat) -> CGFloat { a + (b - a) * t }
    private static func smooth01(_ x: Double) -> CGFloat {
        let t = CGFloat(min(max(x, 0), 1))
        return t * t * (3 - 2 * t)
    }

    // MARK: - Scene Drawing Helpers

    private static func drawCharacter(_ c: CGContext, anim: Animator, style: Style, feet: CGPoint, scale: CGFloat, showGuide: Bool) {
        let p = CharacterLayout.compute(anim, style)
        c.saveGState()
        c.translateBy(x: feet.x - CGFloat(originU.x) * scale, y: feet.y - CGFloat(originU.y) * scale)
        c.scaleBy(x: scale, y: scale)

        c.setFillColor(NSColor(white: 0, alpha: 0.15).cgColor)
        c.fillEllipse(in: p.shadowRect)

        if let g = p.image {
            c.saveGState()
            c.translateBy(x: p.position.x, y: p.position.y)
            c.rotate(by: p.rotation)
            c.scaleBy(x: p.scaleX, y: p.scaleY)
            let r = CGRect(x: -p.anchor.x * p.size.width, y: -p.anchor.y * p.size.height, width: p.size.width, height: p.size.height)
            c.draw(g, in: r)
            c.restoreGState()
        }
        Effects.draw(c, anim, p, style, showGuide: showGuide)
        c.restoreGState()
    }

    private static func drawWallpaper(_ c: CGContext, t: Double, style: Style) {
        let acc1 = NSColor(hex: style.accent)
        let acc2 = NSColor(hex: style.accent2)
        let topCol = blendColor(NSColor(hex: "E8F0FE"), acc2, 0.22)
        let botCol = blendColor(NSColor(hex: "F6F3FF"), acc1, 0.14)
        if let g = CGGradient(colorsSpace: CGColorSpace(name: CGColorSpace.sRGB), colors: [botCol.cgColor, topCol.cgColor] as CFArray, locations: [0, 1]) {
            c.drawLinearGradient(g, start: CGPoint(x: 0, y: 0), end: CGPoint(x: CGFloat(W), y: CGFloat(H)), options: [])
        }

        // Soft drifting pastel bokeh orbs
        for i in 0..<8 {
            let fi = Double(i)
            let x = CGFloat(120 + (i * 157) % 1080) + CGFloat(sin(t * 0.7 + fi * 1.3)) * 28
            let y = CGFloat(90 + (i * 193) % 540) + CGFloat(cos(t * 0.6 + fi * 0.9)) * 22
            let r = CGFloat(55 + (i % 3) * 34)
            let col = (i % 2 == 0 ? acc1 : acc2).withAlphaComponent(0.08)
            c.setFillColor(col.cgColor)
            c.fillEllipse(in: CGRect(x: x - r, y: y - r, width: r * 2, height: r * 2))
        }

        // Subtle anime dot matrix & twinkling 4-point stars
        for i in 0..<14 {
            let fi = Double(i)
            let pulse = CGFloat(0.35 + 0.65 * abs(sin(t * 1.9 + fi * 0.8)))
            let sx = CGFloat(70 + (i * 97) % 1140)
            let sy = CGFloat(80 + (i * 137) % 580)
            drawMiniStar(c, at: CGPoint(x: sx, y: sy), r: 5.5 * pulse, color: acc1.withAlphaComponent(0.28 * pulse))
        }
    }

    private static func drawTopBar(_ c: CGContext, sceneTag: String, style: Style) {
        let bar = CGRect(x: 36, y: 658, width: 1208, height: 42)
        fillRounded(c, bar, radius: 14, fill: NSColor(white: 1, alpha: 0.82), stroke: NSColor(white: 1, alpha: 0.95), lineWidth: 1.5, shadow: 0.06)

        let acc = NSColor(hex: style.accent)
        drawText(c, "✦ Moe AI Cursor", at: CGPoint(x: 58, y: 679), size: 16, weight: .bold, color: NSColor(hex: "1E293B"), alignLeft: true)
        drawText(c, sceneTag, at: CGPoint(x: 232, y: 679), size: 13, weight: .semibold, color: acc, alignLeft: true)

        let pill = CGRect(x: 980, y: 666, width: 248, height: 26)
        fillRounded(c, pill, radius: 13, fill: acc.withAlphaComponent(0.14), stroke: acc.withAlphaComponent(0.35), lineWidth: 1)
        drawText(c, "当前角色：\(style.name)", at: CGPoint(x: pill.midX, y: pill.midY), size: 12, weight: .semibold, color: acc, alignLeft: false)
    }

    private static func drawWorkspaceWindow(_ c: CGContext, t: Double, style: Style) {
        let win = CGRect(x: 130, y: 112, width: 1020, height: 516)
        fillRounded(c, win, radius: 22, fill: NSColor(white: 1, alpha: 0.88), stroke: NSColor(white: 1, alpha: 0.98), lineWidth: 2, shadow: 0.10)

        // Window header strip & macOS traffic lights
        let headerSepY: CGFloat = 584
        c.setStrokeColor(NSColor(hex: "E2E8F0").cgColor)
        c.setLineWidth(1)
        c.move(to: CGPoint(x: win.minX + 16, y: headerSepY))
        c.addLine(to: CGPoint(x: win.maxX - 16, y: headerSepY))
        c.strokePath()

        let dots: [(CGFloat, String)] = [(158, "FF5F57"), (178, "FEBC2E"), (198, "28C840")]
        for (dx, hex) in dots {
            c.setFillColor(NSColor(hex: hex).cgColor)
            c.fillEllipse(in: CGRect(x: dx - 6, y: 600, width: 12, height: 12))
        }
        drawText(c, "AI Studio · 写代码与日常办公实景演示", at: CGPoint(x: 640, y: 606), size: 12.5, weight: .medium, color: NSColor(hex: "64748B"), alignLeft: false)
    }

    private static func drawScene1Widgets(_ c: CGContext, t: Double, style: Style) {
        let acc = NSColor(hex: style.accent)
        // Left zone: 16-Direction Gaze Radar showcase card
        let radarCard = CGRect(x: 175, y: 160, width: 490, height: 390)
        fillRounded(c, radarCard, radius: 16, fill: NSColor(hex: "F8FAFF"), stroke: acc.withAlphaComponent(0.20), lineWidth: 1.5)
        drawText(c, "16 方向顺时针目光追视 (每 22.5° 一格)", at: CGPoint(x: radarCard.midX, y: 516), size: 14, weight: .bold, color: NSColor(hex: "334155"), alignLeft: false)
        drawText(c, "微移指针时实时转头看向准星，停稳后自动切回呼吸眨眼待机", at: CGPoint(x: radarCard.midX, y: 492), size: 11.5, weight: .regular, color: NSColor(hex: "64748B"), alignLeft: false)

        // Right zone: Code card + Interactive Build Button
        let codeCard = CGRect(x: 695, y: 215, width: 410, height: 335)
        fillRounded(c, codeCard, radius: 16, fill: NSColor(hex: "0F172A"), stroke: NSColor(hex: "334155"), lineWidth: 1.5)
        let lines: [(String, String, CGFloat)] = [
            ("// Moe AI Cursor · 零权限系统级指针替换", "64748B", 510),
            ("let girl = Style.deepseekWhaleMaid", "7DD3FC", 482),
            ("overlay.replaceArrowOnly(keepIBeam: true)", "C4B5FD", 454),
            ("follower.track16Directions(fps: 60)", "86EFAC", 426),
        ]
        for (txt, col, ly) in lines {
            drawText(c, txt, at: CGPoint(x: 722, y: ly), size: 13, weight: .medium, color: NSColor(hex: col), alignLeft: true)
        }

        let clicked = t >= 2.78
        let pressSquish: CGFloat = (t >= 2.78 && t < 2.94) ? 0.95 : 1.0
        let btnW: CGFloat = 250 * pressSquish, btnH: CGFloat = 48 * pressSquish
        let btnRect = CGRect(x: 885 - btnW * 0.5, y: 295 - btnH * 0.5, width: btnW, height: btnH)
        let btnCol = clicked ? NSColor(hex: "10B981") : acc
        fillRounded(c, btnRect, radius: 14, fill: btnCol, stroke: .white, lineWidth: 2, shadow: 0.16)
        let btnLabel = clicked ? "✓ 编译通过 · 绽放星芒！" : "▶ 点击运行 DeepSeek 任务"
        drawText(c, btnLabel, at: CGPoint(x: btnRect.midX, y: btnRect.midY), size: 14, weight: .bold, color: .white, alignLeft: false)
    }

    private static func drawScene2Widgets(_ c: CGContext, t: Double, ricePos: CGPoint, riceSpin: CGFloat, signAnim: Animator, signStyle: Style) {
        let leftCard = CGRect(x: 175, y: 160, width: 475, height: 385)
        fillRounded(c, leftCard, radius: 16, fill: NSColor(hex: "F0F7FF"), stroke: NSColor(hex: "93C5FD"), lineWidth: 1.5)
        drawText(c, "轻摇鼠标 = 摸头贴贴 ♥", at: CGPoint(x: leftCard.midX, y: 512), size: 15, weight: .bold, color: NSColor(hex: "1D4ED8"), alignLeft: false)
        drawText(c, "触发专属傲娇中文气泡 + 桌面可拖拽弹跳白米饭碗", at: CGPoint(x: leftCard.midX, y: 486), size: 11.5, weight: .medium, color: NSColor(hex: "64748B"), alignLeft: false)

        let rightCard = CGRect(x: 675, y: 160, width: 430, height: 385)
        fillRounded(c, rightCard, radius: 16, fill: NSColor(hex: "FFFBEB"), stroke: NSColor(hex: "FCD34D"), lineWidth: 1.5)
        let rightTitle = t < 6.45 ? "彩蛋款：DeepSeek 举「区/凶」牌娘" : "猛摇鼠标 = 摇到头晕冒金星 ✦"
        drawText(c, rightTitle, at: CGPoint(x: rightCard.midX, y: 512), size: 15, weight: .bold, color: NSColor(hex: "B45309"), alignLeft: false)
        drawText(c, "“大师，这个‘凶’是什么意思啊？”", at: CGPoint(x: rightCard.midX, y: 486), size: 12, weight: .medium, color: NSColor(hex: "78350F"), alignLeft: false)

        // Draw DeepSeek Sign Girl cameo inside right card
        drawCharacter(c, anim: signAnim, style: signStyle, feet: CGPoint(x: 890, y: 245), scale: 1.38, showGuide: false)

        // Draw bouncing Rice Bowl prop toy
        drawRiceBowlProp(c, at: ricePos, spin: riceSpin)
    }

    private static func drawRiceBowlProp(_ c: CGContext, at p: CGPoint, spin: CGFloat) {
        c.setFillColor(NSColor(white: 0, alpha: 0.14).cgColor)
        c.fillEllipse(in: CGRect(x: p.x - 22, y: p.y - 31, width: 44, height: 12))
        c.saveGState()
        c.translateBy(x: p.x, y: p.y)
        c.rotate(by: spin)
        let r: CGFloat = 24
        c.setFillColor(NSColor.white.cgColor)
        c.fillEllipse(in: CGRect(x: -r - 3, y: -r - 3, width: (r + 3) * 2, height: (r + 3) * 2))
        c.setFillColor(NSColor(hex: "60A5FA").cgColor)
        c.fillEllipse(in: CGRect(x: -r, y: -r, width: r * 2, height: r * 2))
        c.setFillColor(NSColor.white.cgColor)
        c.fillEllipse(in: CGRect(x: -15, y: -3, width: 30, height: 19))
        c.fillEllipse(in: CGRect(x: -10, y: 4, width: 20, height: 13))
        let bowl = CGMutablePath()
        bowl.move(to: CGPoint(x: -16, y: 1))
        bowl.addCurve(to: CGPoint(x: 16, y: 1), control1: CGPoint(x: -14, y: -17), control2: CGPoint(x: 14, y: -17))
        bowl.closeSubpath()
        c.addPath(bowl)
        c.setFillColor(NSColor(hex: "1D4ED8").cgColor)
        c.fillPath()
        c.restoreGState()
    }

    private static func drawScene3Cards(_ c: CGContext, t: Double, styles: [Style]) {
        let activeIdx = min(3, Int((t - 7.8) / 1.0))
        let xs: [CGFloat] = [200, 425, 650, 875]
        let roles = ["傲娇白龙 · 极速响应", "橙花工匠 · 严谨拖拽", "双子星猫 · 灵动跳跃", "暗金哥特 · 犀利拆题"]
        for i in 0..<4 {
            let s = styles[i]
            let on = i == activeIdx
            let acc = NSColor(hex: s.accent)
            let rect = CGRect(x: xs[i], y: on ? 166 : 176, width: 205, height: on ? 380 : 360)
            fillRounded(
                c, rect, radius: 16,
                fill: on ? acc.withAlphaComponent(0.12) : NSColor(hex: "F8FAFC"),
                stroke: on ? acc : NSColor(hex: "E2E8F0"),
                lineWidth: on ? 2.6 : 1.2
            )
            drawText(c, s.name, at: CGPoint(x: rect.midX, y: rect.maxY - 28), size: 13.5, weight: .bold, color: on ? acc : NSColor(hex: "334155"), alignLeft: false)
            drawText(c, roles[i], at: CGPoint(x: rect.midX, y: rect.maxY - 50), size: 11, weight: .medium, color: NSColor(hex: "64748B"), alignLeft: false)
            if let icon = Still.appIcon(s, px: 120) {
                let sz: CGFloat = on ? 64 : 54
                c.draw(icon, in: CGRect(x: rect.midX - sz * 0.5, y: rect.minY + 20, width: sz, height: sz))
            }
        }
    }

    private static func drawScene4GrandParade(_ c: CGContext, t: Double, dt: Float, styles: [Style], anims: [Animator]) {
        // Grand title banner
        drawText(c, "Moe AI Cursor · 九大内置 Q 版 AI 娘全员同台", at: CGPoint(x: 640, y: 614), size: 23, weight: .bold, color: NSColor(hex: "1E293B"), alignLeft: false)
        drawText(c, "兼容导入 GitHub 400+ 款 Codex Pet v2 / Petdex 二次元角色包  ·  与原版 Cat Cursor 完全独立不干扰", at: CGPoint(x: 640, y: 584), size: 13, weight: .medium, color: NSColor(hex: "475569"), alignLeft: false)

        // Row 1 (5 characters) & Row 2 (4 characters)
        for (i, s) in styles.prefix(9).enumerated() {
            let a = anims[i]
            if a.finished { a.play(a.act, restart: true) }
            a.step(dt)

            let isTop = i < 5
            let colIdx = isTop ? i : (i - 5)
            let cardW: CGFloat = 212, cardH: CGFloat = 212
            let gap: CGFloat = 20
            let rowCount = isTop ? 5 : 4
            let totalW = CGFloat(rowCount) * cardW + CGFloat(rowCount - 1) * gap
            let startX = (CGFloat(W) - totalW) * 0.5
            let cardX = startX + CGFloat(colIdx) * (cardW + gap)
            let cardY: CGFloat = isTop ? 340 : 106

            let acc = NSColor(hex: s.accent)
            let rect = CGRect(x: cardX, y: cardY, width: cardW, height: cardH)
            fillRounded(c, rect, radius: 18, fill: NSColor(white: 1, alpha: 0.88), stroke: acc.withAlphaComponent(0.45), lineWidth: 1.8, shadow: 0.08)

            // Character name badge at bottom of card
            let pill = CGRect(x: rect.minX + 14, y: rect.minY + 10, width: rect.width - 28, height: 24)
            fillRounded(c, pill, radius: 12, fill: acc.withAlphaComponent(0.14), stroke: nil, lineWidth: 0)
            drawText(c, s.name, at: CGPoint(x: pill.midX, y: pill.midY), size: 11.5, weight: .bold, color: acc, alignLeft: false)

            drawCharacter(c, anim: a, style: s, feet: CGPoint(x: rect.midX, y: rect.minY + 52), scale: 0.96, showGuide: false)
        }
    }

    private static func drawMorphBurst(_ c: CGContext, at p: CGPoint, progress k: CGFloat, color: NSColor) {
        let fade = (1 - k) * (1 - k)
        let r = 18 + 78 * k
        c.saveGState()
        c.setStrokeColor(color.withAlphaComponent(0.8 * fade).cgColor)
        c.setLineWidth(3.5 * (1 - k * 0.6))
        c.strokeEllipse(in: CGRect(x: p.x - r, y: p.y + 36 - r * 0.8, width: r * 2, height: r * 1.6))
        for i in 0..<8 {
            let ang = CGFloat(i) / 8 * 2 * .pi + k * 1.2
            let q = CGPoint(x: p.x + cos(ang) * r * 1.05, y: p.y + 36 + sin(ang) * r * 0.85)
            drawMiniStar(c, at: q, r: 8 * (1 - k * 0.5), color: color.withAlphaComponent(fade))
        }
        c.restoreGState()
    }

    private static func drawCursorTrailAndDot(_ c: CGContext, trail: [TrailPoint], pointer: CGPoint, clicking: Bool, accent: NSColor) {
        guard !trail.isEmpty else { return }
        for i in 1..<trail.count {
            let k = CGFloat(i) / CGFloat(trail.count)
            c.setStrokeColor(trail[i].color.withAlphaComponent(0.34 * k * k).cgColor)
            c.setLineWidth(7.5 * k)
            c.setLineCap(.round)
            c.move(to: trail[i - 1].p)
            c.addLine(to: trail[i].p)
            c.strokePath()
        }
        if clicking {
            c.setStrokeColor(accent.withAlphaComponent(0.55).cgColor)
            c.setLineWidth(2.4)
            c.strokeEllipse(in: CGRect(x: pointer.x - 16, y: pointer.y - 16, width: 32, height: 32))
        }
        let r: CGFloat = clicking ? 7.5 : 6.2
        c.setFillColor(NSColor.white.cgColor)
        c.fillEllipse(in: CGRect(x: pointer.x - r - 2.2, y: pointer.y - r - 2.2, width: (r + 2.2) * 2, height: (r + 2.2) * 2))
        c.setFillColor(accent.cgColor)
        c.fillEllipse(in: CGRect(x: pointer.x - r, y: pointer.y - r, width: r * 2, height: r * 2))
    }

    private static func drawSubtitlePill(_ c: CGContext, text: String, accent: NSColor) {
        let rect = CGRect(x: 160, y: 24, width: 960, height: 38)
        fillRounded(c, rect, radius: 19, fill: NSColor(hex: "0F172A").withAlphaComponent(0.86), stroke: accent.withAlphaComponent(0.65), lineWidth: 1.5, shadow: 0.16)
        drawText(c, text, at: CGPoint(x: rect.midX, y: rect.midY), size: 13, weight: .semibold, color: .white, alignLeft: false)
    }

    // MARK: - Low-level Vector Primitives

    private static func fillRounded(_ c: CGContext, _ r: CGRect, radius: CGFloat, fill: NSColor, stroke: NSColor?, lineWidth: CGFloat, shadow: CGFloat = 0) {
        let p = CGPath(roundedRect: r, cornerWidth: radius, cornerHeight: radius, transform: nil)
        if shadow > 0 {
            c.saveGState()
            c.setShadow(offset: CGSize(width: 0, height: -6), blur: 18, color: NSColor(white: 0, alpha: shadow).cgColor)
            c.addPath(p)
            c.setFillColor(fill.cgColor)
            c.fillPath()
            c.restoreGState()
        } else {
            c.addPath(p)
            c.setFillColor(fill.cgColor)
            c.fillPath()
        }
        if let stroke, lineWidth > 0 {
            c.addPath(p)
            c.setStrokeColor(stroke.cgColor)
            c.setLineWidth(lineWidth)
            c.strokePath()
        }
    }

    private static func drawMiniStar(_ c: CGContext, at o: CGPoint, r: CGFloat, color: NSColor) {
        guard r > 0.5 else { return }
        let p = CGMutablePath()
        for i in 0..<8 {
            let g = CGFloat(i) / 8 * 2 * .pi
            let rad = i % 2 == 0 ? r : r * 0.28
            let q = CGPoint(x: o.x + cos(g) * rad, y: o.y + sin(g) * rad)
            i == 0 ? p.move(to: q) : p.addLine(to: q)
        }
        p.closeSubpath()
        c.addPath(p)
        c.setFillColor(color.cgColor)
        c.fillPath()
    }

    private static func drawText(_ c: CGContext, _ s: String, at p: CGPoint, size: CGFloat, weight: NSFont.Weight, color: NSColor, alignLeft: Bool) {
        let font = NSFont(name: weight == .bold || weight == .semibold ? "PingFangSC-Semibold" : "PingFangSC-Regular", size: size)
            ?? .systemFont(ofSize: size, weight: weight)
        let old = NSGraphicsContext.current
        NSGraphicsContext.current = NSGraphicsContext(cgContext: c, flipped: false)
        let attr = NSAttributedString(string: s, attributes: [.font: font, .foregroundColor: color])
        let z = attr.size()
        let drawPt = CGPoint(x: alignLeft ? p.x : p.x - z.width * 0.5, y: p.y - z.height * 0.5)
        attr.draw(at: drawPt)
        NSGraphicsContext.current = old
    }

    private static func blendColor(_ a: NSColor, _ b: NSColor, _ t: CGFloat) -> NSColor {
        let ca = a.usingColorSpace(.sRGB) ?? a
        let cb = b.usingColorSpace(.sRGB) ?? b
        return NSColor(
            srgbRed: ca.redComponent + (cb.redComponent - ca.redComponent) * t,
            green: ca.greenComponent + (cb.greenComponent - ca.greenComponent) * t,
            blue: ca.blueComponent + (cb.blueComponent - ca.blueComponent) * t,
            alpha: 1
        )
    }
}

private extension Act {
    static func wavingOrIdle(_ idx: Int) -> Act { idx % 2 == 0 ? .leftPaw : .idle }
}
