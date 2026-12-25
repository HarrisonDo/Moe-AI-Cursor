import AppKit
import Combine
import ServiceManagement
import UniformTypeIdentifiers

private struct ImportedDialogueFile: Codable {
    var tone: String?
    var templates: [String: [String]]?
}

final class Model: ObservableObject {
    /// Self-tests set MOEAICURSOR_DIR so tests never touch user preferences or original Cat Cursor settings.
    private let d = ProcessInfo.processInfo.environment["MOEAICURSOR_DIR"] == nil
        ? UserDefaults.standard
        : UserDefaults(suiteName: "local.moeaicursor.test")!
    private let file = Store.folder.appendingPathComponent("styles.json")

    @Published var custom: [Style] = [] { didSet { scheduleSave() } }
    @Published var selected: String { didSet { d.set(selected, forKey: "selected"); changed() } }
    @Published var enabled: Bool { didSet { d.set(enabled, forKey: "enabled"); onToggle?(enabled) } }
    @Published var size: Double { didSet { d.set(size, forKey: "size") } }
    @Published var opacity: Double { didSet { d.set(opacity, forKey: "opacity") } }
    @Published var hidePointer: Bool { didSet { d.set(hidePointer, forKey: "hidePointer") } }
    @Published var showDot: Bool { didSet { d.set(showDot, forKey: "showDot") } }
    @Published var hideTyping: Bool { didSet { d.set(hideTyping, forKey: "hideTyping") } }
    @Published var naps: Bool { didSet { d.set(naps, forKey: "naps") } }
    @Published var sounds: Bool { didSet { d.set(sounds, forKey: "sounds") } }
    @Published var soundVolume: Double { didSet { d.set(soundVolume, forKey: "soundVolume") } }
    @Published var loginError: String?
    @Published var importStatus: String?

    var onToggle: ((Bool) -> Void)?
    var onStyle: (() -> Void)?
    private var saving: DispatchWorkItem?

    init() {
        d.register(defaults: [
            "selected": "deepseek-maid",
            "enabled": true,
            "size": 76,
            "opacity": 1.0,
            "hidePointer": true,
            "showDot": true,
            "hideTyping": true,
            "naps": true,
            "sounds": true,
            "soundVolume": 0.45
        ])
        selected = d.string(forKey: "selected") ?? "deepseek-maid"
        enabled = d.bool(forKey: "enabled")
        size = d.double(forKey: "size")
        opacity = d.double(forKey: "opacity")
        hidePointer = d.bool(forKey: "hidePointer")
        showDot = d.bool(forKey: "showDot")
        hideTyping = d.bool(forKey: "hideTyping")
        naps = d.bool(forKey: "naps")
        sounds = d.bool(forKey: "sounds")
        soundVolume = d.double(forKey: "soundVolume")

        if let x = try? Data(contentsOf: file) {
            if let l = try? JSONDecoder().decode([Style].self, from: x) {
                custom = l
            } else {
                try? FileManager.default.copyItem(
                    at: file,
                    to: Store.folder.appendingPathComponent("styles-backup-\(Int(Date().timeIntervalSince1970)).json")
                )
            }
        }
    }

    var all: [Style] { Style.builtins + custom }
    var current: Style {
        custom.first { $0.id == selected }
            ?? Style.builtins.first { $0.id == selected }
            ?? Style.builtins[0]
    }

    /// Editing a built-in style creates a personal copy so built-in presets always stay intact.
    func edit(_ change: (inout Style) -> Void) {
        var s = current
        let old = s
        change(&s)
        guard s != old else { return }
        if s.isBuiltin {
            s.id = UUID().uuidString
            if s.name == old.name { s.name = "\(old.name) · 自定义" }
            custom.append(s)
            selected = s.id
        } else if let i = custom.firstIndex(where: { $0.id == s.id }) {
            custom[i] = s
            changed()
        }
    }

    func add(_ s: Style) { custom.append(s); selected = s.id }

    func duplicate() {
        var s = current
        s.id = UUID().uuidString
        let clean = s.name.replacingOccurrences(of: " · 自定义", with: "")
        s.name = "\(clean) · 副本"
        add(s)
    }

    func remove(_ s: Style) {
        custom.removeAll { $0.id == s.id }
        if s.isCustomPack, !custom.contains(where: { $0.packId == s.packId }) {
            try? FileManager.default.removeItem(at: Store.petsFolder.appendingPathComponent(s.packId))
            SpriteAtlas.invalidateCache()
        }
        if selected == s.id { selected = "deepseek-maid" }
    }

    func choosePicture() {
        let p = NSOpenPanel()
        p.allowedContentTypes = [.png, .jpeg, .gif, .webP, .heic, .tiff]
        p.message = "选择一张透明背景的二次元 Q 版 PNG / WebP 图片效果最佳。"
        guard p.runModal() == .OK, let u = p.url else { return }
        let name = UUID().uuidString + "." + u.pathExtension
        do {
            try FileManager.default.copyItem(at: u, to: Store.folder.appendingPathComponent(name))
            edit {
                $0.kind = .picture
                $0.imageFile = name
            }
        } catch {
            NSAlert(error: error).runModal()
        }
    }

    /// Imports a Codex Pet v2 / v1 or Petdex folder (`pet.json` + `spritesheet.webp`/`.png`) or standalone spritesheet file.
    func importPetPack() {
        let p = NSOpenPanel()
        p.canChooseDirectories = true
        p.canChooseFiles = true
        p.allowsMultipleSelection = false
        p.allowedContentTypes = [.folder, .json, .webP, .png]
        p.message = "选择包含 pet.json / spritesheet.webp 的角色文件夹，或直接选择精灵图集文件（兼容 Codex v2/v1 与 Petdex 400+ 开源角色）。"
        guard p.runModal() == .OK, let url = p.url else { return }
        do {
            let style = try installPack(from: url)
            add(style)
            importStatus = "已导入「\(style.name)」✦"
        } catch {
            importStatus = "导入失败：\(error.localizedDescription)"
        }
    }

    /// Scans `~/.codex/pets` and one-click imports any locally installed Codex pets.
    func scanCodexPets() {
        let codexDir = FileManager.default.homeDirectoryForCurrentUser.appendingPathComponent(".codex/pets")
        guard let items = try? FileManager.default.contentsOfDirectory(at: codexDir, includingPropertiesForKeys: [.isDirectoryKey], options: [.skipsHiddenFiles]) else {
            importStatus = "未检测到 ~/.codex/pets 目录，可使用上方按钮手动选择文件夹导入。"
            return
        }
        var added = 0
        for dir in items {
            let folderName = dir.lastPathComponent
            if custom.contains(where: { $0.packId == "codex-\(folderName)" }) { continue }
            if let s = try? installPack(from: dir, preferredPackId: "codex-\(folderName)") {
                custom.append(s)
                selected = s.id
                added += 1
            }
        }
        importStatus = added > 0 ? "成功从 ~/.codex/pets 导入 \(added) 款角色！" : "未发现新的可导入角色包。"
    }

    func installPack(from url: URL, preferredPackId: String? = nil) throws -> Style {
        var isDir: ObjCBool = false
        FileManager.default.fileExists(atPath: url.path, isDirectory: &isDir)
        let srcDir = isDir.boolValue ? url : url.deletingLastPathComponent()

        let sheetSource: URL
        if !isDir.boolValue, ["webp", "png"].contains(url.pathExtension.lowercased()) {
            sheetSource = url
        } else if let found = SpriteAtlas.resolveSpritesheet(in: srcDir) {
            sheetSource = found
        } else {
            throw NSError(domain: "MoeAICursor", code: 1, userInfo: [NSLocalizedDescriptionKey: "未找到 spritesheet.webp 或 spritesheet.png"])
        }

        let packId = preferredPackId ?? "pack-\(UUID().uuidString.prefix(8).lowercased())"
        let destDir = Store.petsFolder.appendingPathComponent(packId)
        try? FileManager.default.removeItem(at: destDir)
        try FileManager.default.createDirectory(at: destDir, withIntermediateDirectories: true)

        let destSheet = destDir.appendingPathComponent("spritesheet.\(sheetSource.pathExtension.lowercased())")
        try FileManager.default.copyItem(at: sheetSource, to: destSheet)

        var displayName = isDir.boolValue ? srcDir.lastPathComponent : url.deletingPathExtension().lastPathComponent
        var subtitle = "社区导入 Codex / Petdex 动态角色包"
        let manifestSrc = srcDir.appendingPathComponent("pet.json")
        if let data = try? Data(contentsOf: manifestSrc),
           var manifest = try? JSONDecoder().decode(PetManifest.self, from: data) {
            if let dn = manifest.displayName, !dn.isEmpty { displayName = dn }
            if let desc = manifest.description, !desc.isEmpty { subtitle = String(desc.prefix(34)) }
            manifest.spritesheetPath = destSheet.lastPathComponent
            if let out = try? JSONEncoder().encode(manifest) {
                try? out.write(to: destDir.appendingPathComponent("pet.json"))
            }
        }

        var lines: [String] = ["来陪你一起工作啦~ ✦", "准备就绪，随时出发！", "干得漂亮，休息一下吧~"]
        let dlgURL = srcDir.appendingPathComponent("dialogue.zh-CN.json")
        if let data = try? Data(contentsOf: dlgURL),
           let dlg = try? JSONDecoder().decode(ImportedDialogueFile.self, from: data),
           let tpls = dlg.templates {
            let extracted = tpls.values.flatMap { $0 }
                .filter { !$0.contains("{") && $0.count <= 24 }
            if !extracted.isEmpty { lines = Array(extracted.prefix(8)) }
        }

        SpriteAtlas.invalidateCache()
        Thumbs.invalidate()

        let hue = CGFloat(abs(displayName.hashValue % 360)) / 360.0
        let acc1 = NSColor(hue: hue, saturation: 0.68, brightness: 0.90, alpha: 1).hex
        let acc2 = NSColor(hue: (hue + 0.08).truncatingRemainder(dividingBy: 1), saturation: 0.45, brightness: 0.98, alpha: 1).hex

        return Style(
            id: UUID().uuidString,
            name: displayName,
            subtitle: subtitle,
            kind: .spritePack,
            packId: packId,
            isCustomPack: true,
            accent: acc1,
            accent2: acc2,
            prop: .driedFish,
            voice: .genki,
            phrases: lines
        )
    }

    var atLogin: Bool {
        get { SMAppService.mainApp.status == .enabled }
        set {
            objectWillChange.send()
            loginError = nil
            do {
                if newValue { try SMAppService.mainApp.register() } else { try SMAppService.mainApp.unregister() }
            } catch {
                loginError = error.localizedDescription
            }
        }
    }

    func sound(_ a: Act) {
        if sounds { Sounds.shared.play(a, current.voice, volume: soundVolume) }
    }

    private func changed() { onStyle?() }

    private func scheduleSave() {
        saving?.cancel()
        let w = DispatchWorkItem { [weak self] in self?.save() }
        saving = w
        DispatchQueue.main.asyncAfter(deadline: .now() + 0.4, execute: w)
    }

    func save() {
        if let x = try? JSONEncoder().encode(custom) {
            try? x.write(to: file, options: .atomic)
        }
    }
}
