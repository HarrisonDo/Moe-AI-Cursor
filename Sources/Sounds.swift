import AVFoundation

/// Short cute anime UI & voice sounds for cursor actions.
final class Sounds {
    static let shared = Sounds()
    static let names = ["tap", "tap2", "roll", "purr", "fall"] + VoiceKind.allCases.map { "voice-\($0.rawValue)" }

    static func name(_ a: Act, _ voice: VoiceKind) -> String? {
        switch a {
        case .leftPaw, .bothPaws: return "tap"
        case .rightPaw: return "tap2"
        case .roll, .purr, .fall: return a.rawValue
        case .meow: return "voice-\(voice.rawValue)"
        default: return nil
        }
    }

    private let queue = DispatchQueue(label: "moeaicursor.sounds", qos: .userInteractive)
    private var players: [String: [AVAudioPlayer]] = [:]

    func play(_ a: Act, _ voice: VoiceKind, volume: Double) {
        guard let n = Self.name(a, voice) else { return }
        queue.async { _ = self.start(n, Float(volume)) }
    }

    /// For self-tests: loads and plays every sound silently, returning any missing/corrupt sound names.
    func broken() -> [String] { queue.sync { Self.names.filter { !start($0, 0) } } }

    private func start(_ n: String, _ volume: Float) -> Bool {
        if players[n] == nil {
            let url = Bundle.main.url(forResource: n, withExtension: "wav", subdirectory: "Sounds")
                ?? URL(fileURLWithPath: FileManager.default.currentDirectoryPath).appendingPathComponent("Sounds/\(n).wav")
            guard FileManager.default.fileExists(atPath: url.path) else { return false }
            players[n] = (0..<(n.hasPrefix("tap") ? 4 : 1)).compactMap { _ in try? AVAudioPlayer(contentsOf: url) }
        }
        guard let l = players[n], let p = l.first(where: { !$0.isPlaying }) ?? l.first else { return false }
        if p.isPlaying {
            if l.count == 1, p.currentTime < 0.35 { return true }
            p.currentTime = 0
        }
        p.volume = volume
        return p.play()
    }
}
