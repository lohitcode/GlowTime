import Foundation

@main
struct MacTests {
    static func main() throws {
        var timer = WorkTimer()
        timer.start(1000)
        precondition(!timer.active)
        timer.seconds = 3661
        precondition(clockText(timer.seconds) == "01:01:01")
        timer.start(1000)
        timer.pause(2250)
        precondition(timer.left(4000) == 3659750)
        timer.start(5000)
        let restored = try JSONDecoder().decode(WorkTimer.self, from: JSONEncoder().encode(timer))
        precondition(restored.left(5750) == 3659000)
        timer.stop(5750)
        precondition(timer.intervals.count == 2 && timer.sessions.count == 1 && timer.seconds == 3661)
        timer.seconds = 10
        timer.start(86395000)
        precondition(timer.left(99000000) == 0)
        timer.stop(99000000)
        var utc = Calendar(identifier: .gregorian)
        utc.timeZone = TimeZone(secondsFromGMT: 0)!
        precondition(timer.worked(on: Date(timeIntervalSince1970: 0), now: 99000000, calendar: utc) == 7)
        precondition(timer.worked(on: Date(timeIntervalSince1970: 86400), now: 99000000, calendar: utc) == 5)
        precondition(timer.workedLast24Hours(now: 99_000_000) == 10)
        precondition(timer.workedLast24Hours(now: 172_800_000) == 5)
        precondition(timer.workedLast24Hours(now: 172_805_000) == 0)
        timer.start(172_806_000)
        precondition(timer.workedLast24Hours(now: 172_809_000) == 3)
        timer.pause(172_809_000)
        precondition(timer.workedLast24Hours(now: 172_819_000) == 3)
        print("Timer, pause, restoration, expiry, midnight and rolling 24-hour totals passed")
        guard ProcessInfo.processInfo.environment["GLOWTIME_TEST"] == "1" else { return }
        let host = "127.0.0.1"
        func check(_ req: Request, _ expected: Lamp) throws {
            let raw = Device.call(req)
            guard raw.first == "{" else { fatalError("\(req.op): \(raw)") }
            let lamp = try JSONDecoder().decode(Lamp.self, from: Data(raw.utf8))
            precondition(lamp == expected)
        }
        try check(Request(op: "write", host: host, brightness: 44, temp: 3300, power: "on"),
                  Lamp(on: true, brightness: 44, temp: 3300))
        try check(Request(op: "ask", host: host, request: "read \"now\""),
                  Lamp(on: true, brightness: 51, temp: 3650))
        try check(Request(op: "write", host: host, power: "off"),
                  Lamp(on: false, brightness: 51, temp: 3650))
        print("Swift → Blood → Swift transport passed")
    }
}
