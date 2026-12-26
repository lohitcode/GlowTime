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
        let clock = FocusClock(lights: lights)
        clock.set(5432)
        for tab in [0, 1, 0] {
            UserDefaults.standard.set(tab, forKey: "selectedTab")
            let view = NSHostingView(rootView: Panel(clock: clock))
            view.frame = CGRect(origin: .zero, size: view.fittingSize)
            view.layoutSubtreeIfNeeded()
            guard let image = view.bitmapImageRepForCachingDisplay(in: view.bounds) else { fatalError() }
            view.cacheDisplay(in: view.bounds, to: image)
            let png = image.representation(using: .png, properties: [:])!
            let name = lights.composing ? "composer" : "tab\(tab)"
            try png.write(to: URL(fileURLWithPath: ".build/\(name).png"))
            if tab == 1 { lights.composing = true }
        }
    }
}
