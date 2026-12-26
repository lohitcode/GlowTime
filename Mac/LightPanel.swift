import SwiftUI
import Speech
import AVFoundation

@MainActor
final class Dictation: ObservableObject {
    @Published var listening = false
    private var engine: AVAudioEngine?
    private var recognition: SFSpeechRecognitionTask?
    private var generation = 0
    func stop() {
        generation += 1
        engine?.stop()
        engine?.inputNode.removeTap(onBus: 0)
        engine = nil
        recognition?.cancel()
        recognition = nil
        listening = false
    }
    func toggle(_ lights: Lights) {
        if listening { stop(); return }
        let id = generation
        lights.notice = ""
        listening = true
        Task { [self] in
            let permission = await withCheckedContinuation { continuation in
                SFSpeechRecognizer.requestAuthorization { continuation.resume(returning: $0) }
            }
            guard generation == id else { return }
            guard permission == .authorized, await AVCaptureDevice.requestAccess(for: .audio),
                  let recognizer = SFSpeechRecognizer(), recognizer.isAvailable else {
                lights.notice = "Check microphone and speech permissions."
                stop()
                return
            }
            guard generation == id else { return }
            let audio = AVAudioEngine()
            let input = audio.inputNode
            let format = input.outputFormat(forBus: 0)
            guard format.sampleRate > 0 && format.channelCount > 0 else {
                lights.notice = "No microphone available."
                stop()
                return
            }
            let request = SFSpeechAudioBufferRecognitionRequest()
            request.requiresOnDeviceRecognition = recognizer.supportsOnDeviceRecognition
            request.shouldReportPartialResults = true
            let prefix = lights.prompt.isEmpty ? "" : lights.prompt + " "
            recognition = recognizer.recognitionTask(with: request) { [weak self] result, error in
                Task { @MainActor in
                    guard let self, self.generation == id else { return }
                    if let result { lights.prompt = prefix + result.bestTranscription.formattedString }
                    if error != nil || result?.isFinal == true { self.stop() }
                }
            }
            engine = audio
            input.installTap(onBus: 0, bufferSize: 1024, format: format) { buffer, _ in request.append(buffer) }
            do { try audio.start() } catch { lights.notice = "Microphone unavailable."; stop() }
        }
    }
}

struct LightPanel: View {
    @ObservedObject var lights: Lights
    @StateObject private var audio = Dictation()
    @State private var address = ""
    @State private var enteringIP = false
    @FocusState private var focused: Bool
    @Namespace private var morph

    var body: some View {
        VStack(spacing: 16) {
            HStack(spacing: 10) {
                Image(systemName: lights.online && lights.lamp.on ? "lightbulb.fill" : "lightbulb")
                    .font(.title2).foregroundStyle(.primary)
                    .frame(width: 36, height: 36).background(.quaternary, in: Circle())
                VStack(alignment: .leading, spacing: 2) {
                    Menu {
                        ForEach(lights.names.keys.sorted(), id: \.self) { ip in
                            Button("\(lights.names[ip] ?? ip) · \(ip)") { lights.select(ip) }
                        }
                        Divider()
                        Button("Search network", systemImage: "antenna.radiowaves.left.and.right") { lights.scan() }
                        Button("Enter address…", systemImage: "network") { enteringIP = true }
                    } label: {
                        HStack {
                            Text(lights.names[lights.host] ?? "Choose light").font(.headline).lineLimit(1)
                            Image(systemName: "chevron.down").font(.caption2)
                        }
                    }.menuStyle(.borderlessButton).menuIndicator(.hidden).fixedSize(horizontal: false, vertical: true)
                    HStack(spacing: 5) {
                        Image(systemName: lights.online ? "checkmark.circle" : "circle.dashed")
                            .font(.caption2).foregroundStyle(.secondary)
                        Text(lights.searching ? "Searching…" : lights.status).font(.caption).foregroundStyle(.secondary)
                    }
                }
                Spacer()
                Toggle("Power", isOn: Binding(get: { lights.lamp.on }, set: { lights.write(power: $0) }))
                    .toggleStyle(.switch).labelsHidden().disabled(!lights.online || lights.asking)
            }
            VStack(spacing: 14) {
                control("Brightness", icon: "sun.max", range: 1...100, step: 1,
                        field: \.brightness, suffix: "%")
                control("Temperature", icon: "thermometer.medium", range: 2700...6500, step: 50,
                        field: \.temp, suffix: " K")
                HStack {
                    preset("Focus", "scope", 90, 5000)
                    preset("Read", "book", 65, 3800)
                    preset("Relax", "moon", 25, 2700)
                }
            }.disabled(!lights.online || lights.asking)
            composer
            if !lights.notice.isEmpty {
                Text(lights.notice).font(.caption).foregroundStyle(.secondary).lineLimit(2).textSelection(.enabled)
            }
            Spacer(minLength: 0)
        }
        .alert("WiZ address", isPresented: $enteringIP) {
            TextField("IP address or hostname", text: $address)
            Button("Connect") { lights.select(address) }
            Button("Cancel", role: .cancel) {}
        }
        .task {
            if lights.host.isEmpty { lights.scan() }
            while !Task.isCancelled {
                lights.read()
                do { try await Task.sleep(for: .seconds(2)) } catch { break }
            }
        }
        .onDisappear { audio.stop() }
    }

    private func control(_ title: String, icon: String, range: ClosedRange<Double>, step: Double,
                         field: WritableKeyPath<Lamp, Int>, suffix: String) -> some View {
        VStack(spacing: 4) {
            HStack {
                Label(title, systemImage: icon).font(.body.weight(.medium))
                Spacer()
                Text("\(lights.lamp[keyPath: field])\(suffix)").monospacedDigit().foregroundStyle(.secondary)
            }
            Slider(value: Binding(get: { max(range.lowerBound, Double(lights.lamp[keyPath: field])) },
                                  set: {
                lights.lamp[keyPath: field] = Int(($0 / step).rounded() * step)
                lights.queueSlider(brightness: field == \Lamp.brightness)
            }), in: range, onEditingChanged: { editing in
                lights.editingSlider = editing
            }).tint(.primary.opacity(0.64)).accessibilityLabel(title)
        }
    }
    private func preset(_ name: String, _ icon: String, _ b: Int, _ t: Int) -> some View {
        Button { lights.write(b, t, power: true) } label: {
            Label(name, systemImage: icon).frame(maxWidth: .infinity)
        }.controlSize(.large).help("\(b)% · \(t) K")
    }
    private var composer: some View {
        Group {
            if lights.composing {
                HStack {
                    Button { audio.stop(); lights.composing = false } label: { Image(systemName: "xmark") }
                    TextField("Describe your lighting", text: $lights.prompt)
                        .textFieldStyle(.plain).focused($focused).onSubmit { submit() }
                    Button { audio.toggle(lights) } label: {
                        Image(systemName: audio.listening ? "stop.circle.fill" : "mic")
                            .foregroundStyle(audio.listening ? Color.red : .primary)
                    }.help(audio.listening ? "Stop dictation" : "Dictate")
                    if lights.asking { ProgressView().controlSize(.small) }
                    else {
                        Button { submit() } label: {
                            Image(systemName: "arrow.up.circle.fill").font(.title2).foregroundStyle(.primary)
                        }.help("Send to Jev")
                    }
                }.buttonStyle(.plain).padding(.horizontal, 12).frame(height: 48)
                    .background(.quaternary, in: RoundedRectangle(cornerRadius: 15))
                    .matchedGeometryEffect(id: "input", in: morph)
                    .onAppear { focused = true }
                    .disabled(lights.asking)
            } else {
                Button {
                    lights.composing = true
                } label: {
                    HStack {
                        Image(systemName: "sparkles").foregroundStyle(.secondary)
                        Text("Describe your lighting")
                        Spacer()
                        Text("Jev").foregroundStyle(.secondary).font(.caption)
                    }.padding(.horizontal, 14).frame(height: 44)
                        .background(.quaternary, in: RoundedRectangle(cornerRadius: 15))
                        .matchedGeometryEffect(id: "input", in: morph)
                }.buttonStyle(.plain).disabled(!lights.online)
            }
        }.animation(.snappy, value: lights.composing)
    }
    private func submit() { audio.stop(); lights.submit() }
}
