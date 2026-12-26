import SwiftUI

struct Lamp: Codable, Equatable {
    var on = false
    var brightness = 50
    var temp = 4000
}

struct Request: Codable {
    var op: String
    var host = ""
    var brightness: Int?
    var temp: Int?
    var power: String?
    var request: String?
}

enum Device {
    static let queue = DispatchQueue(label: "com.lohitcode.GlowTime.devices", qos: .userInitiated)
    static func call(_ request: Request) -> String {
        guard let input = try? JSONEncoder().encode(request) else { return "" }
        var bytes = [UInt8](repeating: 0, count: 16384)
        let count = input.withUnsafeBytes { ptr in
            bytes.withUnsafeMutableBufferPointer { buf in
                glow_request(ptr.bindMemory(to: UInt8.self).baseAddress, ptr.count, buf.baseAddress, buf.count)
            }
        }
        return String(decoding: bytes.prefix(Int(count)), as: UTF8.self)
    }
}

@MainActor
final class Lights: ObservableObject {
    @Published var lamp = Lamp()
    @Published var host = ""
    @Published var names = [String: String]()
    @Published var status = "Select a light"
    @Published var online = false
    @Published var searching = false
    @Published var asking = false
    @Published var prompt = ""
    @Published var composing = false
    @Published var editingSlider = false
    @Published var notice = ""
    private var revision = 0
    private var reading = false
    private var sliderUpdate: Task<Void, Never>?
    private var pendingBrightness: Int?
    private var pendingTemp: Int?
    private let config = URL.homeDirectory.appending(path: "Library/Application Support/glowtime/config.json")
    private var restore: (String, Lamp)?

    init() {
        if let data = try? Data(contentsOf: config),
           let json = try? JSONSerialization.jsonObject(with: data) as? [String: Any] {
            let last = json["last_light"] as? [String: String]
            host = last?["address"] ?? ""
            for (key, label) in json["names"] as? [String: String] ?? [:] where key.hasPrefix("wiz/") {
                names[String(key.dropFirst(4))] = label
            }
            if !host.isEmpty { names[host] = names[host] ?? last?["name"] ?? host }
        }
    }

    func select(_ address: String) {
        let ip = address.trimmingCharacters(in: .whitespacesAndNewlines)
        guard !ip.isEmpty, !asking else { return }
        sliderUpdate?.cancel()
        sliderUpdate = nil
        pendingBrightness = nil
        pendingTemp = nil
        revision += 1
        online = false
        host = ip
        names[ip] = names[ip] ?? ip
        status = "Connecting…"
        read()
    }

    private func remember() {
        do {
            try FileManager.default.createDirectory(at: config.deletingLastPathComponent(),
                                                    withIntermediateDirectories: true, attributes: [.posixPermissions: 0o700])
            var json: [String: Any] = [:]
            if FileManager.default.fileExists(atPath: config.path) {
                guard let existing = try JSONSerialization.jsonObject(with: Data(contentsOf: config)) as? [String: Any] else { return }
                json = existing
            }
            json["last_light"] = ["driver":"wiz", "address":host]
            try JSONSerialization.data(withJSONObject: json).write(to: config, options: .atomic)
        } catch { notice = "Couldn’t save the selected light." }
    }

    func scan() {
        guard !searching else { return }
        searching = true
        notice = ""
        Device.queue.async {
            let raw = Device.call(Request(op: "discover"))
            let hosts = (try? JSONDecoder().decode([String].self, from: Data(raw.utf8))) ?? []
            DispatchQueue.main.async {
                self.searching = false
                for ip in hosts { self.names[ip] = self.names[ip] ?? ip }
                if hosts.isEmpty { self.notice = "No lights found. Check LAN access or enter an address." }
                if hosts.count == 1 && self.host.isEmpty { self.select(hosts[0]) }
            }
        }
    }

    func read() {
        guard !host.isEmpty, !reading, !asking, !editingSlider, sliderUpdate == nil else { return }
        reading = true
        send(Request(op: "read", host: host))
    }

    func queueSlider(brightness: Bool) {
        if brightness { pendingBrightness = lamp.brightness }
        else { pendingTemp = lamp.temp }
        revision += 1
        sliderUpdate?.cancel()
        sliderUpdate = Task {
            do { try await Task.sleep(for: .milliseconds(140)) } catch { return }
            flushSlider()
        }
    }

    private func flushSlider() {
        sliderUpdate?.cancel()
        sliderUpdate = nil
        let b = pendingBrightness, t = pendingTemp
        pendingBrightness = nil
        pendingTemp = nil
        if b != nil || t != nil { write(b, t) }
    }

    func write(_ brightness: Int? = nil, _ temp: Int? = nil, power: Bool? = nil) {
        guard online, !asking else { return }
        if sliderUpdate != nil { flushSlider() }
        if let power { lamp.on = power }
        send(Request(op: "write", host: host, brightness: brightness, temp: temp,
                     power: power.map { $0 ? "on" : "off" }))
    }

    func submit() {
        let input = prompt.trimmingCharacters(in: .whitespacesAndNewlines)
        guard !input.isEmpty, online, !asking else { return }
        flushSlider()
        asking = true
        send(Request(op: "ask", host: host, request: input))
    }

    private func send(_ req: Request) {
        let initial = !online
        if req.op != "read" { revision += 1; notice = "" }
        let version = revision
        let needName = initial && names[host] == host
        Device.queue.async {
            let raw = Device.call(req)
            let value = try? JSONDecoder().decode(Lamp.self, from: Data(raw.utf8))
            let name = needName && value != nil ? Device.call(Request(op: "name", host: req.host)) : ""
            DispatchQueue.main.async {
                if req.op == "read" { self.reading = false }
                if req.op == "ask" { self.asking = false }
                guard self.host == req.host, self.revision == version, !self.editingSlider else { return }
                if !name.isEmpty { self.names[req.host] = name }
                if let value {
                    if initial { self.remember() }
                    self.online = true
                    self.status = "Connected"
                    withAnimation(.snappy) {
                        self.lamp = value
                        if req.op == "ask" { self.prompt = ""; self.composing = false }
                    }
                } else if raw.hasPrefix("error:") {
                    self.notice = String(raw.dropFirst(6))
                } else {
                    self.online = false
                    self.status = "Offline · retrying"
                }
            }
        }
    }

    func focusStarted() {
        guard UserDefaults.standard.bool(forKey: "autoLight"), online, !asking else { return }
        restore = (host, lamp)
        write(85, 5000, power: true)
    }

    func focusStopped() {
        defer { restore = nil }
        guard let (ip, old) = restore, ip == host, UserDefaults.standard.bool(forKey: "autoLight") else { return }
        if old.on { write(old.brightness, old.temp, power: true) } else { write(power: false) }
    }
}
