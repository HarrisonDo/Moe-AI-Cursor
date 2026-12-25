import AppKit
import QuartzCore

private final class FXLayer: CALayer {
    var paint: ((CGContext) -> Void)?
    override func draw(in c: CGContext) {
        c.scaleBy(x: bounds.width / CGFloat(canvasW), y: bounds.height / CGFloat(canvasH))
        paint?(c)
    }
}

/// Computes secondary squash/stretch/bounce motion & anchor metrics shared by live `CatView` and offline `Still`.
struct SpritePlacement {
    var image: CGImage?
    var anchor: CGPoint       // in CALayer [0, 1] bottom-left coordinates
    var position: CGPoint     // in canvas units (240 x 220)
    var size: CGSize          // in canvas units
    var rotation: CGFloat
    var scaleX: CGFloat
    var scaleY: CGFloat
    var shadowRect: CGRect    // in canvas units
    var headCenter: V2        // in canvas units, for speech bubbles & stars
    var headTop: Float        // in canvas units, for Zzz & hearts
    var tapPoint: V2          // in canvas units, near the cursor hotspot for click sparkles
}

enum CharacterLayout {
    static func compute(_ a: Animator, _ s: Style) -> SpritePlacement {
        let t = CGFloat(a.t), T = CGFloat(a.time), w = CGFloat(a.phase) * 2 * .pi
        let facingLeft: CGFloat = cos(a.heading) < 0 ? 1 : -1

        // Secondary elastic physics layered subtly on top of sprite animations
        var dx: CGFloat = 0, dy: CGFloat = 0, rot: CGFloat = 0, sx: CGFloat = 1, sy: CGFloat = 1
        switch a.act {
        case .walk:
            dy = abs(sin(w)) * 2.2
            rot = sin(w) * 0.035
        case .run:
            dy = abs(sin(w)) * 3.8
            rot = facingLeft * 0.045 + sin(w) * 0.03
            sy = 1 + abs(sin(w)) * 0.035; sx = 2 - sy
        case .drag:
            dy = abs(sin(w)) * 1.8
            rot = -facingLeft * 0.06
        case .leftPaw:
            let k = t < 0.08 ? t / 0.08 : max(0, 1 - (t - 0.08) / 0.32)
            sy = 1 - 0.11 * k; sx = 1 + 0.09 * k
            rot = facingLeft * 0.09 * k
        case .rightPaw, .bothPaws:
            let k = sin(min(1, t / 0.44) * .pi)
            dy = k * 10
            sy = 1 + 0.08 * k; sx = 1 - 0.05 * k
        case .purr:
            rot = sin(T * 14) * 0.075
            dx = sin(T * 34) * 0.7
            sy = 1 + abs(sin(T * 10)) * 0.045; sx = 2 - sy
        case .fall:
            if t < 0.45 {
                rot = sin(t * 28) * 0.16
                dy = 4
            } else {
                let settle = min(1, (t - 0.45) / 0.4)
                sy = 1 - 0.08 * settle; sx = 1 + 0.06 * settle
            }
        case .roll:
            let bounce = abs(sin(CGFloat(a.rollAngle) * 0.65))
            dy = bounce * 9
            rot = sin(CGFloat(a.rollAngle) * 0.65) * 0.14
            sy = 1 + bounce * 0.07; sx = 2 - sy
        case .sleep:
            let k = min(1, t * 1.8)
            let breathe = sin(T * 1.7) * 0.025
            sy = 1 - 0.10 * k + breathe
            sx = 1 + 0.06 * k - breathe * 0.6
            rot = facingLeft * 0.05 * k
        case .meow:
            let pop = sin(min(1, t / 0.32) * .pi)
            sy = 1 + pop * 0.09; sx = 2 - sy
        case .stretch, .wake:
            let pop = sin(min(1, t / 0.85) * .pi)
            sy = 1 + pop * 0.11; sx = 2 - sy
        case .loading:
            rot = sin(T * 2.6) * 0.04
        default:
            let breathe = sin(T * 2.3) * 0.014
            sy = 1 + breathe; sx = 1 - breathe * 0.5
        }

        let userScale = CGFloat(s.characterScale)
        if s.kind == .spritePack, let atlas = SpriteAtlas.load(for: s) {
            let img = atlas.image(for: a, style: s)
            let aspect = CGFloat(atlas.cellW) / CGFloat(max(1, atlas.cellH))
            let baseH: CGFloat = 108 * atlas.normScale * userScale
            let baseW: CGFloat = baseH * aspect
            let shadowW = min(76, max(40, baseW * 0.48)) * sx * (1 - min(0.35, dy / 40))
            let shadowRect = CGRect(x: 120 - shadowW * 0.5 + dx * 0.5, y: 51, width: shadowW, height: 13)
            let charHeightAboveFeet = Float(baseH * atlas.headTopFraction * sy)
            let headTop = 58 + Float(dy) + charHeightAboveFeet
            let headCenter = V2(120 + Float(dx), 58 + Float(dy) + charHeightAboveFeet * 0.66)
            let reach = projectGround(cos(a.heading) * 33, sin(a.heading) * 33)
            let tap = V2(120 + reach.x, 58 + reach.y)
            return SpritePlacement(
                image: img,
                anchor: atlas.anchor,
                position: CGPoint(x: 120 + dx, y: 58 + dy),
                size: CGSize(width: baseW, height: baseH),
                rotation: rot,
                scaleX: sx,
                scaleY: sy,
                shadowRect: shadowRect,
                headCenter: headCenter,
                headTop: headTop,
                tapPoint: tap
            )
        } else {
            let img = Sticker.image(s)
            let D: CGFloat = 86 * userScale
            if cos(a.heading) > 0, s.imageFile != nil { sx = -sx }
            let shadowW = 58 * userScale * abs(sx)
            let shadowRect = CGRect(x: 120 - shadowW * 0.5 + dx, y: 51, width: shadowW, height: 14)
            let reach = projectGround(cos(a.heading) * 33, sin(a.heading) * 33)
            return SpritePlacement(
                image: img,
                anchor: CGPoint(x: 0.5, y: s.imageFile == nil ? 0.18 : 0.08),
                position: CGPoint(x: 120 + dx, y: 58 + dy),
                size: CGSize(width: D, height: D),
                rotation: rot,
                scaleX: sx,
                scaleY: sy,
                shadowRect: shadowRect,
                headCenter: V2(120 + Float(dx), 58 + Float(dy + D * 0.58)),
                headTop: 58 + Float(dy + D * 0.88),
                tapPoint: V2(120 + reach.x, 58 + reach.y)
            )
        }
    }
}

/// Live CoreAnimation view rendering the active AI Girl cursor companion and particle effects.
final class CatView: NSView {
    private let spriteShadow = CAShapeLayer()
    private let sprite = CALayer()
    private let fx = FXLayer()
    private var fxShown = false

    override init(frame: NSRect) {
        super.init(frame: frame)
        wantsLayer = true
        spriteShadow.fillColor = NSColor(white: 0, alpha: 0.15).cgColor
        sprite.magnificationFilter = .trilinear
        sprite.minificationFilter = .trilinear
        for l in [spriteShadow, sprite, fx] as [CALayer] {
            l.actions = [
                "contents": NSNull(), "bounds": NSNull(), "position": NSNull(),
                "anchorPoint": NSNull(), "transform": NSNull(), "hidden": NSNull(), "path": NSNull()
            ]
            layer!.addSublayer(l)
        }
    }
    required init?(coder: NSCoder) { fatalError() }
    override func hitTest(_ point: NSPoint) -> NSView? { nil }

    private func arrange() {
        let k = window?.backingScaleFactor ?? 2
        if fx.frame != bounds || fx.contentsScale != k {
            fx.frame = bounds
            fx.contentsScale = k
            sprite.contentsScale = k
            spriteShadow.contentsScale = k
        }
    }

    func render(_ a: Animator, _ s: Style, showGuide: Bool = false) {
        guard bounds.width > 4 else { return }
        CATransaction.begin()
        CATransaction.setDisableActions(true)
        defer { CATransaction.commit() }
        arrange()

        let u = bounds.width / CGFloat(canvasW)
        let p = CharacterLayout.compute(a, s)
        if sprite.contents as AnyObject? !== p.image { sprite.contents = p.image }

        let sr = CGRect(x: p.shadowRect.minX * u, y: p.shadowRect.minY * u, width: p.shadowRect.width * u, height: p.shadowRect.height * u)
        spriteShadow.path = CGPath(ellipseIn: sr, transform: nil)
        sprite.bounds = CGRect(x: 0, y: 0, width: p.size.width * u, height: p.size.height * u)
        sprite.anchorPoint = p.anchor
        sprite.position = CGPoint(x: p.position.x * u, y: p.position.y * u)
        sprite.transform = CATransform3DScale(CATransform3DMakeRotation(p.rotation, 0, 0, 1), p.scaleX, p.scaleY, 1)

        let want = Effects.active(a) || showGuide
        if want {
            fx.paint = { Effects.draw($0, a, p, s, showGuide: showGuide) }
            fx.setNeedsDisplay()
            fx.displayIfNeeded()
        } else if fxShown {
            fx.paint = nil
            fx.setNeedsDisplay()
            fx.displayIfNeeded()
        }
        fxShown = want
    }
}
