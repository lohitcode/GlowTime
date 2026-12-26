// Native transport boundary. Protocol decisions and UI live in Blood.
#import <Foundation/Foundation.h>
#include <arpa/inet.h>
#include <ifaddrs.h>
#include <net/if.h>
#include <net/if_dl.h>
#include <netdb.h>
#include <poll.h>
#include <sys/stat.h>
#include <unistd.h>

void glowtime_private_files(void) { umask(0077); }

uint64_t glowtime_now(void) {
    return clock_gettime_nsec_np(CLOCK_MONOTONIC) / 1000000;
}

uint64_t glowtime_time(char *out, size_t cap) {
    time_t t = time(NULL);
    struct tm local;
    localtime_r(&t, &local);
    return strftime(out, cap, "%FT%T%z|%A|%H|%Z|%I:%M %p", &local);
}

// Empty host: broadcast to each active network and return newline-separated
// peer addresses. Empty payload: identify the interface used by this route.
uint64_t glowtime_udp(const char *host, size_t hn, const char *data, size_t n,
                   char *out, size_t cap) {
    if (hn >= 256 || (hn && memchr(host, 0, hn))) return 0;
    int fd = socket(AF_INET, SOCK_DGRAM, 0);
    if (fd < 0) return 0;
    struct ifaddrs *ifs = NULL;
    size_t used = 0;
    if (hn) {
        char name[256] = {0};
        memcpy(name, host, hn);
        struct addrinfo hints = {.ai_family=AF_INET, .ai_socktype=SOCK_DGRAM}, *ai;
        if (getaddrinfo(name, "38899", &hints, &ai)) goto done;
        int rc = connect(fd, ai->ai_addr, ai->ai_addrlen);
        freeaddrinfo(ai);
        if (rc) goto done;
        if (!n) {
            struct sockaddr_in local;
            socklen_t len = sizeof local;
            if (getsockname(fd, (void *)&local, &len) || getifaddrs(&ifs)) goto done;
            // Loopback has no Ethernet address. Allow a local simulated bulb.
            if (local.sin_addr.s_addr == htonl(INADDR_LOOPBACK)) {
                used = snprintf(out, cap, "127.0.0.1|000000000000");
                goto done;
            }
            for (struct ifaddrs *i = ifs; i; i = i->ifa_next) {
                if (!i->ifa_addr || i->ifa_addr->sa_family != AF_INET ||
                    ((struct sockaddr_in *)i->ifa_addr)->sin_addr.s_addr != local.sin_addr.s_addr) continue;
                for (struct ifaddrs *j = ifs; j; j = j->ifa_next) {
                    if (!j->ifa_addr || j->ifa_addr->sa_family != AF_LINK ||
                        strcmp(i->ifa_name, j->ifa_name)) continue;
                    struct sockaddr_dl *link = (void *)j->ifa_addr;
                    if (link->sdl_alen != 6) continue;
                    const unsigned char *m = (void *)LLADDR(link);
                    char ip[INET_ADDRSTRLEN];
                    inet_ntop(AF_INET, &local.sin_addr, ip, sizeof ip);
                    used = snprintf(out, cap, "%s|%02x%02x%02x%02x%02x%02x", ip,
                                    m[0], m[1], m[2], m[3], m[4], m[5]);
                    goto done;
                }
            }
            goto done;
        }
        if (send(fd, data, n, 0) < 0) goto done;
    } else {
        int yes = 1;
        setsockopt(fd, SOL_SOCKET, SO_BROADCAST, &yes, sizeof yes);
        struct sockaddr_in to = {.sin_len=sizeof to, .sin_family=AF_INET,
            .sin_port=htons(38899), .sin_addr.s_addr=INADDR_BROADCAST};
        sendto(fd, data, n, 0, (void *)&to, sizeof to);
        if (!getifaddrs(&ifs)) {
            for (struct ifaddrs *i = ifs; i; i = i->ifa_next) {
                if (!(i->ifa_flags & IFF_UP) || !(i->ifa_flags & IFF_BROADCAST) ||
                    !i->ifa_broadaddr || i->ifa_broadaddr->sa_family != AF_INET) continue;
                to.sin_addr = ((struct sockaddr_in *)i->ifa_broadaddr)->sin_addr;
                sendto(fd, data, n, 0, (void *)&to, sizeof to);
            }
        }
    }
    uint64_t end = glowtime_now() + 2000;
    struct pollfd p = {fd, POLLIN, 0};
    for (;;) {
        uint64_t now = glowtime_now();
        if (now >= end || poll(&p, 1, (int)(end-now)) <= 0) break;
        struct sockaddr_in peer;
        socklen_t len = sizeof peer;
        char packet[8192];
        ssize_t got = recvfrom(fd, packet, sizeof packet, 0, (void *)&peer, &len);
        if (got <= 0) break;
        if (hn) {
            if ((size_t)got <= cap) memcpy(out, packet, used = got);
            break;
        }
        @autoreleasepool {
            NSData *bytes = [NSData dataWithBytes:packet length:got];
            id obj = [NSJSONSerialization JSONObjectWithData:bytes options:0 error:nil];
            if ([obj isKindOfClass:NSDictionary.class] &&
                [[obj objectForKey:@"result"] isKindOfClass:NSDictionary.class] &&
                used + INET_ADDRSTRLEN < cap) {
                char ip[INET_ADDRSTRLEN];
                inet_ntop(AF_INET, &peer.sin_addr, ip, sizeof ip);
                used += snprintf(out + used, cap - used, "%s\n", ip);
            }
        }
    }
done:
    if (ifs) freeifaddrs(ifs);
    close(fd);
    return used <= cap ? used : 0;
}

static NSString *text(const char *s, size_t n) {
    return [[NSString alloc] initWithBytes:s length:n encoding:NSUTF8StringEncoding];
}

// Never forward credentials to a redirect target.
@interface GlowTimeSession : NSObject <NSURLSessionTaskDelegate>
@end
@implementation GlowTimeSession
- (void)URLSession:(NSURLSession *)session task:(NSURLSessionTask *)task
 willPerformHTTPRedirection:(NSHTTPURLResponse *)response newRequest:(NSURLRequest *)request
 completionHandler:(void (^)(NSURLRequest *))completionHandler {
    completionHandler(nil);
}
@end

uint64_t glowtime_post(const char *url, size_t un, const char *key, size_t kn,
                    const char *body, size_t bn, char *out, size_t cap) {
    @autoreleasepool {
        NSURL *endpoint = [NSURL URLWithString:text(url, un)];
        if (!endpoint.host || (![endpoint.scheme.lowercaseString isEqual:@"https"] &&
             !([endpoint.scheme isEqual:@"http"] && [endpoint.host isEqual:@"127.0.0.1"]))) return 0;
        NSMutableURLRequest *req = [NSMutableURLRequest requestWithURL:endpoint];
        req.HTTPMethod = @"POST";
        req.HTTPBody = [NSData dataWithBytes:body length:bn];
        [req setValue:@"application/json" forHTTPHeaderField:@"Content-Type"];
        [req setValue:[@"Bearer " stringByAppendingString:text(key, kn)] forHTTPHeaderField:@"Authorization"];
        NSURLSessionConfiguration *cfg = NSURLSessionConfiguration.ephemeralSessionConfiguration;
        cfg.timeoutIntervalForResource = 14;
        NSURLSession *session = [NSURLSession sessionWithConfiguration:cfg delegate:[GlowTimeSession new] delegateQueue:nil];
        __block NSData *result = nil;
        for (int i = 0; i < 3; i++) {
            dispatch_semaphore_t wait = dispatch_semaphore_create(0);
            __block NSInteger code = 0;
            [[session dataTaskWithRequest:req completionHandler:^(NSData *data, NSURLResponse *r, NSError *err) {
                if (!err) {
                    code = [(NSHTTPURLResponse *)r statusCode];
                    if (code >= 200 && code < 300) result = data;
                }
                dispatch_semaphore_signal(wait);
            }] resume];
            dispatch_semaphore_wait(wait, DISPATCH_TIME_FOREVER);
            if (code && code != 429 && code < 500) break;
            if (i < 2) usleep(200000 << i);
        }
        [session finishTasksAndInvalidate];
        if (!result.length || result.length > cap) return 0;
        memcpy(out, result.bytes, result.length);
        return result.length;
    }
}
