import AppKit

// A template image lets macOS supply the menu bar's light or dark foreground.
enum Bulb {
    static let filled = draw(filled: true)
    static let outline = draw(filled: false)

    private static func draw(filled: Bool) -> NSImage {
        let image = NSImage(size: NSSize(width: 18, height: 18), flipped: true) { _ in
            NSColor.black.set()
            let glass = NSBezierPath()
            glass.move(to: .init(x: 6, y: 13.5))
            glass.curve(to: .init(x: 2.25, y: 7.25),
                        controlPoint1: .init(x: 6, y: 11.9), controlPoint2: .init(x: 2.25, y: 11.4))
            glass.curve(to: .init(x: 9, y: 0.75),
                        controlPoint1: .init(x: 2.25, y: 3.55), controlPoint2: .init(x: 5.25, y: 0.75))
            glass.curve(to: .init(x: 15.75, y: 7.25),
                        controlPoint1: .init(x: 12.75, y: 0.75), controlPoint2: .init(x: 15.75, y: 3.55))
            glass.curve(to: .init(x: 12, y: 13.5),
                        controlPoint1: .init(x: 15.75, y: 11.4), controlPoint2: .init(x: 12, y: 11.9))
            glass.close()
            if filled { glass.fill() }
            else {
                glass.lineWidth = 1.4
                glass.lineJoinStyle = .round
                glass.stroke()
            }
            NSBezierPath(roundedRect: NSRect(x: 6, y: 15, width: 6, height: 2.25),
                         xRadius: 1.125, yRadius: 1.125).fill()
            return true
        }
        image.isTemplate = true
        return image
    }
}
