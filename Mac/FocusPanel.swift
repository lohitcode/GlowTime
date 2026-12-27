import SwiftUI

private struct Wheel: NSViewRepresentable {
    let change: (Int) -> Void
    final class Area: NSView {
        var change: ((Int) -> Void)?
        var amount: CGFloat = 0
        override func scrollWheel(with event: NSEvent) {
            guard event.momentumPhase.isEmpty else { return }
            amount += event.scrollingDeltaY
            if abs(amount) >= (event.hasPreciseScrollingDeltas ? 10 : 1) {
                change?(amount > 0 ? 1 : -1)
                amount = 0
            }
        }
    }
    func makeNSView(context: Context) -> Area { Area() }
    func updateNSView(_ v: Area, context: Context) { v.change = change }
}

struct FocusPanel: View {
    @ObservedObject var clock: FocusClock
    @State private var field = 0
    @State private var pending: Int?
    @FocusState private var editing: Bool
    private let factors = [3600, 60, 1]
    private let titles = ["Hours", "Minutes", "Seconds"]
    private var timer: WorkTimer { clock.timer }
    private var running: Bool { timer.started != nil }
    private var fraction: Double {
        guard timer.active else { return 0 }
        return 1 - Double(max(clock.left, 0)) / Double(max(timer.seconds, 1))
    }
    private func part(_ index: Int) -> Int {
        let value = abs(clock.left) / factors[index]
        return index == 0 ? value : value % 60
    }
    private var status: String {
        if !timer.active { return "Set your focus time" }
        if timer.targetReached == true { return running ? "Overtime" : "Overtime · Paused" }
        return running ? "Focusing" : "Paused"
    }
    private func setPart(_ index: Int, _ value: Int) {
        let bounded = min(index == 0 ? 99 : 59, max(0, value))
        clock.set(timer.seconds + (bounded - part(index)) * factors[index])
    }
    private func select(_ index: Int) {
        editing = true
        field = index
        pending = nil
    }
    private func handle(_ event: KeyPress) -> KeyPress.Result {
        if event.key == .return { toggle(); return .handled }
        if event.characters.lowercased() == "r" { reset(); return .handled }
        guard !timer.active else { return .ignored }
        switch event.key {
        case .leftArrow: select((field + 2) % 3)
        case .rightArrow: select((field + 1) % 3)
        case .upArrow, .downArrow:
            pending = nil
            setPart(field, part(field) + (event.key == .upArrow ? 1 : -1))
        case .delete, .deleteForward:
            setPart(field, 0)
            pending = nil
        default:
            guard let digit = Int(event.characters), (0...9).contains(digit) else { return .ignored }
            if let first = pending {
                setPart(field, 10 * first + digit)
                select((field + 1) % 3)
            } else {
                setPart(field, digit)
                pending = digit
            }
        }
        return .handled
    }
    private func toggle() { pending = nil; clock.toggle() }
    private func reset() { pending = nil; clock.stop(); select(0) }
    var body: some View {
        VStack(spacing: 20) {
            Text(status)
                .foregroundStyle(.secondary).font(.headline)
            HStack(spacing: 5) {
                ForEach(0..<3, id: \.self) { index in
                    if index > 0 { Text(":").font(.system(size: 37, weight: .light)).padding(.bottom, 21).foregroundStyle(.tertiary) }
                    VStack(spacing: 4) {
                        Text((index == 0 && clock.left < 0 ? "−" : "") + String(format: "%02d", part(index)))
                            .font(.system(size: 44, weight: .medium, design: .rounded)).monospacedDigit()
                            .lineLimit(1).minimumScaleFactor(0.5)
                            .contentTransition(.numericText(countsDown: clock.left >= 0))
                            .animation(.snappy(duration: 0.25), value: part(index))
                            .frame(width: index == 0 && clock.left < 0 ? 96 : 76, height: 65)
                            .background(.primary.opacity(!timer.active && field == index && editing ? 0.15 : 0.045),
                                        in: RoundedRectangle(cornerRadius: 15))
                            .overlay {
                                if !timer.active {
                                    Wheel { delta in select(index); setPart(index, part(index) + delta) }
                                }
                            }
                        Text(titles[index]).font(.caption).foregroundStyle(.secondary)
                    }.contentShape(Rectangle()).onTapGesture { if !timer.active { select(index) } }
                        .accessibilityElement(children: .combine)
                        .accessibilityAdjustableAction { direction in setPart(index, part(index) + (direction == .increment ? 1 : -1)) }
                }
            }.focusable().focusEffectDisabled().focused($editing).onKeyPress(action: handle)
            Group {
                if timer.active {
                    ProgressView(value: fraction).tint(.primary.opacity(0.65)).animation(.linear(duration: 0.5), value: fraction)
                } else {
                    Text("Type digits or scroll  ·  Return to start").font(.caption).foregroundStyle(.secondary)
                }
            }.frame(height: 16)
            HStack(spacing: 10) {
                if timer.active {
                    Button(action: reset) { Image(systemName: "arrow.counterclockwise") }
                        .help("Save elapsed time and reset (R)").keyboardShortcut("r", modifiers: [])
                }
                Button(action: toggle) {
                    Label(timer.active ? (running ? "Pause" : "Resume") : "Start focus",
                          systemImage: running ? "pause.fill" : "play.fill")
                        .frame(maxWidth: .infinity)
                }.buttonStyle(.borderedProminent).tint(Color(nsColor: .darkGray)).disabled(timer.seconds == 0)
                    .keyboardShortcut(.defaultAction)
                if timer.active { Button("Stop") { clock.stop() } }
            }.controlSize(.large)
            Divider()
            HStack {
                Label("Focus · Last 24 hours", systemImage: "clock")
                Spacer()
                TimelineView(.periodic(from: .now, by: 1)) { tick in
                    Text(clockText(Int(timer.workedLast24Hours(now: tick.date.milliseconds))))
                        .monospacedDigit().fontWeight(.semibold)
                }
            }
        }.padding(.top, 6).onAppear { clock.update(); editing = true }
    }
}
