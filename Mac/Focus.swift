import SwiftUI
import UserNotifications
import AVFoundation

extension Date {
    var milliseconds: Int64 { Int64((timeIntervalSince1970 * 1000).rounded()) }
}

struct IntervalRecord: Codable {
    let start: Int64
    let end: Int64
}

struct WorkTimer: Codable {
    var seconds = 0
    var started: Int64?
    var accumulated: Int64 = 0
    var active = false
    // Older saved sessions do not have this field.
    private(set) var targetReached: Bool?
    var intervals: [IntervalRecord] = []
    var sessions: [Int64] = []

    var duration: Int64 { Int64(seconds) * 1000 }
    func left(_ now: Int64) -> Int64 {
        glow_remaining(duration, accumulated, started ?? 0, now)
    }
    func displaySeconds(_ now: Int64) -> Int {
        let ms = left(now)
        return Int(ms > 0 ? (ms + 999) / 1000 : ms / 1000)
    }
    mutating func reachTarget(_ now: Int64) -> Bool {
        guard active, targetReached != true, left(now) <= 0 else { return false }
        targetReached = true
        return true
    }
    mutating func start(_ now: Int64) {
        guard started == nil, seconds > 0 else { return }
        active = true
        started = now
    }
    mutating func pause(_ now: Int64) {
        guard let start = started else { return }
        if now > start {
            intervals.append(.init(start: start, end: now))
            accumulated += now - start
        }
        started = nil
    }
    mutating func stop(_ now: Int64) {
        pause(now)
        if accumulated > 0, let last = intervals.last { sessions.append(last.end) }
        active = false
        targetReached = nil
        accumulated = 0
    }
    func worked(on date: Date, now: Int64, calendar: Calendar = .current) -> Int64 {
        guard let day = calendar.dateInterval(of: .day, for: date) else { return 0 }
        return worked(from: day.start.milliseconds, until: min(now, day.end.milliseconds))
    }
    func workedLast24Hours(now: Int64) -> Int64 {
        worked(from: now - 86_400_000, until: now)
    }
    private func worked(from lo: Int64, until hi: Int64) -> Int64 {
        var total = intervals.reduce(Int64(0)) { $0 + glow_overlap($1.start, $1.end, lo, hi) }
        if let started { total += glow_overlap(started, hi, lo, hi) }
        return total / 1000
    }
}

func clockText(_ seconds: Int) -> String {
    let value = abs(seconds)
    return (seconds < 0 ? "−" : "") + String(format: "%02d:%02d:%02d", value / 3600, value / 60 % 60, value % 60)
}

// One short synthesized strike with decaying partials. No audio files or network.
@MainActor
final class Chime {
    static let shared = Chime()
    private let engine = AVAudioEngine()
    private let player = AVAudioPlayerNode()
    private let format = AVAudioFormat(standardFormatWithSampleRate: 44100, channels: 1)!
    private var shutdown: Task<Void, Never>?
    private init() {
        engine.attach(player)
        engine.connect(player, to: engine.mainMixerNode, format: format)
    }
    func play() {
        let defaults = UserDefaults.standard
        let (hz, decay): (Double, Double) = switch defaults.string(forKey: "tone") {
        case "Wood": (490, 10)
        case "Zen": (350, 2.6)
        case "Digital": (880, 7)
        default: (720, 3.7)
        }
        let frames: AVAudioFrameCount = 88200
        guard let buffer = AVAudioPCMBuffer(pcmFormat: format, frameCapacity: frames),
              let samples = buffer.floatChannelData?[0] else { return }
        buffer.frameLength = frames
        for i in 0..<Int(frames) {
            let t = Double(i) / format.sampleRate
            let phase = 2 * Double.pi * hz * t
            let envelope = min(1, t * 150) * exp(-decay * t) * min(1, (2 - t) * 30)
            samples[i] = Float(0.55 * envelope * (sin(phase) + 0.28 * sin(phase * 2.63) * exp(-4 * t)))
        }
        shutdown?.cancel()
        player.stop()
        player.volume = defaults.float(forKey: "volume")
        do { try engine.start() } catch { NSSound.beep(); return }
        player.scheduleBuffer(buffer)
        player.play()
        shutdown = Task {
            do { try await Task.sleep(for: .seconds(2.1)) } catch { return }
            player.stop()
            engine.stop()
        }
    }
}

@MainActor
final class FocusClock: ObservableObject {
    @Published private(set) var timer: WorkTimer
    @Published var now = Date()
    let lights: Lights
    private var tick: Timer?
    private let defaults = UserDefaults.standard
    private let key = "focus.v1"
    init(lights: Lights) {
        self.lights = lights
        timer = defaults.data(forKey: key).flatMap { try? JSONDecoder().decode(WorkTimer.self, from: $0) } ?? WorkTimer()
        if timer.started != nil { update(); schedule() }
    }
    var left: Int { timer.displaySeconds(now.milliseconds) }
    func set(_ value: Int) {
        guard !timer.active else { return }
        timer.seconds = max(0, min(359999, value))
        save()
    }
    func toggle() {
        update()
        guard timer.seconds > 0 else { return }
        if timer.started != nil {
            timer.pause(now.milliseconds)
        } else {
            if !timer.active { lights.focusStarted() }
            timer.start(now.milliseconds)
        }
        schedule()
        save()
    }
    func stop() {
        guard timer.active else { return }
        update()
        timer.stop(now.milliseconds)
        schedule()
        save()
        lights.focusStopped()
    }
    func update() {
        now = Date()
        guard timer.started != nil, timer.targetReached != true, timer.reachTarget(now.milliseconds) else { return }
        save()
        if defaults.bool(forKey: "sound") { Chime.shared.play() }
        if defaults.bool(forKey: "notify") {
            let content = UNMutableNotificationContent()
            content.title = "Focus target reached"
            content.body = "\(clockText(timer.seconds)) complete. Overtime is still being tracked."
            UNUserNotificationCenter.current().add(.init(identifier: UUID().uuidString, content: content, trigger: nil))
        }
    }
    private func save() { defaults.set(try? JSONEncoder().encode(timer), forKey: key) }
    private func schedule() {
        tick?.invalidate()
        guard timer.started != nil else { return }
        let t = Timer(timeInterval: 1, repeats: true) { [weak self] _ in
            Task { @MainActor in self?.update() }
        }
        RunLoop.main.add(t, forMode: .common)
        tick = t
    }
}
