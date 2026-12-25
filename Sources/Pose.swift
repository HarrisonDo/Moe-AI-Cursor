import Foundation
import simd

typealias V2 = SIMD2<Float>

/// Logical canvas coordinates: 240 x 220 units, character feet anchored at (120, 58), y pointing up.
let canvasW: Float = 240, canvasH: Float = 220
let originU = V2(120, 58)
func projectGround(_ x: Float, _ y: Float) -> V2 { V2(x, y * 0.42) }

func clamp01(_ x: Float) -> Float { min(max(x, 0), 1) }
func smooth(_ x: Float) -> Float { let t = clamp01(x); return t * t * (3 - 2 * t) }
func frac(_ x: Float) -> Float { x - floor(x) }
func wrapAngle(_ a: Float) -> Float {
    var x = a.truncatingRemainder(dividingBy: 2 * .pi)
    if x > .pi { x -= 2 * .pi }
    if x < -.pi { x += 2 * .pi }
    return x
}

enum Act: String, CaseIterable, Identifiable {
    case idle, gaze, walk, run, sit, loading, sleep, wake, leftPaw, rightPaw, bothPaws, drag, fall, purr, stretch, meow, roll
    var id: String { rawValue }
    var label: String {
        switch self {
        case .idle: return "待机"
        case .gaze: return "16向追视"
        case .walk: return "漫步"
        case .run: return "小跑"
        case .sit: return "等待"
        case .loading: return "思考检视"
        case .sleep: return "打瞌睡"
        case .wake: return "睡醒"
        case .leftPaw: return "左键轻点"
        case .rightPaw: return "右键跳跃"
        case .bothPaws: return "中键欢跃"
        case .drag: return "拖拽干活"
        case .fall: return "摇晕了"
        case .purr: return "摸头贴贴"
        case .stretch: return "伸懒腰"
        case .meow: return "气泡说话"
        case .roll: return "滚轮弹跳"
        }
    }
    /// Length of one play; nil = loops as long as the situation lasts.
    var duration: Float? {
        switch self {
        case .leftPaw, .rightPaw: return 0.44
        case .bothPaws: return 0.52
        case .fall: return 2.4
        case .purr: return 2.0
        case .stretch: return 1.25
        case .wake: return 0.85
        case .meow: return 1.5
        default: return nil
        }
    }
}

/// Tracks what the AI girl is doing, frame timing, gaze heading, and dialogue index.
final class Animator {
    private(set) var act = Act.idle
    private(set) var t: Float = 0
    private(set) var time: Float = 0
    private(set) var talkSeed: Int = 0
    var heading: Float = -2.3        // ground angle; 0 = right, +pi/2 = up, -pi/2 = down (towards viewer)
    var gazeHeading: Float? = nil    // fine-grained mouse nudge angle for 16-direction gaze tracking
    var phase: Float = 0             // walk / run / work cycle [0, 1)
    var gait: Float = 1.3            // cycles per second, driven by Follower velocity
    var held = false                 // mouse button held: hold click contact frame
    var rollAngle: Float = 0
    var rollSpeed: Float = 5
    var loudness: Float = 0.7
    var idleSeconds: Double = 2.0    // < 1.35s in .idle engages 16-direction pointer gaze

    var finished: Bool { act.duration.map { t >= $0 } ?? false }

    func play(_ a: Act, restart: Bool = false) {
        guard a != act || restart else { return }
        act = a
        t = 0
        if a == .roll { rollAngle = 0 }
        if a == .meow || a == .purr { talkSeed &+= 1 }
    }

    func seek(_ x: Float) {
        t = x
        time = x
        phase = frac(x * gait)
        rollAngle = x * rollSpeed
        if act == .gaze { heading = wrapAngle(.pi / 2 - x * 1.8) }
    }

    func step(_ dt: Float) {
        time += dt
        let d = act.duration
        if held, act == .leftPaw || act == .rightPaw || act == .bothPaws, t > 0.16 {
            t = 0.16
        } else {
            t += dt
        }
        if let d, t > d { t = d }
        phase = frac(phase + gait * dt)
        if act == .roll { rollAngle += rollSpeed * dt }
        if act == .gaze { heading = wrapAngle(heading - dt * 2.1) }
    }
}
