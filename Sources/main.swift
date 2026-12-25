import AppKit
import Carbon.HIToolbox
import SwiftUI

final class App: NSObject, NSApplicationDelegate, NSWindowDelegate, NSMenuDelegate {
    let model = Model()
    var overlay: Overlay!, item: NSStatusItem!, window: NSWindow?
    private var hotKey: EventHotKeyRef?, iconWork: DispatchWorkItem?

    func applicationDidFinishLaunching(_ n: Notification) {
        let me = Bundle.main.bundleIdentifier ?? ""
        if !me.isEmpty, NSRunningApplication.runningApplications(withBundleIdentifier: me).count > 1 {
            NSApp.terminate(nil)
            return
        }
        overlay = Overlay(); overlay.model = model
        item = NSStatusBar.system.statusItem(withLength: NSStatusItem.variableLength)
        let menu = NSMenu(); menu.delegate = self; item.menu = menu
        model.onToggle = { [weak self] on in on ? self?.overlay.start() : self?.overlay.stop() }
        model.onStyle = { [weak self] in
            self?.refreshIcons()
            self?.overlay.toy.syncStyle(self?.model.current ?? Style.builtins[0])
        }
        refreshIcons(); registerHotKey(); buildMainMenu()
        if CommandLine.arguments.contains("--selftest") { SelfTest.run(overlay, model); return }
        if model.enabled { overlay.start() }
        let login = NSAppleEventManager.shared().currentAppleEvent?.paramDescriptor(forKeyword: keyAEPropData)?.enumCodeValue == keyAELaunchedAsLogInItem
        if !login, !CommandLine.arguments.contains("--background") { openStudio() }
        if let i = CommandLine.arguments.firstIndex(of: "--snapstudio"), CommandLine.arguments.count > i + 1 {
            let p = CommandLine.arguments[i + 1]
            DispatchQueue.main.asyncAfter(deadline: .now() + 2.0) {
                SelfTest.snap(self.window!.windowNumber, p)
                print("arrow visible:", SystemPointer.visible)
                NSApp.terminate(nil)
            }
        }
    }

    func applicationWillTerminate(_ n: Notification) { model.save(); overlay?.stop() }
    func applicationShouldHandleReopen(_ a: NSApplication, hasVisibleWindows f: Bool) -> Bool { openStudio(); return true }

    /// Menu bar and Dock icons dynamically update to match the selected AI Girl.
    private func refreshIcons() {
        iconWork?.cancel()
        let w = DispatchWorkItem { [weak self] in
            guard let self else { return }
            let s = self.model.current
            if let i = Still.head(s, px: 66) {
                let g = NSImage(cgImage: i, size: NSSize(width: 22, height: 22))
                g.accessibilityDescription = "Moe AI Cursor"
                self.item.button?.image = g
            }
            if let i = Still.appIcon(s, px: 512) {
                NSApp.applicationIconImage = NSImage(cgImage: i, size: NSSize(width: 256, height: 256))
            }
        }
        iconWork = w
        DispatchQueue.main.asyncAfter(deadline: .now() + 0.08, execute: w)
    }

    func menuNeedsUpdate(_ m: NSMenu) {
        m.removeAllItems()
        func add(_ t: String, _ a: Selector, _ on: Bool = false, key: String = "") {
            let i = NSMenuItem(title: t, action: a, keyEquivalent: key)
            i.target = self; i.state = on ? .on : .off; m.addItem(i)
        }
        let t = NSMenuItem(title: model.enabled ? "暂停 Moe AI Cursor" : "开启 Moe AI Cursor", action: #selector(toggle), keyEquivalent: "m")
        t.keyEquivalentModifierMask = [.control, .option, .command]
        t.target = self
        m.addItem(t)
        m.addItem(.separator())

        let styles = NSMenuItem(title: "切换 AI 娘（\(model.current.name)）", action: nil, keyEquivalent: "")
        let sub = NSMenu()
        for s in model.all {
            let i = NSMenuItem(title: s.name, action: #selector(pick(_:)), keyEquivalent: "")
            i.target = self
            i.representedObject = s.id
            i.state = s.id == model.selected ? .on : .off
            let g = Thumbs.image(s).copy() as! NSImage
            g.size = NSSize(width: 26, height: 26)
            i.image = g
            sub.addItem(i)
        }
        styles.submenu = sub
        m.addItem(styles)

        let propTitle = overlay.toy.present ? "收起桌面道具" : model.current.prop.menuActionTitle
        add(propTitle, #selector(tossProp))
        m.items.last?.isEnabled = model.enabled

        add("导入开源角色包…", #selector(importPack))
        add("软萌交互音效", #selector(toggleSounds), model.sounds)
        m.addItem(.separator())
        add("打开角色工坊与设置…", #selector(openStudio), key: ",")
        add("退出 Moe AI Cursor", #selector(quit), key: "q")
        m.autoenablesItems = false
    }

    @objc func toggle() { model.enabled.toggle() }
    @objc func toggleSounds() { model.sounds.toggle(); model.sound(.meow) }
    @objc func pick(_ i: NSMenuItem) { if let s = i.representedObject as? String { model.selected = s } }
    @objc func tossProp() {
        overlay.toy.present
            ? overlay.toy.remove()
            : overlay.toy.toss(from: NSEvent.mouseLocation, style: model.current)
    }
    @objc func importPack() {
        openStudio()
        DispatchQueue.main.asyncAfter(deadline: .now() + 0.15) { self.model.importPetPack() }
    }
    @objc func quit() { NSApp.terminate(nil) }

    @objc func openStudio() {
        if window == nil {
            let w = NSWindow(
                contentRect: CGRect(x: 0, y: 0, width: 960, height: 740),
                styleMask: [.titled, .closable, .miniaturizable, .resizable, .fullSizeContentView],
                backing: .buffered, defer: false
            )
            w.title = "Moe AI Cursor"
            w.titlebarAppearsTransparent = true
            w.titleVisibility = .hidden
            w.isReleasedWhenClosed = false
            w.delegate = self
            w.backgroundColor = NSColor(hex: "F1F4FA")
            let studioView = Studio(model: model, onTossProp: { [weak self] in self?.tossProp() })
            w.contentView = NSHostingView(rootView: studioView)
            w.center()
            window = w
        }
        NSApp.setActivationPolicy(.regular)
        window?.makeKeyAndOrderFront(nil)
        NSApp.activate(ignoringOtherApps: true)
    }

    func windowWillClose(_ n: Notification) {
        model.save()
        window?.contentView = nil
        window = nil
        NSApp.setActivationPolicy(.accessory)
    }

    private func buildMainMenu() {
        let main = NSMenu(), a = NSMenuItem(), e = NSMenuItem(), w = NSMenuItem()
        main.items = [a, e, w]
        let am = NSMenu()
        am.addItem(withTitle: "隐藏 Moe AI Cursor", action: #selector(NSApplication.hide(_:)), keyEquivalent: "h")
        am.addItem(withTitle: "退出 Moe AI Cursor", action: #selector(NSApplication.terminate(_:)), keyEquivalent: "q")
        a.submenu = am
        let em = NSMenu(title: "编辑")
        for (t, s, k) in [("撤销", "undo:", "z"), ("剪切", "cut:", "x"), ("复制", "copy:", "c"), ("粘贴", "paste:", "v"), ("全选", "selectAll:", "a")] {
            em.addItem(withTitle: t, action: Selector(s), keyEquivalent: k)
        }
        e.submenu = em
        let wm = NSMenu(title: "窗口")
        wm.addItem(withTitle: "关闭", action: #selector(NSWindow.performClose(_:)), keyEquivalent: "w")
        wm.addItem(withTitle: "最小化", action: #selector(NSWindow.performMiniaturize(_:)), keyEquivalent: "m")
        w.submenu = wm
        NSApp.mainMenu = main
    }

    /// Uses Control-Option-Command-M ('MOEC') so it never conflicts with original Cat Cursor's Control-Option-Command-C.
    private func registerHotKey() {
        var spec = EventTypeSpec(eventClass: OSType(kEventClassKeyboard), eventKind: UInt32(kEventHotKeyPressed))
        InstallEventHandler(GetApplicationEventTarget(), { _, _, p in
            Unmanaged<App>.fromOpaque(p!).takeUnretainedValue().toggle()
            return noErr
        }, 1, &spec, Unmanaged.passUnretained(self).toOpaque(), nil)
        RegisterEventHotKey(
            UInt32(kVK_ANSI_M),
            UInt32(controlKey | optionKey | cmdKey),
            EventHotKeyID(signature: 0x4D4F4543, id: 1),
            GetApplicationEventTarget(),
            0,
            &hotKey
        )
    }
}

let args = CommandLine.arguments
if let i = args.firstIndex(of: "--sheet"), args.count > i + 1 { Still.sheet(args[i + 1]); exit(0) }
if let i = args.firstIndex(of: "--icon"), args.count > i + 2 {
    if let g = Still.appIcon(Style.builtins[0], px: Int(args[i + 1])!) { Still.png(g, args[i + 2]) }
    exit(0)
}
if args.contains("--logictest") { exit(SelfTest.logic() ? 0 : 1) }
let app = NSApplication.shared, delegate = App()
app.delegate = delegate
app.setActivationPolicy(.accessory)
app.run()
