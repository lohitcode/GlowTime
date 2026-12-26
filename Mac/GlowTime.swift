import SwiftUI
import ServiceManagement
import UserNotifications

enum GlowIcon {
    static let sun = "sun.max"
}

#if !VIEW_TEST
@main
struct GlowTime: App {
    @StateObject private var clock: FocusClock
    init() {
        umask(0o077)
        UserDefaults.standard.register(defaults: ["sound": true, "volume": 0.5, "tone": "Glass"])
        _clock = StateObject(wrappedValue: FocusClock(lights: Lights()))
    }
    var body: some Scene {
        MenuBarExtra {
            Panel(clock: clock)
        } label: {
            if clock.timer.active {
                Text("\(Image(systemName: GlowIcon.sun)) \(clock.timer.started == nil ? "Ⅱ " : "")\(clockText(clock.left))")
                    .monospacedDigit()
            } else {
                Image(systemName: GlowIcon.sun).accessibilityLabel("GlowTime")
            }
        }.menuBarExtraStyle(.window)
    }
}
#endif

struct Panel: View {
    @ObservedObject var clock: FocusClock
    @AppStorage("selectedTab") private var tab = 0
    @State private var settings = false
    var body: some View {
        VStack(spacing: 16) {
            HStack {
                Image(systemName: GlowIcon.sun).foregroundStyle(.secondary)
                Text("GlowTime").font(.headline)
                Spacer()
                Button { withAnimation(.snappy) { settings.toggle() } } label: {
                    Image(systemName: settings ? "xmark.circle" : "gearshape")
                }.buttonStyle(.plain).help(settings ? "Back" : "Settings")
            }
            if settings {
                Preferences(clock: clock).frame(height: 330)
            } else {
                Picker("View", selection: $tab) {
                    Label("Lights", systemImage: GlowIcon.sun).tag(0)
                    Label("Focus", systemImage: "timer").tag(1)
                }.pickerStyle(.segmented).labelsHidden().controlSize(.large)
                Group {
                    if tab == 0 { LightPanel(lights: clock.lights) }
                    else { FocusPanel(clock: clock) }
                }.transition(.opacity.combined(with: .offset(y: 4)))
            }
        }.padding(.horizontal, 19).padding(.top, 17).padding(.bottom, 16)
            .frame(width: 360).fixedSize(horizontal: false, vertical: true)
            .tint(Color(white: 0.40))
            .background(.regularMaterial).animation(.snappy, value: tab)
            .onReceive(NSWorkspace.shared.notificationCenter.publisher(for: NSWorkspace.didWakeNotification)) { _ in clock.update() }
            .onReceive(NotificationCenter.default.publisher(for: .NSCalendarDayChanged)) { _ in clock.update() }
    }
}

struct Preferences: View {
    @ObservedObject var clock: FocusClock
    @AppStorage("autoLight") private var auto = false
    @AppStorage("sound") private var sound = true
    @AppStorage("tone") private var tone = "Glass"
    @AppStorage("volume") private var volume = 0.5
    @AppStorage("notify") private var notify = false
    @State private var login = SMAppService.mainApp.status == .enabled
    @State private var message = ""

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 12) {
                Toggle("Launch at login", isOn: $login).onChange(of: login) { _, enabled in
                    guard enabled != (SMAppService.mainApp.status == .enabled) else { return }
                    Task {
                        do {
                            if enabled { try SMAppService.mainApp.register() }
                            else { try await SMAppService.mainApp.unregister() }
                            if SMAppService.mainApp.status == .requiresApproval { message = "Approve GlowTime in Login Items." }
                        } catch { message = error.localizedDescription }
                        login = SMAppService.mainApp.status == .enabled
                    }
                }
                Toggle("Use focus lighting", isOn: $auto)
                Text("Set the connected light to 85% at 5000 K, then restore it when work ends.")
                    .font(.caption).foregroundStyle(.secondary)
                Divider()
                Toggle("Completion notification", isOn: $notify).onChange(of: notify) { _, value in
                    if value {
                        Task {
                            if (try? await UNUserNotificationCenter.current().requestAuthorization(options: [.alert])) != true {
                                notify = false
                                message = "Allow GlowTime in System Settings → Notifications."
                            }
                        }
                    }
                }
                Toggle("Completion sound", isOn: $sound)
                HStack {
                    Picker("Tone", selection: $tone) {
                        ForEach(["Glass","Zen","Wood","Digital"], id: \.self) { Text($0) }
                    }
                    Button("Preview") { Chime.shared.play() }
                }
                Slider(value: $volume, in: 0...1) { Image(systemName: "speaker.wave.2") }
                if !message.isEmpty { Text(message).font(.caption).foregroundStyle(.orange) }
                Divider()
                Text("Focus history").font(.headline)
                ForEach(0..<7, id: \.self) { offset in
                    let day = Calendar.current.date(byAdding: .day, value: -offset, to: clock.now) ?? clock.now
                    let seconds = clock.timer.worked(on: day, now: clock.now.milliseconds)
                    let count = clock.timer.sessions.filter {
                        Calendar.current.isDate(Date(timeIntervalSince1970: Double($0) / 1000), inSameDayAs: day)
                    }.count
                    HStack {
                        Text(day, format: .dateTime.weekday().month().day())
                        Spacer()
                        Text("\(count) sessions").foregroundStyle(.secondary)
                        Text(clockText(Int(seconds))).monospacedDigit()
                    }.font(.caption)
                }
                Divider()
                Button("Quit GlowTime") { NSApp.terminate(nil) }.keyboardShortcut("q")
            }.toggleStyle(.switch).controlSize(.small).padding(3)
        }
    }
}
