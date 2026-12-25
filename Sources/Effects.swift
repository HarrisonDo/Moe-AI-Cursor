import AppKit

/// Anime visual effects around the chibi character: CJK speech bubbles, 4-point sparkles, hearts, dizzy stars, Zzz & sleep bubble, and 16-direction gaze compass.
enum Effects {
    static func active(_ a: Animator) -> Bool {
        switch a.act {
        case .leftPaw, .rightPaw, .bothPaws, .sleep, .meow, .purr, .fall, .loading:
            return true
        default:
            return false
        }
    }

    static func draw(_ c: CGContext, _ a: Animator, _ p: SpritePlacement, _ s: Style, showGuide: Bool = false) {
        let t = CGFloat(a.t), T = CGFloat(a.time)
        let head = CGPoint(x: CGFloat(p.headCenter.x), y: CGFloat(p.headCenter.y))
        let top = CGFloat(p.headTop)
        let accent = NSColor(hex: s.accent)
        let accent2 = NSColor(hex: s.accent2)
        let white = NSColor(hex: "FFFFFF")
        c.setLineCap(.round)
        c.setLineJoin(.round)

        switch a.act {
        case .leftPaw, .rightPaw, .bothPaws:
            let dur: CGFloat = a.act == .bothPaws ? 0.44 : 0.36
            let k = (t - 0.04) / dur
            guard k > 0, k < 1 else { break }
            let tap = CGPoint(x: CGFloat(p.tapPoint.x), y: CGFloat(p.tapPoint.y))
            let fade = (1 - k) * (1 - k * 0.3)
            // Expanding ripple ring
            let ringR = 6 + 16 * k
            c.saveGState()
            c.setStrokeColor(white.withAlphaComponent(0.75 * fade).cgColor)
            c.setLineWidth(3.2)
            c.strokeEllipse(in: CGRect(x: tap.x - ringR, y: tap.y - ringR * 0.65, width: ringR * 2, height: ringR * 1.3))
            c.setStrokeColor(accent.withAlphaComponent(0.95 * fade).cgColor)
            c.setLineWidth(1.6)
            c.strokeEllipse(in: CGRect(x: tap.x - ringR, y: tap.y - ringR * 0.65, width: ringR * 2, height: ringR * 1.3))
            c.restoreGState()

            // Four-point anime sparkles bursting outward
            let count = a.act == .leftPaw ? 3 : 5
            for i in 0..<count {
                let ang = CGFloat(i) / CGFloat(count) * 2 * .pi + 0.4
                let dist = 7 + 15 * k
                let q = CGPoint(x: tap.x + cos(ang) * dist, y: tap.y + sin(ang) * dist * 0.78 + 3 * k)
                let col = i % 2 == 0 ? accent : accent2
                sparkle4(c, q, (4.8 - 2.2 * k), col.withAlphaComponent(fade), white.withAlphaComponent(fade))
            }

        case .sleep:
            // Cute anime breathing sleep bubble
            if t > 0.6 {
                let b = CGFloat(0.5 + 0.5 * sin(a.time * 1.7))
                let r = 4.5 + 3.2 * b
                let side: CGFloat = cos(a.heading) <= 0 ? -1 : 1
                let bx = head.x + side * 14, by = head.y - 2 + b * 2
                c.saveGState()
                c.setFillColor(accent2.withAlphaComponent(0.38).cgColor)
                c.fillEllipse(in: CGRect(x: bx - r, y: by - r, width: r * 2, height: r * 2))
                c.setStrokeColor(white.withAlphaComponent(0.88).cgColor)
                c.setLineWidth(1.4)
                c.strokeEllipse(in: CGRect(x: bx - r, y: by - r, width: r * 2, height: r * 2))
                c.setFillColor(white.withAlphaComponent(0.9).cgColor)
                c.fillEllipse(in: CGRect(x: bx - r * 0.45, y: by + r * 0.2, width: r * 0.42, height: r * 0.42))
                c.restoreGState()
            }
            if t > 1.0 {
                for i in 0..<3 {
                    let k = ((t - 1.0) / 2.6 + CGFloat(i) / 3).truncatingRemainder(dividingBy: 1)
                    let alpha = min(1, k * 5) * (1 - k)
                    let pos = CGPoint(x: head.x + 12 + 16 * k + sin(k * 7) * 2.5, y: min(CGFloat(canvasH) - 14, top - 2 + 30 * k))
                    text(c, "Z", at: pos, size: 9 + 7 * k, color: accent.withAlphaComponent(alpha), halo: white.withAlphaComponent(alpha * 0.95), tilt: 0.14)
                }
            }

        case .meow:
            let dur = CGFloat(Act.meow.duration ?? 1.5)
            let pop = min(1, t / 0.14)
            let out = max(0, (t - (dur - 0.26)) / 0.26)
            let scale = (pop < 1 ? (0.5 + 0.6 * pop) : 1.0) * (1 - out * 0.25)
            let alpha = min(1, pop * 1.4) * (1 - out)
            guard alpha > 0.03 else { break }
            drawSpeechBubble(c, phrase: s.activePhrase(seed: a.talkSeed), head: head, top: top, heading: a.heading, accent: accent, scale: scale, alpha: alpha)

        case .purr:
            for i in 0..<4 {
                let k = (t / 1.45 - CGFloat(i) * 0.16)
                guard k > 0, k < 1 else { continue }
                let side: CGFloat = i % 2 == 0 ? 1 : -1
                let fade = 1 - k * k
                let pos = CGPoint(x: head.x + side * (16 + CGFloat(i) * 4.5) + sin(k * 8) * 2.2, y: min(CGFloat(canvasH) - 12, top - 10 + 30 * k))
                if i == 2 {
                    sparkle4(c, pos, 4.8, accent2.withAlphaComponent(fade), white.withAlphaComponent(fade))
                } else {
                    heart(c, pos, 5.2 + CGFloat(i % 2) * 1.5, accent.withAlphaComponent(fade), white.withAlphaComponent(fade))
                }
            }
            if t > 0.12, t < 1.75 {
                let alpha = min(1, (t - 0.12) / 0.15) * min(1, (1.75 - t) / 0.25)
                drawSpeechBubble(c, phrase: s.activePhrase(seed: a.talkSeed), head: head, top: top, heading: a.heading, accent: accent, scale: 0.92, alpha: alpha)
            }

        case .fall:
            let fade = min(1, t * 4) * min(1, max(0, (2.4 - t) * 3.5))
            guard fade > 0.03 else { break }
            for i in 0..<4 {
                let g = CGFloat(i) / 4 * 2 * .pi + T * 4.6
                let pos = CGPoint(x: head.x + cos(g) * 22, y: min(CGFloat(canvasH) - 12, top - 4 + sin(g) * 6.5))
                if i % 2 == 0 {
                    star5(c, pos, 4.4, NSColor(hex: "F59E0B").withAlphaComponent(fade), white.withAlphaComponent(fade))
                } else {
                    sparkle4(c, pos, 4.0, accent.withAlphaComponent(fade), white.withAlphaComponent(fade))
                }
            }
            // Anime sweat drop
            sweatDrop(c, CGPoint(x: head.x + 22, y: head.y + 8 - min(6, t * 4)), 4.6, NSColor(hex: "38BDF8").withAlphaComponent(fade), white.withAlphaComponent(fade))

        case .loading:
            // Orbiting dual thought sparkles above head
            for i in 0..<3 {
                let g = T * 3.2 + CGFloat(i) * (2 * .pi / 3)
                let pos = CGPoint(x: head.x + cos(g) * 18, y: min(CGFloat(canvasH) - 10, top + 4 + sin(g) * 4.5))
                sparkle4(c, pos, i == 0 ? 4.2 : 3.0, (i == 0 ? accent : accent2).withAlphaComponent(0.9), white.withAlphaComponent(0.9))
            }

        default:
            break
        }

        if showGuide {
            drawGazeCompass(c, a: a, p: p, accent: accent)
        }
    }

    private static func drawSpeechBubble(_ c: CGContext, phrase: String, head: CGPoint, top: CGFloat, heading: Float, accent: NSColor, scale: CGFloat, alpha: CGFloat) {
        c.saveGState()
        c.setAlpha(alpha)

        let font = bubbleFont(12.5)
        let para = NSMutableParagraphStyle()
        para.alignment = .center
        para.lineBreakMode = .byWordWrapping
        para.lineSpacing = 1.5
        let attrs: [NSAttributedString.Key: Any] = [
            .font: font,
            .foregroundColor: NSColor(white: 0.12, alpha: 1),
            .paragraphStyle: para
        ]
        let maxTextW: CGFloat = 176
        let str = NSAttributedString(string: phrase, attributes: attrs)
        let measured = str.boundingRect(with: CGSize(width: maxTextW, height: 80), options: [.usesLineFragmentOrigin, .usesFontLeading])
        let bw = min(204, max(54, ceil(measured.width) + 22))
        let bh = max(26, ceil(measured.height) + 12)

        let side: CGFloat = cos(CGFloat(heading)) > 0.15 ? 1 : -1
        let halfW = bw * 0.5 * scale
        let cx = min(max(head.x + side * 14, halfW + 5), CGFloat(canvasW) - halfW - 5)
        let cy = min(max(top + bh * 0.5 + 8, 90), CGFloat(canvasH) - bh * 0.5 - 4)

        c.translateBy(x: cx, y: cy)
        c.scaleBy(x: scale, y: scale)

        // Tail dots pointing to character head
        let tx = max(-bw * 0.34, min(bw * 0.34, (head.x - cx) * 0.55))
        for (ox, oy, r) in [(tx, -bh * 0.5 - 3.2, 3.6), (tx * 1.15, -bh * 0.5 - 8.2, 2.2)] as [(CGFloat, CGFloat, CGFloat)] {
            let dotRect = CGRect(x: ox - r, y: oy - r, width: r * 2, height: r * 2)
            c.setFillColor(NSColor.white.cgColor)
            c.fillEllipse(in: dotRect)
            c.setStrokeColor(accent.cgColor)
            c.setLineWidth(1.6)
            c.strokeEllipse(in: dotRect)
        }

        let rect = CGRect(x: -bw * 0.5, y: -bh * 0.5, width: bw, height: bh)
        let pill = CGPath(roundedRect: rect, cornerWidth: min(13, bh * 0.48), cornerHeight: min(13, bh * 0.48), transform: nil)
        c.saveGState()
        c.setShadow(offset: CGSize(width: 0, height: -2), blur: 5, color: NSColor(white: 0, alpha: 0.14).cgColor)
        c.addPath(pill)
        c.setFillColor(NSColor(white: 1, alpha: 0.97).cgColor)
        c.fillPath()
        c.restoreGState()

        c.addPath(pill)
        c.setStrokeColor(accent.cgColor)
        c.setLineWidth(2.1)
        c.strokePath()

        // Tiny corner sparkle on bubble
        sparkle4(c, CGPoint(x: bw * 0.5 - 3, y: bh * 0.5 - 3), 3.6, accent, .white)

        let old = NSGraphicsContext.current
        NSGraphicsContext.current = NSGraphicsContext(cgContext: c, flipped: false)
        let textRect = CGRect(x: -ceil(measured.width) * 0.5, y: -ceil(measured.height) * 0.5 - 0.5, width: ceil(measured.width), height: ceil(measured.height))
        str.draw(with: textRect, options: [.usesLineFragmentOrigin, .usesFontLeading])
        NSGraphicsContext.current = old
        c.restoreGState()
    }

    private static func drawGazeCompass(_ c: CGContext, a: Animator, p: SpritePlacement, accent: NSColor) {
        let center = p.position
        let rx: CGFloat = 54, ry: CGFloat = 22
        let activeIdx = SpriteAtlas.directionIndex(heading: a.gazeHeading ?? a.heading)
        c.saveGState()
        c.setStrokeColor(accent.withAlphaComponent(0.28).cgColor)
        c.setLineWidth(1.2)
        c.strokeEllipse(in: CGRect(x: center.x - rx, y: center.y - ry, width: rx * 2, height: ry * 2))
        for i in 0..<16 {
            let cw = CGFloat(i) / 16.0 * 2 * .pi
            // cw=0 is UP (+y), cw=pi/2 is RIGHT (+x)
            let q = CGPoint(x: center.x + sin(cw) * rx, y: center.y + cos(cw) * ry)
            let isCur = i == activeIdx
            let r: CGFloat = isCur ? 3.6 : 1.7
            c.setFillColor((isCur ? accent : accent.withAlphaComponent(0.45)).cgColor)
            c.fillEllipse(in: CGRect(x: q.x - r, y: q.y - r, width: r * 2, height: r * 2))
            if isCur {
                c.setStrokeColor(NSColor.white.cgColor)
                c.setLineWidth(1.2)
                c.strokeEllipse(in: CGRect(x: q.x - r, y: q.y - r, width: r * 2, height: r * 2))
            }
        }
        c.restoreGState()
    }

    static func bubbleFont(_ s: CGFloat) -> NSFont {
        NSFont(name: "PingFangSC-Semibold", size: s)
            ?? NSFont(name: "HiraginoSans-W6", size: s)
            ?? .systemFont(ofSize: s, weight: .semibold)
    }

    private static func text(_ c: CGContext, _ s: String, at p: CGPoint, size: CGFloat, color: NSColor, halo: NSColor?, tilt: CGFloat) {
        let font = bubbleFont(size)
        c.saveGState()
        c.translateBy(x: p.x, y: p.y)
        c.rotate(by: tilt)
        let old = NSGraphicsContext.current
        NSGraphicsContext.current = NSGraphicsContext(cgContext: c, flipped: false)
        let a = NSAttributedString(string: s, attributes: [.font: font, .foregroundColor: color])
        let z = a.size(), at = CGPoint(x: -z.width / 2, y: -z.height / 2)
        if let halo {
            NSAttributedString(string: s, attributes: [.font: font, .strokeColor: halo, .strokeWidth: 18]).draw(at: at)
        }
        a.draw(at: at)
        NSGraphicsContext.current = old
        c.restoreGState()
    }

    private static func shape(_ c: CGContext, _ p: CGPath, _ col: NSColor, _ halo: NSColor) {
        c.addPath(p); c.setStrokeColor(halo.cgColor); c.setLineWidth(2.2); c.strokePath()
        c.addPath(p); c.setFillColor(col.cgColor); c.fillPath()
    }

    private static func sparkle4(_ c: CGContext, _ o: CGPoint, _ r: CGFloat, _ col: NSColor, _ halo: NSColor) {
        let p = CGMutablePath()
        for i in 0..<8 {
            let g = CGFloat(i) / 8 * 2 * .pi
            let rad = i % 2 == 0 ? r : r * 0.30
            let q = CGPoint(x: o.x + cos(g) * rad, y: o.y + sin(g) * rad)
            i == 0 ? p.move(to: q) : p.addLine(to: q)
        }
        p.closeSubpath()
        shape(c, p, col, halo)
    }

    private static func heart(_ c: CGContext, _ o: CGPoint, _ r: CGFloat, _ col: NSColor, _ halo: NSColor) {
        let p = CGMutablePath()
        func q(_ x: CGFloat, _ y: CGFloat) -> CGPoint { CGPoint(x: o.x + x * r, y: o.y + y * r) }
        p.move(to: q(0, -0.9))
        p.addCurve(to: q(0, 0.5), control1: q(-1.5, 0.1), control2: q(-0.8, 1.25))
        p.addCurve(to: q(0, -0.9), control1: q(0.8, 1.25), control2: q(1.5, 0.1))
        p.closeSubpath()
        shape(c, p, col, halo)
    }

    private static func star5(_ c: CGContext, _ o: CGPoint, _ r: CGFloat, _ col: NSColor, _ halo: NSColor) {
        let p = CGMutablePath()
        for i in 0..<10 {
            let g = CGFloat(i) / 10 * 2 * .pi + .pi / 2
            let k = i % 2 == 0 ? r : r * 0.48
            let q = CGPoint(x: o.x + cos(g) * k, y: o.y + sin(g) * k)
            i == 0 ? p.move(to: q) : p.addLine(to: q)
        }
        p.closeSubpath()
        shape(c, p, col, halo)
    }

    private static func sweatDrop(_ c: CGContext, _ o: CGPoint, _ r: CGFloat, _ col: NSColor, _ halo: NSColor) {
        let p = CGMutablePath()
        p.move(to: CGPoint(x: o.x, y: o.y + r * 1.3))
        p.addCurve(to: CGPoint(x: o.x, y: o.y - r), control1: CGPoint(x: o.x - r * 1.1, y: o.y + r * 0.1), control2: CGPoint(x: o.x - r * 0.9, y: o.y - r))
        p.addCurve(to: CGPoint(x: o.x, y: o.y + r * 1.3), control1: CGPoint(x: o.x + r * 0.9, y: o.y - r), control2: CGPoint(x: o.x + r * 1.1, y: o.y + r * 0.1))
        p.closeSubpath()
        shape(c, p, col, halo)
    }
}
