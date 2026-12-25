import AppKit
import ImageIO

/// Metadata inside `pet.json` for Codex v2 / v1 & Petdex sprite packs.
struct PetManifest: Codable {
    var id: String?
    var displayName: String?
    var description: String?
    var spriteVersionNumber: Int?
    var spritesheetPath: String?
}

enum AtlasRow: Int {
    case idle = 0
    case runRight = 1
    case runLeft = 2
    case waving = 3
    case jumping = 4
    case failed = 5
    case waiting = 6
    case working = 7
    case review = 8
    case lookA = 9
    case lookB = 10
}

/// Decodes and caches an 8x11 (Codex v2, with 16 look directions) or 8x9 (Codex v1) chibi sprite atlas.
final class SpriteAtlas {
    let packId: String
    let cols: Int
    let rows: Int
    let cellW: Int
    let cellH: Int
    let hasLookDirections: Bool
    /// Normalized anchor in CALayer space (origin bottom-left): x = horizontal center, y = foot baseline from bottom.
    let anchor: CGPoint
    /// Visual normalization factor so characters with more padding inside 192x208 stand at uniform height.
    let normScale: CGFloat
    /// Head top height in normalized cell units (0 = bottom, 1 = top) for placing speech bubbles & Zzz.
    let headTopFraction: CGFloat
    private let rowCounts: [Int]
    private let rawFrames: [[CGImage?]]
    private let headCropRect: CGRect
    private var styledCache: [String: CGImage] = [:]
    private var mirroredCache: [Int: CGImage] = [:]

    private static var registry: [String: SpriteAtlas] = [:]

    static func load(for style: Style) -> SpriteAtlas? {
        guard style.kind == .spritePack else { return nil }
        let key = "\(style.isCustomPack ? "custom:" : "builtin:")\(style.packId)"
        if let hit = registry[key] { return hit }
        guard let dir = folderURL(packId: style.packId, custom: style.isCustomPack),
              let sheetURL = resolveSpritesheet(in: dir),
              let atlas = SpriteAtlas(packId: style.packId, url: sheetURL, dir: dir) else { return nil }
        if registry.count > 16 { registry.removeAll() }
        registry[key] = atlas
        return atlas
    }

    static func invalidateCache() { registry.removeAll() }

    static func folderURL(packId: String, custom: Bool) -> URL? {
        if custom {
            let u = Store.petsFolder.appendingPathComponent(packId)
            if FileManager.default.fileExists(atPath: u.path) { return u }
        }
        if let u = Bundle.main.resourceURL?.appendingPathComponent("Pets").appendingPathComponent(packId),
           FileManager.default.fileExists(atPath: u.path) { return u }
        // Fallback when running directly from build/ or repo working directory during tests
        let local = URL(fileURLWithPath: FileManager.default.currentDirectoryPath).appendingPathComponent("Pets").appendingPathComponent(packId)
        if FileManager.default.fileExists(atPath: local.path) { return local }
        let customFallback = Store.petsFolder.appendingPathComponent(packId)
        if FileManager.default.fileExists(atPath: customFallback.path) { return customFallback }
        return nil
    }

    static func resolveSpritesheet(in dir: URL) -> URL? {
        let manifestURL = dir.appendingPathComponent("pet.json")
        if let data = try? Data(contentsOf: manifestURL),
           let manifest = try? JSONDecoder().decode(PetManifest.self, from: data),
           let rel = manifest.spritesheetPath {
            let candidate = dir.appendingPathComponent(rel)
            if FileManager.default.fileExists(atPath: candidate.path) { return candidate }
        }
        for name in ["spritesheet.webp", "spritesheet.png", "atlas.webp", "atlas.png"] {
            let u = dir.appendingPathComponent(name)
            if FileManager.default.fileExists(atPath: u.path) { return u }
        }
        return nil
    }

    private init?(packId: String, url: URL, dir: URL) {
        guard let src = CGImageSourceCreateWithURL(url as CFURL, nil),
              let sheet = CGImageSourceCreateImageAtIndex(src, 0, nil) else { return nil }
        self.packId = packId
        let W = sheet.width, H = sheet.height
        guard W >= 64, H >= 64 else { return nil }

        // Detect 8x11 (Codex v2) vs 8x9 (Codex v1) vs single-frame image
        var manifestVersion: Int? = nil
        if let data = try? Data(contentsOf: dir.appendingPathComponent("pet.json")),
           let m = try? JSONDecoder().decode(PetManifest.self, from: data) {
            manifestVersion = m.spriteVersionNumber
        }
        let ratio = Double(H) / Double(W)
        if manifestVersion == 2 || ratio > 1.35 {
            self.cols = 8; self.rows = 11; self.hasLookDirections = true
        } else if manifestVersion == 1 || (ratio > 1.05 && W >= 512) {
            self.cols = 8; self.rows = 9; self.hasLookDirections = false
        } else {
            self.cols = 1; self.rows = 1; self.hasLookDirections = false
        }

        let cw = W / cols, ch = H / rows
        self.cellW = cw; self.cellH = ch

        // Draw sheet once into a flat RGBA buffer so alpha scanning & bounding-box metrics take < 2ms.
        var pixels = [UInt8](repeating: 0, count: W * H * 4)
        guard let ctx = CGContext(
            data: &pixels, width: W, height: H, bitsPerComponent: 8, bytesPerRow: W * 4,
            space: CGColorSpace(name: CGColorSpace.sRGB)!,
            bitmapInfo: CGImageAlphaInfo.premultipliedLast.rawValue
        ) else { return nil }
        ctx.draw(sheet, in: CGRect(x: 0, y: 0, width: W, height: H))

        var frames = Array(repeating: Array<CGImage?>(repeating: nil, count: cols), count: rows)
        var counts = Array(repeating: 0, count: rows)
        let stepX = max(1, cw / 48), stepY = max(1, ch / 52)

        // Clean stray disconnected neighbor-cell bleed islands near left/right cell borders before cropping.
        if cols > 1 {
            Self.cleanMarginalBleed(&pixels, sheetW: W, cols: cols, rows: rows, cw: cw, ch: ch)
        }
        let cleanedSheet = ctx.makeImage() ?? sheet

        for r in 0..<rows {
            var lastNonEmpty = -1
            for c in 0..<cols {
                var opaque = 0
                let x0 = c * cw, y0 = r * ch
                var y = y0
                while y < y0 + ch {
                    var x = x0
                    while x < x0 + cw {
                        if pixels[(y * W + x) * 4 + 3] > 18 { opaque += 1 }
                        x += stepX
                    }
                    y += stepY
                }
                if opaque >= 4 || (r == 0 && c == 0) {
                    frames[r][c] = cleanedSheet.cropping(to: CGRect(x: x0, y: y0, width: cw, height: ch))
                    lastNonEmpty = c
                }
            }
            counts[r] = max(r == 0 ? 1 : 0, lastNonEmpty + 1)
        }
        self.rawFrames = frames
        self.rowCounts = counts

        // Measure idle frame (0, 0) bounding box in top-down cell coordinates
        var minX = cw, maxX = 0, minY = ch, maxY = 0
        for y in 0..<ch {
            for x in 0..<cw {
                if pixels[(y * W + x) * 4 + 3] > 20 {
                    if x < minX { minX = x }; if x > maxX { maxX = x }
                    if y < minY { minY = y }; if y > maxY { maxY = y }
                }
            }
        }
        if minX > maxX || minY > maxY {
            minX = 0; maxX = cw - 1; minY = 0; maxY = ch - 1
        }
        let bw = CGFloat(max(32, maxX - minX + 1))
        let bh = CGFloat(max(32, maxY - minY + 1))
        let footFromBottom = CGFloat(max(0, ch - 1 - maxY)) / CGFloat(ch)
        let centerX = CGFloat(minX + maxX) * 0.5 / CGFloat(cw)
        self.anchor = CGPoint(x: min(max(centerX, 0.35), 0.65), y: min(max(footFromBottom, 0.0), 0.38))
        self.normScale = min(1.32, max(0.92, min(192.0 / bh, 198.0 / bw)))
        self.headTopFraction = min(1.0, max(0.55, CGFloat(ch - minY) / CGFloat(ch) - self.anchor.y))

        // Compute centered head portrait crop (skip top baked-in wide speech bubble if present, e.g. deepseek-sign)
        var headTopY = minY
        let upperCheckEnd = min(ch, minY + Int(bh * 0.42))
        var maxUpperRowWidth = 0
        for y in minY..<upperCheckEnd {
            var lx = cw, rx = -1
            for x in minX...maxX where pixels[(y * W + x) * 4 + 3] > 24 {
                if x < lx { lx = x }
                if x > rx { rx = x }
            }
            if rx >= lx { maxUpperRowWidth = max(maxUpperRowWidth, rx - lx + 1) }
        }
        if CGFloat(maxUpperRowWidth) > CGFloat(cw) * 0.91, bh > CGFloat(ch) * 0.85 {
            // Find narrowest neck/connector between top wide bubble and actual head
            var bestY = minY + Int(bh * 0.36), bestW = cw
            for y in (minY + Int(bh * 0.24))..<min(ch, minY + Int(bh * 0.48)) {
                var cnt = 0
                for x in minX...maxX where pixels[(y * W + x) * 4 + 3] > 24 { cnt += 1 }
                if cnt < bestW { bestW = cnt; bestY = y }
            }
            headTopY = bestY
        }
        let effectiveBH = CGFloat(max(48, maxY - headTopY + 1))
        let headSpan = max(Int(effectiveBH * 0.58), min(cw, ch) * 2 / 5)
        let headYEnd = min(ch, headTopY + headSpan)
        var sumX = 0.0, weight = 0.0
        for y in headTopY..<headYEnd {
            for x in minX...maxX {
                let a = Double(pixels[(y * W + x) * 4 + 3])
                if a > 24 { sumX += Double(x) * a; weight += a }
            }
        }
        let faceCX = weight > 0 ? CGFloat(sumX / weight) : CGFloat(minX + maxX) * 0.5
        let side = min(CGFloat(min(cw, ch)), max(CGFloat(headSpan) * 1.10, 72))
        let cropX = min(max(0, faceCX - side * 0.5), CGFloat(cw) - side)
        let cropY = min(max(0, CGFloat(headTopY) - side * 0.04), CGFloat(ch) - side)
        self.headCropRect = CGRect(x: cropX, y: cropY, width: side, height: side).integral
    }

    /// Removes small disconnected opaque islands near left/right cell edges that aren't connected to the central character body.
    private static func cleanMarginalBleed(_ pixels: inout [UInt8], sheetW: Int, cols: Int, rows: Int, cw: Int, ch: Int) {
        let marginL = max(12, cw / 5), marginR = cw - marginL
        let n = cw * ch
        var visited = [UInt8](repeating: 0, count: n)
        var queue = [Int](repeating: 0, count: n)
        for r in 0..<rows {
            let y0 = r * ch
            for c in 0..<cols {
                let x0 = c * cw
                for i in 0..<n { visited[i] = 0 }
                var head = 0, tail = 0
                // Seed BFS with every opaque pixel inside the central horizontal core [marginL, marginR)
                for ly in 0..<ch {
                    let rowBase = (y0 + ly) * sheetW + x0
                    let lBase = ly * cw
                    for lx in marginL..<marginR {
                        if pixels[(rowBase + lx) * 4 + 3] > 12 {
                            visited[lBase + lx] = 1
                            queue[tail] = lBase + lx
                            tail += 1
                        }
                    }
                }
                guard tail > 0 else { continue }
                // Flood-fill outward with radius-2 connectivity so hair tips & floating ornaments near the character stay intact
                while head < tail {
                    let cur = queue[head]; head += 1
                    let cy = cur / cw, cx = cur % cw
                    let ny0 = max(0, cy - 2), ny1 = min(ch - 1, cy + 2)
                    let nx0 = max(0, cx - 2), nx1 = min(cw - 1, cx + 2)
                    for ny in ny0...ny1 {
                        let lRow = ny * cw
                        let pRow = (y0 + ny) * sheetW + x0
                        for nx in nx0...nx1 {
                            let idx = lRow + nx
                            if visited[idx] == 0, pixels[(pRow + nx) * 4 + 3] > 8 {
                                visited[idx] = 1
                                queue[tail] = idx
                                tail += 1
                            }
                        }
                    }
                }
                // Zero out any disconnected marginal bleed islands
                for ly in 0..<ch {
                    let pRow = (y0 + ly) * sheetW + x0
                    let lRow = ly * cw
                    for lx in 0..<cw where visited[lRow + lx] == 0 {
                        let pIdx = (pRow + lx) * 4
                        if pixels[pIdx + 3] > 0 {
                            pixels[pIdx] = 0; pixels[pIdx + 1] = 0; pixels[pIdx + 2] = 0; pixels[pIdx + 3] = 0
                        }
                    }
                }
            }
        }
    }

    func frameCount(_ row: AtlasRow) -> Int {
        guard row.rawValue < rowCounts.count else { return 0 }
        return rowCounts[row.rawValue]
    }

    /// Selects `(row, col, mirrorX)` for the current `Animator` state.
    func selectCell(_ a: Animator, gazeEnabled: Bool) -> (row: Int, col: Int, mirror: Bool) {
        if rows == 1 { return (0, 0, cos(a.heading) < 0) }

        func pick(_ r: AtlasRow, index: Int) -> (Int, Int, Bool) {
            let n = frameCount(r)
            guard n > 0 else { return (0, 0, false) }
            let c = min(max(0, index), n - 1)
            return (r.rawValue, rawFrames[r.rawValue][c] != nil ? c : 0, false)
        }
        func loop(_ r: AtlasRow, progress: Float) -> (Int, Int, Bool) {
            let n = frameCount(r)
            guard n > 0 else { return (0, 0, false) }
            return pick(r, index: Int(frac(progress) * Float(n)) % n)
        }

        switch a.act {
        case .gaze:
            if hasLookDirections {
                let idx = Self.directionIndex(heading: a.gazeHeading ?? a.heading)
                return (9 + idx / 8, idx % 8, false)
            }
            return loop(.idle, progress: a.time * 0.85)

        case .idle:
            if gazeEnabled, hasLookDirections, a.idleSeconds < 1.35 {
                let idx = Self.directionIndex(heading: a.gazeHeading ?? a.heading)
                let r = 9 + idx / 8, c = idx % 8
                if r < rows, rawFrames[r][c] != nil { return (r, c, false) }
            }
            return idleBlinkCell(time: a.time)

        case .walk, .run:
            let right = cos(a.heading) >= -0.05
            if right, frameCount(.runRight) > 0 {
                return loop(.runRight, progress: a.phase)
            } else if !right, frameCount(.runLeft) > 0 {
                return loop(.runLeft, progress: a.phase)
            } else if frameCount(.runRight) > 0 {
                let cell = loop(.runRight, progress: a.phase)
                return (cell.0, cell.1, !right)
            }
            return loop(.idle, progress: a.phase)

        case .leftPaw:
            let n = max(1, frameCount(.waving))
            if a.held { return pick(.waving, index: min(1, n - 1)) }
            let k = clamp01(a.t / (Act.leftPaw.duration ?? 0.44))
            return pick(.waving, index: min(n - 1, Int(k * Float(n))))

        case .rightPaw, .bothPaws:
            let n = max(1, frameCount(.jumping))
            if a.held { return pick(.jumping, index: min(2, n - 1)) }
            let dur = a.act.duration ?? 0.48
            let k = clamp01(a.t / dur)
            return pick(.jumping, index: min(n - 1, Int(k * Float(n))))

        case .drag:
            if frameCount(.working) > 0 { return loop(.working, progress: a.phase * 0.9) }
            return loop(cos(a.heading) >= 0 ? .runRight : .runLeft, progress: a.phase)

        case .roll:
            if frameCount(.jumping) > 0 { return loop(.jumping, progress: abs(a.rollAngle) * 0.22) }
            return loop(.waving, progress: a.time * 1.8)

        case .purr:
            if frameCount(.waving) > 0 { return loop(.waving, progress: a.time * 1.6) }
            return idleBlinkCell(time: a.time)

        case .fall:
            let n = max(1, frameCount(.failed))
            let k = clamp01(a.t / 1.4)
            return pick(.failed, index: min(n - 1, Int(k * Float(n))))

        case .loading:
            if frameCount(.review) > 0 { return loop(.review, progress: a.time * 0.95) }
            if frameCount(.working) > 0 { return loop(.working, progress: a.time * 1.1) }
            return idleBlinkCell(time: a.time)

        case .sit:
            if frameCount(.waiting) > 0 { return loop(.waiting, progress: a.time * 0.85) }
            return idleBlinkCell(time: a.time)

        case .stretch, .wake:
            let dur = a.act.duration ?? 1.0
            let k = clamp01(a.t / dur)
            if k < 0.55, frameCount(.jumping) > 0 {
                return pick(.jumping, index: min(frameCount(.jumping) - 1, Int((k / 0.55) * Float(frameCount(.jumping)))))
            } else if frameCount(.waving) > 0 {
                let q = (k - 0.55) / 0.45
                return pick(.waving, index: min(frameCount(.waving) - 1, Int(q * Float(frameCount(.waving)))))
            }
            return idleBlinkCell(time: a.time)

        case .sleep:
            // Settled cozy resting pose: final settled frame of failed or waiting, or closed-eye blink frame
            let nWait = frameCount(.waiting)
            if nWait >= 2 { return pick(.waiting, index: nWait - 1) }
            return pick(.idle, index: min(2, max(0, frameCount(.idle) - 1)))

        case .meow:
            if frameCount(.waving) > 0 { return loop(.waving, progress: a.t * 1.35) }
            return idleBlinkCell(time: a.time)
        }
    }

    /// Faithful Codex v2 variable-cadence idle blink loop (280, 110, 110, 140, 140, 320, 400 ms).
    private func idleBlinkCell(time: Float) -> (Int, Int, Bool) {
        let n = max(1, frameCount(.idle))
        let weights: [Float] = [0.42, 0.11, 0.11, 0.14, 0.14, 0.34, 0.45, 0.30]
        let slice = Array(weights.prefix(n))
        let total = max(0.2, slice.reduce(0, +))
        var rem = frac(time / total) * total
        for (i, w) in slice.enumerated() {
            if rem <= w { return (0, rawFrames[0][i] != nil ? i : 0, false) }
            rem -= w
        }
        return (0, 0, false)
    }

    /// Converts math ground heading (`0` = +x right, `+pi/2` = +y up, `-pi/2` = -y down) to 16 clockwise steps (`0` = 12 o'clock up).
    static func directionIndex(heading: Float) -> Int {
        let cw = atan2(cos(heading), sin(heading))
        let pos = cw >= 0 ? cw : cw + 2 * .pi
        return Int((pos / (2 * .pi) * 16.0).rounded()) % 16
    }

    /// Returns a frame with optional crisp 2D sticker outline, cached per cell & outline style.
    func image(for a: Animator, style s: Style) -> CGImage? {
        let cell = selectCell(a, gazeEnabled: s.gazeTracking)
        return frameImage(row: cell.row, col: cell.col, mirror: cell.mirror, outlineHex: s.outline, outlineWidth: s.outlineWidth)
    }

    func frameImage(row: Int, col: Int, mirror: Bool = false, outlineHex: String = "FFFFFF", outlineWidth: Float = 0) -> CGImage? {
        guard row < rows, col < cols, let base0 = rawFrames[row][col] ?? rawFrames[0][0] else { return nil }
        let base: CGImage
        if mirror {
            let mKey = row * 16 + col
            if let hit = mirroredCache[mKey] { base = hit }
            else if let flipped = Self.flipHorizontal(base0) { mirroredCache[mKey] = flipped; base = flipped }
            else { base = base0 }
        } else {
            base = base0
        }
        let ow = max(0, outlineWidth)
        guard ow > 0.04 else { return base }
        let qWidth = Int((ow * 10).rounded())
        let cacheKey = "\(row):\(col):\(mirror ? 1 : 0):\(outlineHex):\(qWidth)"
        if let hit = styledCache[cacheKey] { return hit }
        if styledCache.count > 110 { styledCache.removeAll() }
        let outlined = Self.applyStickerOutline(base, hex: outlineHex, radius: CGFloat(ow) * 2.8) ?? base
        styledCache[cacheKey] = outlined
        return outlined
    }

    func headPortrait(outlineHex: String, outlineWidth: Float) -> CGImage? {
        guard let idle0 = rawFrames[0][0],
              let cropped = idle0.cropping(to: headCropRect) else { return rawFrames[0][0] }
        if outlineWidth > 0.05 {
            return Self.applyStickerOutline(cropped, hex: outlineHex, radius: CGFloat(outlineWidth) * 2.4) ?? cropped
        }
        return cropped
    }

    private static func flipHorizontal(_ img: CGImage) -> CGImage? {
        let w = img.width, h = img.height
        guard let c = CGContext(
            data: nil, width: w, height: h, bitsPerComponent: 8, bytesPerRow: 0,
            space: CGColorSpace(name: CGColorSpace.sRGB)!,
            bitmapInfo: CGImageAlphaInfo.premultipliedLast.rawValue
        ) else { return nil }
        c.translateBy(x: CGFloat(w), y: 0)
        c.scaleBy(x: -1, y: 1)
        c.draw(img, in: CGRect(x: 0, y: 0, width: w, height: h))
        return c.makeImage()
    }

    static func applyStickerOutline(_ img: CGImage, hex: String, radius: CGFloat) -> CGImage? {
        let pad = Int(ceil(radius)) + 2
        let w = img.width + pad * 2, h = img.height + pad * 2
        let makeCtx = {
            CGContext(
                data: nil, width: w, height: h, bitsPerComponent: 8, bytesPerRow: 0,
                space: CGColorSpace(name: CGColorSpace.sRGB)!,
                bitmapInfo: CGImageAlphaInfo.premultipliedLast.rawValue
            )
        }
        guard let maskCtx = makeCtx(), let outCtx = makeCtx() else { return nil }
        let drawRect = CGRect(x: pad, y: pad, width: img.width, height: img.height)
        maskCtx.draw(img, in: drawRect)
        maskCtx.setBlendMode(.sourceIn)
        maskCtx.setFillColor(NSColor(hex: hex).cgColor)
        maskCtx.fill(CGRect(x: 0, y: 0, width: w, height: h))
        guard let silhouette = maskCtx.makeImage() else { return nil }

        let samples = 16
        for i in 0..<samples {
            let ang = CGFloat(i) / CGFloat(samples) * 2 * .pi
            outCtx.draw(silhouette, in: CGRect(x: cos(ang) * radius, y: sin(ang) * radius, width: CGFloat(w), height: CGFloat(h)))
        }
        outCtx.draw(img, in: drawRect)
        return outCtx.makeImage()
    }
}
