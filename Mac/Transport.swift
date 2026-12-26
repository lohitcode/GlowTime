import Foundation
import Darwin

// Called synchronously on the device queue by the Blood WiZ / Jev clients.
private typealias Bytes = UnsafePointer<UInt8>
private func text(_ p: Bytes?, _ n: Int) -> String {
    String(decoding: UnsafeBufferPointer(start: p, count: n), as: UTF8.self)
}
private func copy(_ data: Data, _ out: UnsafeMutablePointer<UInt8>, _ cap: Int) -> UInt64 {
    guard data.count <= cap else { return 0 }
    data.copyBytes(to: out, count: data.count)
    return UInt64(data.count)
}

@_cdecl("glowtime_time")
func localTime(_ out: UnsafeMutablePointer<UInt8>, _ cap: Int) -> UInt64 {
    let formatter = DateFormatter()
    formatter.locale = Locale(identifier: "en_US_POSIX")
    formatter.dateFormat = "yyyy-MM-dd'T'HH:mm:ssZ'|'EEEE'|'HH'|'zzz'|'hh:mm a"
    return copy(Data(formatter.string(from: Date()).utf8), out, cap)
}

private func withAddress<T>(_ addr: inout sockaddr_in,
                            _ f: (UnsafeMutablePointer<sockaddr>, socklen_t) -> T) -> T {
    withUnsafeMutablePointer(to: &addr) { p in
        p.withMemoryRebound(to: sockaddr.self, capacity: 1) { f($0, socklen_t(MemoryLayout<sockaddr_in>.size)) }
    }
}

private func interfaces(_ visit: (ifaddrs) -> Void) {
    var head: UnsafeMutablePointer<ifaddrs>?
    guard getifaddrs(&head) == 0 else { return }
    defer { freeifaddrs(head) }
    var node = head
    while let current = node {
        visit(current.pointee)
        node = current.pointee.ifa_next
    }
}

private func identity(_ fd: Int32) -> String {
    var local = sockaddr_in()
    var len = socklen_t(MemoryLayout<sockaddr_in>.size)
    guard withAddress(&local, { p, _ in getsockname(fd, p, &len) }) == 0 else { return "" }
    let ip = String(cString: inet_ntoa(local.sin_addr))
    if ip == "127.0.0.1" { return "\(ip)|000000000000" }
    var name = ""
    var mac = ""
    interfaces { item in
        guard let addr = item.ifa_addr, addr.pointee.sa_family == AF_INET else { return }
        let v4 = UnsafeRawPointer(addr).assumingMemoryBound(to: sockaddr_in.self).pointee
        if v4.sin_addr.s_addr == local.sin_addr.s_addr { name = String(cString: item.ifa_name) }
    }
    interfaces { item in
        guard let addr = item.ifa_addr, addr.pointee.sa_family == AF_LINK,
              String(cString: item.ifa_name) == name else { return }
        let raw = UnsafeRawPointer(addr)
        let link = raw.assumingMemoryBound(to: sockaddr_dl.self).pointee
        guard link.sdl_alen == 6, let base = MemoryLayout<sockaddr_dl>.offset(of: \.sdl_data) else { return }
        let pos = base + Int(link.sdl_nlen)
        guard pos + 6 <= link.sdl_len else { return }
        mac = (0..<6).map { String(format: "%02x", raw.load(fromByteOffset: pos + $0, as: UInt8.self)) }.joined()
    }
    return mac.isEmpty ? "" : "\(ip)|\(mac)"
}

@_cdecl("glowtime_udp")
func udp(_ host: UnsafePointer<UInt8>?, _ hn: Int, _ body: UnsafePointer<UInt8>?, _ n: Int,
         _ out: UnsafeMutablePointer<UInt8>, _ cap: Int) -> UInt64 {
    let fd = socket(AF_INET, SOCK_DGRAM, IPPROTO_UDP)
    guard fd >= 0 else { return 0 }
    defer { close(fd) }
    if hn > 0 {
        let address = text(host, hn)
        var hints = addrinfo()
        hints.ai_family = AF_INET
        hints.ai_socktype = SOCK_DGRAM
        var result: UnsafeMutablePointer<addrinfo>?
        guard !address.utf8.contains(0), getaddrinfo(address, "38899", &hints, &result) == 0,
              let info = result else { return 0 }
        defer { freeaddrinfo(info) }
        guard connect(fd, info.pointee.ai_addr, info.pointee.ai_addrlen) == 0 else { return 0 }
        if n == 0 { return copy(Data(identity(fd).utf8), out, cap) }
        guard send(fd, body, n, 0) == n else { return 0 }
    } else {
        var yes: Int32 = 1
        _ = setsockopt(fd, SOL_SOCKET, SO_BROADCAST, &yes, 4)
        var broadcasts: Set<UInt32> = [.max]
        interfaces { item in
            guard item.ifa_flags & UInt32(IFF_UP | IFF_BROADCAST) == UInt32(IFF_UP | IFF_BROADCAST),
                  let addr = item.ifa_dstaddr, addr.pointee.sa_family == AF_INET else { return }
            broadcasts.insert(UnsafeRawPointer(addr).assumingMemoryBound(to: sockaddr_in.self).pointee.sin_addr.s_addr)
        }
        for ip in broadcasts {
            var target = sockaddr_in()
            target.sin_len = UInt8(MemoryLayout<sockaddr_in>.size)
            target.sin_family = sa_family_t(AF_INET)
            target.sin_port = UInt16(38899).bigEndian
            target.sin_addr.s_addr = ip
            _ = withAddress(&target) { sendto(fd, body, n, 0, $0, $1) }
        }
    }
    var pollFD = pollfd(fd: fd, events: Int16(POLLIN), revents: 0)
    let deadline = ProcessInfo.processInfo.systemUptime + 2
    var found = Set<String>()
    while true {
        let ms = Int32((deadline - ProcessInfo.processInfo.systemUptime) * 1000)
        guard ms > 0, poll(&pollFD, 1, ms) > 0 else { break }
        var peer = sockaddr_in()
        var len = socklen_t(MemoryLayout<sockaddr_in>.size)
        let size = withAddress(&peer) { p, _ in recvfrom(fd, out, cap, 0, p, &len) }
        guard size > 0 else { break }
        if hn != 0 { return UInt64(size) }
        if let json = try? JSONSerialization.jsonObject(with: Data(bytes: out, count: size)) as? [String: Any],
           json["result"] is [String: Any] {
            found.insert(String(cString: inet_ntoa(peer.sin_addr)))
        }
    }
    return copy(Data(found.sorted().joined(separator: "\n").utf8), out, cap)
}

private final class Response: NSObject, URLSessionTaskDelegate, @unchecked Sendable {
    let done = DispatchSemaphore(value: 0)
    var code = 0
    var bytes = Data()
    func urlSession(_ session: URLSession, task: URLSessionTask, willPerformHTTPRedirection response: HTTPURLResponse,
                    newRequest request: URLRequest, completionHandler: @escaping (URLRequest?) -> Void) {
        completionHandler(nil)
    }
}

@_cdecl("glowtime_post")
func post(_ url: UnsafePointer<UInt8>, _ un: Int, _ key: UnsafePointer<UInt8>, _ kn: Int,
          _ body: UnsafePointer<UInt8>, _ bn: Int, _ out: UnsafeMutablePointer<UInt8>, _ cap: Int) -> UInt64 {
    guard let endpoint = URL(string: text(url, un)), endpoint.host != nil,
          endpoint.scheme == "https" || (endpoint.scheme == "http" && endpoint.host == "127.0.0.1") else { return 0 }
    var request = URLRequest(url: endpoint)
    request.httpMethod = "POST"
    request.httpBody = Data(bytes: body, count: bn)
    request.setValue("application/json", forHTTPHeaderField: "Content-Type")
    request.setValue("Bearer " + text(key, kn), forHTTPHeaderField: "Authorization")
    for index in 0..<3 {
        let result = Response()
        let config = URLSessionConfiguration.ephemeral
        config.timeoutIntervalForResource = 14
        let session = URLSession(configuration: config, delegate: result, delegateQueue: nil)
        session.dataTask(with: request) { data, response, error in
            if error == nil {
                result.code = (response as? HTTPURLResponse)?.statusCode ?? 0
                result.bytes = data ?? Data()
            }
            result.done.signal()
        }.resume()
        result.done.wait()
        session.finishTasksAndInvalidate()
        if (200..<300).contains(result.code) { return copy(result.bytes, out, cap) }
        if result.code != 0 && result.code != 429 && result.code < 500 { break }
        if index < 2 { usleep(200_000 << index) }
    }
    return 0
}
