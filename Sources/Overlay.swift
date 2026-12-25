import AppKit
import CoreAudio
import QuartzCore

/// Hides the real arrow system-wide while preserving semantic pointers (I-beam, pointing hand, resize).
enum SystemPointer {
    private typealias Conn = @convention(c) () -> Int32
    private typealias SetProp = @convention(c) (Int32, Int32, CFString, CFTypeRef) -> Int32
    private static var hidden = 0
    private static let ready: Bool = {
        let h = dlopen(nil, RTLD_NOW)
        guard let a = dlsym(h, "_CGSDefaultConnection") ?? dlsym(h, "CGSMainConnectionID"),
              let b = dlsym(h, "CGSSetConnectionProperty") else { return false }
        let c = unsafeBitCast(a, to: Conn.self)()
        return unsafeBitCast(b, to: SetProp.self)(c, c, "SetsCursorInBackground" as CFString, kCFBooleanTrue) == 0
    }()
    private static let isVisible: (@convention(c) () -> UInt32)? = dlsym(dlopen(nil, RTLD_NOW), "CGCursorIsVisible").map { unsafeBitCast($0, to: (@convention(c) () -> UInt32).self) }
    static var visible: Bool { (isVisible?() ?? 1) != 0 }

    static func hide() {
        guard ready else { return }
        if hidden == 0 {
            if CGDisplayHideCursor(CGMainDisplayID()) == .success { hidden = 1 }
        } else if visible {
            CGDisplayShowCursor(CGMainDisplayID())
            CGDisplayHideCursor(CGMainDisplayID())
        }
    }
    static func show() {
        if hidden > 0 {
            CGDisplayShowCursor(CGMainDisplayID())
            hidden = 0
        }
    }
}

enum SystemVolume {
    static func read() -> Float? {
        var dev = AudioDeviceID(0), n = UInt32(MemoryLayout<AudioDeviceID>.size)
        var a = AudioObjectPropertyAddress(mSelector: kAudioHardwarePropertyDefaultOutputDevice, mScope: kAudioObjectPropertyScopeGlobal, mElement: kAudioObjectPropertyElementMain)
        guard AudioObjectGetPropertyData(AudioObjectID(kAudioObjectSystemObject), &a, 0, nil, &n, &dev) == noErr else { return nil }
        var v = Float32(0); n = 4
        a = AudioObjectPropertyAddress(mSelector: AudioObjectPropertySelector(0x766D7663), mScope: kAudioDevicePropertyScopeOutput, mElement: kAudioObjectPropertyElementMain)
        guard AudioObjectGetPropertyData(dev, &a, 0, nil, &n, &v) == noErr else { return nil }
        var mute = UInt32(0); n = 4
        a.mSelector = kAudioDevicePropertyMute
        if AudioObjectGetPropertyData(dev, &a, 0, nil, &n, &mute) == noErr, mute == 1 { return 0 }
        return v
    }
}

func overlayWindow(_ size: CGSize, level: Int) -> NSWindow {
    let w = NSPanel(contentRect: CGRect(origin: .zero, size: size), styleMask: [.borderless, .nonactivatingPanel], backing: .buffered, defer: false)
    w.isOpaque = false; w.backgroundColor = .clear; w.hasShadow = false; w.ignoresMouseEvents = true; w.hidesOnDeactivate = false; w.isReleasedWhenClosed = false
    w.level = NSWindow.Level(level); w.animationBehavior = .none
    w.collectionBehavior = [.canJoinAllSpaces, .stationary, .fullScreenAuxiliary, .ignoresCycle]
    return w
}

final class Overlay: NSObject {
    let follower = Follower()
    private let cat = CatView(frame: .zero)
    private let win = overlayWindow(CGSize(width: 100, height: 100), level: 2001)
    private let dotWin = overlayWindow(CGSize(width: 96, height: 96), level: 2002)
    private let dot = CALayer(), glyph = CALayer()
    private var link: CADisplayLink?, before: CFTimeInterval = 0, slow: Double = 0, tick = 0
    private var counts: [UInt32] = [0, 0, 0], keys: UInt32 = 0, typingHidden = false, fade: CGFloat = 1
    private var scroll: CGFloat = 0, monitors: [Any] = [], volume: Float?, volumeEvent: Float?, busyUntil: CFTimeInterval = 0, menuOpen = false, observers: [NSObjectProtocol] = []
    private var arrowSig = "", glyphSig = "", dotHex = ""
    let toy = PropToy()
    /// Self-test only: replaces the real mouse.
    var script: ((Double) -> MouseSample?)?
    private var scriptT = 0.0
    private(set) var running = false
    var model: Model!

    override init() {
        super.init()
        win.contentView = cat
        let v = NSView(); v.wantsLayer = true; dotWin.contentView = v
        dot.bounds = CGRect(x: 0, y: 0, width: 9, height: 9); dot.cornerRadius = 4.5; dot.position = CGPoint(x: 48, y: 48)
        dot.borderWidth = 1.6; dot.borderColor = NSColor.white.cgColor
        dot.backgroundColor = NSColor(hex: "3B82F6").withAlphaComponent(0.95).cgColor
        dot.shadowOpacity = 0.32; dot.shadowRadius = 1.8; dot.shadowOffset = .zero
        v.layer!.addSublayer(dot); v.layer!.addSublayer(glyph)
    }

    func start() {
        guard !running else { return }
        running = true; before = 0
        counts = readCounts(); keys = CGEventSource.counterForEventType(.combinedSessionState, eventType: .keyDown)
        volume = SystemVolume.read(); arrowSig = Self.signature(NSCursor.arrow)
        follower.jump(to: CGPoint(x: NSEvent.mouseLocation.x + 60, y: NSEvent.mouseLocation.y + 30))
        win.orderFrontRegardless(); dotWin.orderFrontRegardless()
        let onScroll: (NSEvent) -> Void = { [weak self] e in self?.scroll += e.scrollingDeltaY == 0 ? e.scrollingDeltaX : e.scrollingDeltaY }
        if let g = NSEvent.addGlobalMonitorForEvents(matching: .scrollWheel, handler: onScroll) { monitors.append(g) }
        if let l = NSEvent.addLocalMonitorForEvents(matching: .scrollWheel, handler: { onScroll($0); return $0 }) { monitors.append(l) }
        let nc = NSWorkspace.shared.notificationCenter
        observers = [
            nc.addObserver(forName: NSWorkspace.willLaunchApplicationNotification, object: nil, queue: .main) { [weak self] _ in self?.busyUntil = CACurrentMediaTime() + 12 },
            nc.addObserver(forName: NSWorkspace.didLaunchApplicationNotification, object: nil, queue: .main) { [weak self] _ in self?.busyUntil = min(self?.busyUntil ?? 0, CACurrentMediaTime() + 0.8) }
        ]
        makeLink()
    }

    func stop() {
        guard running else { return }
        running = false; link?.invalidate(); link = nil
        monitors.forEach(NSEvent.removeMonitor); monitors = []
        observers.forEach(NSWorkspace.shared.notificationCenter.removeObserver); observers = []
        win.orderOut(nil); dotWin.orderOut(nil); toy.remove(); SystemPointer.show()
    }

    private func makeLink() {
        link?.invalidate()
        link = win.displayLink(target: self, selector: #selector(frame(_:)))
        link?.add(to: .main, forMode: .common)
    }

    private func readCounts() -> [UInt32] {
        [.leftMouseDown, .rightMouseDown, .otherMouseDown].map { CGEventSource.counterForEventType(.combinedSessionState, eventType: $0) }
    }
    private static func signature(_ c: NSCursor) -> String { "\(c.image.size)\(c.hotSpot)" }

    private func sample() -> MouseSample {
        var m = MouseSample(); m.p = NSEvent.mouseLocation
        let b = NSEvent.pressedMouseButtons; m.left = b & 1 != 0; m.right = b & 2 != 0; m.other = b & 4 != 0
        let c = readCounts()
        m.leftClicks = Int(c[0] &- counts[0]); m.rightClicks = Int(c[1] &- counts[1]); m.otherClicks = Int(c[2] &- counts[2]); counts = c
        m.scroll = scroll; scroll = 0; m.volume = volumeEvent; volumeEvent = nil
        m.busy = CACurrentMediaTime() < busyUntil; m.small = menuOpen
        return m
    }

    private func slowPoll() {
        if let v = SystemVolume.read() { if let o = volume, abs(o - v) > 0.004 { volumeEvent = v }; volume = v }
        let list = CGWindowListCopyWindowInfo([.optionOnScreenOnly], kCGNullWindowID) as? [[String: Any]] ?? []
        menuOpen = list.contains { ($0[kCGWindowLayer as String] as? Int) == 101 }
        let curStyle = model.current
        if dotHex != curStyle.accent {
            dotHex = curStyle.accent
            CATransaction.begin(); CATransaction.setDisableActions(true)
            dot.backgroundColor = NSColor(hex: curStyle.accent).withAlphaComponent(0.95).cgColor
            CATransaction.commit()
        }
        toy.syncStyle(curStyle)

        if model.showDot, let c = NSCursor.currentSystem {
            let sig = Self.signature(c)
            if sig != glyphSig {
                glyphSig = sig
                CATransaction.begin(); CATransaction.setDisableActions(true)
                if sig == arrowSig {
                    glyph.isHidden = true; dot.isHidden = false
                } else {
                    var r = CGRect(origin: .zero, size: c.image.size)
                    glyph.contents = c.image.cgImage(forProposedRect: &r, context: nil, hints: [.ctm: NSAffineTransform(transform: AffineTransform(scale: 2))])
                    glyph.frame = CGRect(x: 48 - c.hotSpot.x, y: 48 - (c.image.size.height - c.hotSpot.y), width: c.image.size.width, height: c.image.size.height)
                    glyph.isHidden = false; dot.isHidden = true
                }
                CATransaction.commit()
            }
        }
    }

    @objc private func frame(_ l: CADisplayLink) {
        let now = l.timestamp, dt = before == 0 ? 1 / 60.0 : min(0.05, now - before); before = now
        tick += 1; slow += dt
        if slow > 0.2 { slow = 0; if script == nil { slowPoll() } }
        var m: MouseSample
        if let s = script { scriptT += dt; guard let x = s(scriptT) else { NSApp.terminate(nil); return }; m = x } else { m = sample() }

        if model.hidePointer, script == nil { if tick % 6 == 0 { SystemPointer.hide() } } else { SystemPointer.show() }
        let k = CGFloat(model.size) / 100
        follower.size = k; follower.allowSleep = model.naps
        let wasP = follower.pos
        follower.step(dt, m)
        if script == nil, let c = follower.cue { model.sound(c) }

        let kc = CGEventSource.counterForEventType(.combinedSessionState, eventType: .keyDown)
        if kc != keys { keys = kc; if model.hideTyping, follower.idle > 0.3 { typingHidden = true } }
        if follower.idle < 0.05 { typingHidden = false }
        fade += ((typingHidden ? 0 : 1) - fade) * CGFloat(1 - exp(-10 * dt))
        win.alphaValue = fade * CGFloat(model.opacity)

        let q = k * follower.shrink
        let sz = CGSize(width: CGFloat(canvasW) * k, height: CGFloat(canvasH) * k)
        let o = CGPoint(x: follower.pos.x - CGFloat(originU.x) * k, y: follower.pos.y - CGFloat(originU.y) * k)
        if q < k * 0.995 {
            let r = follower.shrink
            win.setFrame(CGRect(x: follower.pos.x - CGFloat(originU.x) * q, y: follower.pos.y - CGFloat(originU.y) * q, width: sz.width * r, height: sz.height * r), display: false)
        } else if win.frame.size != sz {
            win.setFrame(CGRect(origin: o, size: sz), display: false)
        } else if o != win.frame.origin {
            win.setFrameOrigin(o)
        }
        cat.render(follower.anim, model.current)

        let showDot = model.showDot && model.hidePointer && !typingHidden
        dotWin.alphaValue = showDot ? 1 : 0
        dotWin.setFrameOrigin(CGPoint(x: m.p.x - 48, y: m.p.y - 48))
        toy.step(dt, pointer: m.p, held: m.left)

        let quiet = follower.idle > 1.5 && hypot(follower.pos.x - wasP.x, follower.pos.y - wasP.y) < 0.05 && !toy.moving
        let want: Float = follower.anim.act == .sleep && follower.idle > 45 ? 15 : (quiet ? 30 : 60)
        if l.preferredFrameRateRange.preferred != want {
            l.preferredFrameRateRange = CAFrameRateRange(minimum: min(15, want), maximum: want == 60 ? 120 : want, preferred: want)
        }
    }

    var windowNumber: Int { win.windowNumber }
}

/// Character-themed throwable desktop prop (e.g. DeepSeek Rice Bowl, "区" Plaque, Dragon Orb, Craft Book).
final class PropToy: NSObject {
    private var win: NSWindow?, view: PropToyView?
    private var c = CGPoint.zero, v = CGVector.zero, spin: CGFloat = 0, grabbed = false, lastP = CGPoint.zero
    private let r: CGFloat = 19
    var moving: Bool { win != nil && (grabbed || hypot(v.dx, v.dy) > 3) }
    var present: Bool { win != nil }

    func toss(from p: CGPoint, style: Style) {
        if win == nil {
            let w = overlayWindow(CGSize(width: 68, height: 68), level: 2000); w.ignoresMouseEvents = false
            let y = PropToyView(frame: CGRect(x: 0, y: 0, width: 68, height: 68)); y.owner = self
            w.contentView = y; win = w; view = y
        }
        syncStyle(style)
        c = CGPoint(x: p.x, y: p.y)
        v = CGVector(dx: .random(in: 360...600) * (Bool.random() ? 1 : -1), dy: .random(in: -280...280))
        win?.orderFrontRegardless(); place(); view?.needsDisplay = true
    }

    func syncStyle(_ style: Style) {
        guard let view else { return }
        if view.prop != style.prop || view.accentHex != style.accent {
            view.prop = style.prop
            view.accentHex = style.accent
            view.accent2Hex = style.accent2
            view.needsDisplay = true
        }
    }

    func remove() { win?.orderOut(nil); win = nil; view = nil }
    func grab() { grabbed = true; v = .zero }
    private func place() { win?.setFrameOrigin(CGPoint(x: c.x - 34, y: c.y - 34)) }

    func step(_ dt: Double, pointer p: CGPoint, held: Bool) {
        guard win != nil else { return }
        let d = CGFloat(dt), pv = CGVector(dx: (p.x - lastP.x) / max(0.001, d), dy: (p.y - lastP.y) / max(0.001, d)); lastP = p
        if grabbed {
            if held {
                v.dx += (pv.dx - v.dx) * 0.35; v.dy += (pv.dy - v.dy) * 0.35
                spin -= (p.x - c.x) / r * 0.65; c = p
            } else {
                grabbed = false
                let s = hypot(v.dx, v.dy)
                if s > 1600 { v.dx *= 1600 / s; v.dy *= 1600 / s }
            }
        } else {
            let ox = c.x - p.x, oy = c.y - p.y, dd = hypot(ox, oy), sp = hypot(pv.dx, pv.dy)
            if !held, dd < r + 5, sp > 380 {
                let n = max(dd, 1), push = min(720, sp * 0.45)
                v = CGVector(dx: ox / n * push * 0.4 + pv.dx / sp * push, dy: oy / n * push * 0.4 + pv.dy / sp * push)
            }
            c.x += v.dx * d; c.y += v.dy * d; spin -= v.dx * d / (r * 1.4)
            let f = CGFloat(exp(-1.55 * dt)); v.dx *= f; v.dy *= f
            if hypot(v.dx, v.dy) < 3 { v = .zero }
            let scr = (NSScreen.screens.first { $0.frame.contains(c) }
                ?? NSScreen.screens.min { a, b in hypot(a.frame.midX - c.x, a.frame.midY - c.y) < hypot(b.frame.midX - c.x, b.frame.midY - c.y) })?.visibleFrame ?? .zero
            let b = scr.insetBy(dx: r, dy: r)
            if c.x < b.minX { c.x = b.minX; v.dx = abs(v.dx) * 0.72 }
            if c.x > b.maxX { c.x = b.maxX; v.dx = -abs(v.dx) * 0.72 }
            if c.y < b.minY { c.y = b.minY; v.dy = abs(v.dy) * 0.72 }
            if c.y > b.maxY { c.y = b.maxY; v.dy = -abs(v.dy) * 0.72 }
        }
        if moving { place(); view?.spin = spin; view?.needsDisplay = true }
    }
}

final class PropToyView: NSView {
    weak var owner: PropToy?
    var spin: CGFloat = 0
    var prop: PropKind = .riceBowl
    var accentHex: String = "3B82F6"
    var accent2Hex: String = "7DD3FC"

    override func acceptsFirstMouse(for e: NSEvent?) -> Bool { true }
    override func hitTest(_ p: NSPoint) -> NSView? { hypot(p.x - 34, p.y - 34) < 23 ? self : nil }
    override func mouseDown(with e: NSEvent) { owner?.grab() }
    override func rightMouseDown(with e: NSEvent) { owner?.remove() }

    override func draw(_ d: NSRect) {
        guard let c = NSGraphicsContext.current?.cgContext else { return }
        let accent = NSColor(hex: accentHex)
        let accent2 = NSColor(hex: accent2Hex)

        // Ground shadow
        c.setFillColor(NSColor(white: 0, alpha: 0.16).cgColor)
        c.fillEllipse(in: CGRect(x: 16, y: 8, width: 36, height: 11))

        c.saveGState()
        c.translateBy(x: 34, y: 35)
        c.rotate(by: spin)

        // Crisp anime sticker badge base
        let r: CGFloat = 20
        c.setFillColor(NSColor.white.cgColor)
        c.fillEllipse(in: CGRect(x: -r - 2.4, y: -r - 2.4, width: (r + 2.4) * 2, height: (r + 2.4) * 2))
        if let g = CGGradient(colorsSpace: CGColorSpace(name: CGColorSpace.sRGB), colors: [accent2.cgColor, accent.cgColor] as CFArray, locations: [0, 1]) {
            c.saveGState()
            c.addEllipse(in: CGRect(x: -r, y: -r, width: r * 2, height: r * 2))
            c.clip()
            c.drawLinearGradient(g, start: CGPoint(x: -r, y: r), end: CGPoint(x: r, y: -r), options: [])
            c.restoreGState()
        }
        c.setStrokeColor(accent.cgColor)
        c.setLineWidth(1.5)
        c.strokeEllipse(in: CGRect(x: -r, y: -r, width: r * 2, height: r * 2))

        switch prop {
        case .riceBowl:
            // Fluffy white rice mound + blue porcelain bowl ("吃白饭的大肥鱼")
            c.setFillColor(NSColor.white.cgColor)
            c.fillEllipse(in: CGRect(x: -13, y: -3, width: 26, height: 17))
            c.fillEllipse(in: CGRect(x: -9, y: 3, width: 18, height: 12))
            let bowl = CGMutablePath()
            bowl.move(to: CGPoint(x: -14, y: 1))
            bowl.addCurve(to: CGPoint(x: 14, y: 1), control1: CGPoint(x: -12, y: -15), control2: CGPoint(x: 12, y: -15))
            bowl.closeSubpath()
            c.addPath(bowl)
            c.setFillColor(NSColor(hex: "1D4ED8").cgColor)
            c.fillPath()
            c.setStrokeColor(NSColor.white.cgColor)
            c.setLineWidth(1.6)
            c.move(to: CGPoint(x: -11, y: -3)); c.addLine(to: CGPoint(x: 11, y: -3)); c.strokePath()

        case .signBoard:
            // Wooden plaque painted with bold 「区」
            let board = CGPath(roundedRect: CGRect(x: -13, y: -13, width: 26, height: 26), cornerWidth: 5, cornerHeight: 5, transform: nil)
            c.addPath(board)
            c.setFillColor(NSColor(hex: "FEF3C7").cgColor)
            c.fillPath()
            c.addPath(board)
            c.setStrokeColor(NSColor(hex: "92400E").cgColor)
            c.setLineWidth(2)
            c.strokePath()
            drawCenteredText(c, "区", size: 17, color: NSColor(hex: "1E3A8A"))

        default:
            let symbol: String
            switch prop {
            case .dragonOrb: symbol = "🔮"
            case .craftBook: symbol = "📖"
            case .twinStar: symbol = "🌟"
            case .darkAxe: symbol = "🪓"
            case .crescentMoon: symbol = "🌙"
            case .jadeScroll: symbol = "📜"
            case .coralCube: symbol = "🧊"
            case .driedFish: symbol = "🐟"
            default: symbol = "✦"
            }
            drawCenteredText(c, symbol, size: 22, color: .white)
        }
        c.restoreGState()
    }

    private func drawCenteredText(_ c: CGContext, _ s: String, size: CGFloat, color: NSColor) {
        let old = NSGraphicsContext.current
        NSGraphicsContext.current = NSGraphicsContext(cgContext: c, flipped: false)
        let font = Effects.bubbleFont(size)
        let attr = NSAttributedString(string: s, attributes: [.font: font, .foregroundColor: color])
        let z = attr.size()
        attr.draw(at: CGPoint(x: -z.width * 0.5, y: -z.height * 0.5))
        NSGraphicsContext.current = old
    }
}
