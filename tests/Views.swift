import SwiftUI

@main
struct Views {
    @MainActor static func main() throws {
        _ = NSApplication.shared
        let lights = Lights()
        lights.host = "127.0.0.1"
        lights.names = [lights.host: "Study Lamp"]
        lights.lamp = Lamp(on: true, brightness: 78, temp: 3900)
        lights.online = true
        lights.status = "Connected"
        UserDefaults.standard.removeObject(forKey: "focus.v1")
        defer { UserDefaults.standard.removeObject(forKey: "focus.v1") }
        let clock = FocusClock(lights: lights)
        clock.set(5432)
        var work = WorkTimer()
        work.seconds = 1500
        work.start(Date().milliseconds - 1_920_000)
        _ = work.reachTarget(Date().milliseconds)
        UserDefaults.standard.set(try JSONEncoder().encode(work), forKey: "focus.v1")
        let overtime = FocusClock(lights: lights)
        for (tab, model, name) in [(0, clock, "tab0"), (1, clock, "tab1"), (0, clock, "composer"), (1, overtime, "overtime")] {
            lights.composing = name == "composer"
            UserDefaults.standard.set(tab, forKey: "selectedTab")
            let view = NSHostingView(rootView: Panel(clock: model))
            view.frame = CGRect(origin: .zero, size: view.fittingSize)
            view.layoutSubtreeIfNeeded()
            guard let image = view.bitmapImageRepForCachingDisplay(in: view.bounds) else { fatalError() }
            view.cacheDisplay(in: view.bounds, to: image)
            let png = image.representation(using: .png, properties: [:])!
            try png.write(to: URL(fileURLWithPath: ".build/\(name).png"))
        }
    }
}
