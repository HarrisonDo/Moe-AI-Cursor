import AppKit

/// Still pictures: gallery thumbnails, app icon, menu bar icon, and multi-character preview sheets.
enum Still {
    static func image(_ s: Style, act: Act = .idle, t: Float = 0, heading: Float = -2.3, idleSeconds: Double = 2.0, scale: CGFloat = 2, crop: CGRect = CGRect(x: 0, y: 0, width: 240, height: 220), shadow: Float = 1) -> CGImage? {
        let w = Int(crop.width * scale), h = Int(crop.height * scale)
        guard let c = CGContext(
            data: nil, width: w, height: h, bitsPerComponent: 8, bytesPerRow: 0,
            space: CGColorSpace(name: CGColorSpace.sRGB)!,
            bitmapInfo: CGImageAlphaInfo.premultipliedLast.rawValue
        ) else { return nil }
        c.interpolationQuality = .high
        let a = Animator()
        a.heading = heading
        a.idleSeconds = idleSeconds
        if act == .walk { a.gait = 1.6 } else if act == .run { a.gait = 2.6 }
        a.play(act)
        a.seek(t)

        c.scaleBy(x: scale, y: scale)
        c.translateBy(x: -crop.minX, y: -crop.minY)

        let p = CharacterLayout.compute(a, s)
        if shadow > 0 {
            c.setFillColor(NSColor(white: 0, alpha: CGFloat(0.15 * shadow)).cgColor)
            c.fillEllipse(in: p.shadowRect)
        }
        if let g = p.image {
            c.saveGState()
            c.translateBy(x: p.position.x, y: p.position.y)
            c.rotate(by: p.rotation)
            c.scaleBy(x: p.scaleX, y: p.scaleY)
            let drawRect = CGRect(
                x: -p.anchor.x * p.size.width,
                y: -p.anchor.y * p.size.height,
                width: p.size.width,
                height: p.size.height
            )
            c.draw(g, in: drawRect)
            c.restoreGState()
        }
        Effects.draw(c, a, p, s)
        return c.makeImage()
    }

    /// Chibi head portrait for the macOS menu bar icon and header avatar.
    static func head(_ s: Style, px: CGFloat) -> CGImage? {
        let portrait: CGImage?
        if s.kind == .spritePack, let atlas = SpriteAtlas.load(for: s) {
            portrait = atlas.headPortrait(outlineHex: s.outline, outlineWidth: max(0.5, s.outlineWidth * 0.7))
        } else {
            portrait = Sticker.image(s)
        }
        guard let src = portrait else { return nil }
        let n = max(16, Int(px.rounded()))
        guard let c = CGContext(
            data: nil, width: n, height: n, bitsPerComponent: 8, bytesPerRow: 0,
            space: CGColorSpace(name: CGColorSpace.sRGB)!,
            bitmapInfo: CGImageAlphaInfo.premultipliedLast.rawValue
        ) else { return nil }
        c.interpolationQuality = .high
        let k = min(CGFloat(n) / CGFloat(src.width), CGFloat(n) / CGFloat(src.height)) * 0.96
        let w = CGFloat(src.width) * k, h = CGFloat(src.height) * k
        c.draw(src, in: CGRect(x: (CGFloat(n) - w) * 0.5, y: (CGFloat(n) - h) * 0.5, width: w, height: h))
        return c.makeImage()
    }

    /// Generates the macOS squircle App Icon tinted with the active AI Girl's signature theme gradient.
    static func appIcon(_ s: Style, px: Int) -> CGImage? {
        guard let c = CGContext(
            data: nil, width: px, height: px, bitsPerComponent: 8, bytesPerRow: 0,
            space: CGColorSpace(name: CGColorSpace.sRGB)!,
            bitmapInfo: CGImageAlphaInfo.premultipliedLast.rawValue
        ) else { return nil }
        let S = CGFloat(px) / 1024
        c.scaleBy(x: S, y: S)
        c.interpolationQuality = .high

        let r = CGRect(x: 100, y: 100, width: 824, height: 824)
        let path = CGPath(roundedRect: r, cornerWidth: 186, cornerHeight: 186, transform: nil)
        c.saveGState()
        c.setShadow(offset: CGSize(width: 0, height: -12 * S), blur: 26 * S, color: NSColor(white: 0, alpha: 0.28).cgColor)
        c.addPath(path)
        c.setFillColor(NSColor(hex: s.accent).cgColor)
        c.fillPath()
        c.restoreGState()

        c.addPath(path)
        c.clip()
        let cTop = NSColor(hex: s.accent2).cgColor
        let cBot = NSColor(hex: s.accent).cgColor
        if let grad = CGGradient(colorsSpace: CGColorSpace(name: CGColorSpace.sRGB), colors: [cTop, cBot] as CFArray, locations: [0, 1]) {
            c.drawLinearGradient(grad, start: CGPoint(x: 180, y: 924), end: CGPoint(x: 844, y: 100), options: [])
        }
        // Subtle anime halo circle behind portrait
        c.setFillColor(NSColor(white: 1, alpha: 0.20).cgColor)
        c.fillEllipse(in: CGRect(x: 212, y: 200, width: 600, height: 600))

        let portrait: CGImage?
        if s.kind == .spritePack, let atlas = SpriteAtlas.load(for: s) {
            portrait = atlas.headPortrait(outlineHex: "FFFFFF", outlineWidth: 1.2)
        } else {
            portrait = Sticker.image(s)
        }
        if let p = portrait {
            let box = r.insetBy(dx: 68, dy: 58)
            let k = min(box.width / CGFloat(p.width), box.height / CGFloat(p.height))
            let w = CGFloat(p.width) * k, h = CGFloat(p.height) * k
            c.draw(p, in: CGRect(x: 512 - w * 0.5, y: 100 + (box.height - h) * 0.35, width: w, height: h))
        }
        return c.makeImage()
    }

    static func png(_ i: CGImage, _ path: String) {
        try? NSBitmapImageRep(cgImage: i).representation(using: .png, properties: [:])?.write(to: URL(fileURLWithPath: path))
    }

    /// Exports a full QA showcase sheet of all 9 built-in AI Girls + 16 gaze directions + reaction states.
    static func sheet(_ path: String) {
        let builtins = Style.builtins.filter { $0.kind == .spritePack }
        let cw = 200, ch = 192, cols = 9, rows = 5
        let W = cw * cols, H = ch * rows
        guard let c = CGContext(
            data: nil, width: W, height: H, bitsPerComponent: 8, bytesPerRow: 0,
            space: CGColorSpace(name: CGColorSpace.sRGB)!,
            bitmapInfo: CGImageAlphaInfo.premultipliedLast.rawValue
        ) else { return }
        c.setFillColor(NSColor(hex: "F3F5FA").cgColor)
        c.fill(CGRect(x: 0, y: 0, width: W, height: H))

        func put(_ img: CGImage?, _ col: Int, _ row: Int) {
            guard let img else { return }
            c.draw(img, in: CGRect(x: col * cw, y: H - (row + 1) * ch, width: cw, height: ch))
        }

        let crop = CGRect(x: 20, y: 26, width: 200, height: 192)
        // Row 0: All 9 built-in AI Girls in idle
        for (i, s) in builtins.prefix(cols).enumerated() {
            put(image(s, act: .idle, t: 0.1, idleSeconds: 2.5, scale: 1, crop: crop), i, 0)
        }
        // Row 1: All 9 built-in AI Girls talking with Chinese speech bubbles & running
        for (i, s) in builtins.prefix(cols).enumerated() {
            let act: Act = i % 2 == 0 ? .meow : .run
            put(image(s, act: act, t: 0.25, heading: i % 3 == 0 ? -0.2 : -2.9, scale: 1, crop: crop), i, 1)
        }
        //Rows 2-3: DeepSeek Whale Maid across 16 clockwise gaze directions + key reactions
        let ds = builtins[0]
        for k in 0..<9 {
            let angle = Float.pi / 2 - Float(k) * (2 * .pi / 9)
            put(image(ds, act: .idle, t: 0, heading: angle, idleSeconds: 0.2, scale: 1, crop: crop), k, 2)
        }
        let reactions: [(Act, Float)] = [
            (.leftPaw, 0.14), (.rightPaw, 0.2), (.drag, 0.25), (.purr, 0.5),
            (.fall, 1.0), (.loading, 0.4), (.sit, 0.4), (.sleep, 2.0), (.roll, 0.35)
        ]
        for (i, r) in reactions.enumerated() {
            put(image(builtins[i % builtins.count], act: r.0, t: r.1, scale: 1, crop: crop), i, 3)
        }
        // Row 4: App icons for all 9 AI Girls
        for (i, s) in builtins.prefix(cols).enumerated() {
            put(appIcon(s, px: 192), i, 4)
        }
        if let out = c.makeImage() { png(out, path) }
    }
}

/// Custom single-picture / Emoji sticker character renderer with crisp border.
enum Sticker {
    private static var cache: [String: CGImage] = [:]
    static func image(_ s: Style) -> CGImage? {
        let key = "\(s.emoji)|\(s.imageFile ?? "")|\(s.outline)|\(s.outlineWidth)"
        if let i = cache[key] { return i }
        let N = 360
        let make = {
            CGContext(
                data: nil, width: N, height: N, bitsPerComponent: 8, bytesPerRow: 0,
                space: CGColorSpace(name: CGColorSpace.sRGB)!,
                bitmapInfo: CGImageAlphaInfo.premultipliedLast.rawValue
            )!
        }
        let base = make()
        let box = CGRect(x: 30, y: 30, width: 300, height: 300)
        base.interpolationQuality = .high
        if let f = s.imageFile,
           let n = NSImage(contentsOf: Store.folder.appendingPathComponent(f)),
           let g = n.cgImage(forProposedRect: nil, context: nil, hints: nil) {
            let k = min(box.width / CGFloat(g.width), box.height / CGFloat(g.height))
            let w = CGFloat(g.width) * k, h = CGFloat(g.height) * k
            base.draw(g, in: CGRect(x: 180 - w / 2, y: 30, width: w, height: h))
        } else {
            let old = NSGraphicsContext.current
            NSGraphicsContext.current = NSGraphicsContext(cgContext: base, flipped: false)
            let a = NSAttributedString(string: s.emoji.isEmpty ? "🐋" : s.emoji, attributes: [.font: NSFont.systemFont(ofSize: 224)])
            let z = a.size()
            a.draw(at: CGPoint(x: 180 - z.width / 2, y: 180 - z.height / 2))
            NSGraphicsContext.current = old
        }
        guard let art = base.makeImage() else { return nil }
        let r: CGImage?
        if s.outlineWidth > 0.04 {
            r = SpriteAtlas.applyStickerOutline(art, hex: s.outline, radius: 9 * CGFloat(s.outlineWidth)) ?? art
        } else {
            r = art
        }
        if cache.count > 30 { cache.removeAll() }
        cache[key] = r
        return r
    }
}

/// Isolated Application Support folder (`~/Library/Application Support/Moe AI Cursor`) so it never touches `Cat Cursor`.
enum Store {
    static let folder: URL = {
        if let t = ProcessInfo.processInfo.environment["MOEAICURSOR_DIR"] {
            let u = URL(fileURLWithPath: t)
            try? FileManager.default.createDirectory(at: u, withIntermediateDirectories: true)
            return u
        }
        let u = FileManager.default.urls(for: .applicationSupportDirectory, in: .userDomainMask)[0].appendingPathComponent("Moe AI Cursor")
        try? FileManager.default.createDirectory(at: u, withIntermediateDirectories: true)
        return u
    }()

    static var petsFolder: URL {
        let u = folder.appendingPathComponent("Pets")
        try? FileManager.default.createDirectory(at: u, withIntermediateDirectories: true)
        return u
    }
}
