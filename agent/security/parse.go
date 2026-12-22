package security

import (
	"bytes"
	"net/netip"

	entity "github.com/henrygd/beszel/internal/entities/security"
)

// maxTargetLen is how much of a request target is inspected.
const maxTargetLen = 1024

// probePaths are requested by vulnerability scanners and have no reason to show
// up repeatedly from one client. Keep login pages out: those are used normally.
var probePaths = [][]byte{
	[]byte("/.env"),
	[]byte("/.git/"),
	[]byte("/.aws/"),
	[]byte("/.ssh/"),
	[]byte("/.svn/"),
	[]byte("/.htpasswd"),
	[]byte("/wp-config"),
	[]byte("/phpinfo"),
	[]byte("/phpunit"),
	[]byte("/eval-stdin"),
	[]byte("/cgi-bin/"),
	[]byte("/actuator/env"),
	[]byte("/actuator/heapdump"),
	[]byte("/boaform"),
	[]byte("/hnap1"),
	[]byte("/_ignition/"),
	[]byte("/etc/passwd"),
}

// injectionPayloads are matched against the decoded, lowercased request target.
var injectionPayloads = [][]byte{
	[]byte("../../"),
	[]byte(`..\..\`),
	[]byte("/etc/passwd"),
	[]byte("union select"),
	[]byte("union all select"),
	[]byte("information_schema"),
	[]byte("' or '1'='1"),
	[]byte("${jndi:"),
	[]byte("<script"),
	[]byte("php://"),
	[]byte("allow_url_include"),
	[]byte("/bin/sh"),
	[]byte("/bin/bash"),
	[]byte(";wget "),
	[]byte(";curl "),
}

var loginPaths = [][]byte{
	[]byte("login"),
	[]byte("signin"),
	[]byte("sign-in"),
	[]byte("/auth"),
}

var minerMarkers = [][]byte{
	[]byte("stratum+tcp://"),
	[]byte("stratum+ssl://"),
	[]byte("XMRig/"),
	[]byte("xmrig/"),
}

var (
	jndi         = []byte("${jndi:")
	httpVersion  = []byte(" HTTP/")
	portWord     = []byte(" port ")
	sudoFailure  = []byte("(sudo:auth): authentication failure")
	suFailure    = []byte("(su:auth): authentication failure")
	suLFailure   = []byte("(su-l:auth): authentication failure")
	wpLogin      = []byte("/wp-login.php")
	dropbearFrom = []byte(" from ")
)

var sshFailures = [][]byte{
	[]byte("Failed password for "),
	[]byte("Failed keyboard-interactive/pam for "),
	// Servers that only accept keys log no failed password, just a closed connection.
	[]byte("Connection closed by invalid user "),
	[]byte("Connection closed by authenticating user "),
	[]byte("Connection reset by invalid user "),
	[]byte("Connection reset by authenticating user "),
	[]byte("Disconnected from invalid user "),
	[]byte("Disconnected from authenticating user "),
}

// Only password logins: a brute force can't end in a public key login, but a
// client that offers several keys can look like one.
var sshSuccesses = [][]byte{
	[]byte("Accepted password for "),
	[]byte("Accepted keyboard-interactive/pam for "),
}

var dropbearFailures = [][]byte{
	[]byte("Bad password attempt for "),
	[]byte("Login attempt for nonexistent user"),
}

var dropbearSuccess = []byte("Password auth succeeded for ")

// HostLine inspects one message from the host's authentication log.
func (t *Tracker) HostLine(line []byte) {
	if t.sshLine(line, entity.HostSource) {
		return
	}
	if bytes.Contains(line, sudoFailure) || bytes.Contains(line, suFailure) || bytes.Contains(line, suLFailure) {
		t.Add(entity.RuleSudoFailures, entity.HostSource, netip.Addr{})
	}
}

// SynFlood records whether this scan found an unusual number of half-open connections.
func (t *Tracker) SynFlood(high bool) {
	if high && t.synHigh {
		t.Add(entity.RuleSynFlood, entity.HostSource, netip.Addr{})
	}
	t.synHigh = high
}

// ContainerLine inspects one line of a container's output.
func (t *Tracker) ContainerLine(line []byte, source string) {
	if req, ok := parseRequest(line); ok {
		t.request(req, line, source)
		return
	}
	for _, marker := range minerMarkers {
		if bytes.Contains(line, marker) {
			t.Add(entity.RuleMiner, source, netip.Addr{})
			return
		}
	}
	t.sshLine(line, source)
}

func (t *Tracker) sshLine(line []byte, source string) bool {
	if ip, ok := addrBeforePort(line); ok {
		if containsAny(line, sshFailures) {
			t.sshFailure(source, ip, sshUsername(line, sshFailures))
			return true
		}
		if containsAny(line, sshSuccesses) {
			t.sshLogin(source, ip, sshUsername(line, sshSuccesses))
			return true
		}
		return false
	}
	failed := containsAny(line, dropbearFailures)
	if !failed && !bytes.Contains(line, dropbearSuccess) {
		return false
	}
	i := bytes.LastIndex(line, dropbearFrom)
	if i < 0 {
		return false
	}
	ip, ok := parseAddr(firstField(line[i+len(dropbearFrom):]))
	if !ok {
		return false
	}
	if failed {
		t.sshFailure(source, ip, sshUsername(line, dropbearFailures))
	} else {
		t.sshLogin(source, ip, sshUsername(line, [][]byte{dropbearSuccess}))
	}
	return true
}

func (t *Tracker) sshLogin(source string, ip netip.Addr, user string) {
	if user != "" && t.sshUsers[sshUserKey{source, ip, user}].sum() >= sshFailuresBeforeLogin {
		t.Add(entity.RuleSSHLoginAfterFailures, source, ip)
	}
}

// sshUsername extracts one bounded account name following a known log marker.
func sshUsername(line []byte, markers [][]byte) string {
	for _, marker := range markers {
		i := bytes.Index(line, marker)
		if i < 0 {
			continue
		}
		// Invalid accounts still contribute to brute force counts, but cannot
		// be correlated with a later login to an existing account.
		if bytes.Equal(marker, dropbearFailures[1]) || bytes.Contains(marker, []byte("invalid user")) {
			return ""
		}
		rest := line[i+len(marker):]
		end := bytes.LastIndex(rest, dropbearFrom)
		if end < 0 {
			// OpenSSH also logs "authenticating user <name> <ip> port ...".
			port := bytes.LastIndex(rest, portWord)
			if port < 0 {
				return ""
			}
			end = bytes.LastIndexByte(rest[:port], ' ')
		}
		if end <= 0 || end > 130 {
			return ""
		}
		name := rest[:end]
		if len(name) >= 2 && name[0] == '\'' && name[len(name)-1] == '\'' {
			name = name[1 : len(name)-1]
		}
		if len(name) == 0 || len(name) > 128 || bytes.ContainsAny(name, " \t\r\n") {
			return ""
		}
		return string(name)
	}
	return ""
}

// addrBeforePort returns the address in "... <addr> port <n>". It uses the last
// match because user names come earlier in the line and are chosen by the client.
func addrBeforePort(line []byte) (netip.Addr, bool) {
	i := bytes.LastIndex(line, portWord)
	if i < 0 {
		return netip.Addr{}, false
	}
	return parseAddr(line[bytes.LastIndexByte(line[:i], ' ')+1 : i])
}

// request is a parsed access log entry. Its slices point into the log line.
type request struct {
	ip     netip.Addr
	method []byte
	target []byte
	status int
}

func (t *Tracker) request(req request, line []byte, source string) {
	target := decodeTarget(t.scratch[:0], req.target)

	// ${jndi: is usually sent in a header, which ends up elsewhere in the line.
	if containsAny(target, injectionPayloads) || bytes.Contains(line, jndi) {
		t.Add(entity.RuleWebInjection, source, req.ip)
		return
	}
	if containsAny(target, probePaths) {
		t.Add(entity.RuleWebScan, source, req.ip)
		return
	}
	if string(req.method) != "POST" {
		return
	}
	rejected := req.status == 401 || req.status == 403 || req.status == 429
	if rejected && containsAny(target, loginPaths) ||
		// WordPress answers a failed login with 200 and a successful one with a redirect.
		req.status == 200 && bytes.Contains(target, wpLogin) {
		t.Add(entity.RuleWebLoginBruteForce, source, req.ip)
	}
}

// parseRequest reads common/combined access logs (nginx, Apache, Traefik) and
// JSON access logs (Caddy, Traefik).
func parseRequest(line []byte) (request, bool) {
	if len(line) > 0 && line[0] == '{' {
		return parseJSONRequest(line)
	}
	// <addr> - <user> [<time>] "<METHOD> <target> HTTP/1.1" <status> ...
	end := bytes.Index(line, httpVersion)
	if end < 0 {
		return request{}, false
	}
	start := bytes.IndexByte(line[:end], '"')
	if start < 0 {
		return request{}, false
	}
	method, target, ok := bytes.Cut(line[start+1:end], []byte{' '})
	if !ok || !isMethod(method) {
		return request{}, false
	}
	req := request{method: method, target: target}
	if _, rest, ok := bytes.Cut(line[end:], []byte(`" `)); ok {
		req.status = leadingInt(rest)
	}
	// Some proxies put the virtual host before the address.
	prefix := line[:start]
	for range 4 {
		field := firstField(prefix)
		if len(field) == 0 {
			break
		}
		if ip, ok := parseAddr(field); ok {
			req.ip = ip
			break
		}
		prefix = bytes.TrimLeft(prefix, " ")[len(field):]
	}
	return req, true
}

// The keys include both quotes. A client can't forge them from inside a value,
// where the quotes are escaped.
var (
	jsonAddrKeys   = [][]byte{[]byte(`"client_ip":`), []byte(`"ClientHost":`), []byte(`"remote_ip":`), []byte(`"remote_addr":`)}
	jsonMethodKeys = [][]byte{[]byte(`"method":`), []byte(`"RequestMethod":`), []byte(`"request_method":`)}
	jsonTargetKeys = [][]byte{[]byte(`"uri":`), []byte(`"RequestPath":`), []byte(`"request_uri":`)}
	jsonStatusKeys = [][]byte{[]byte(`"status":`), []byte(`"DownstreamStatus":`)}
)

func parseJSONRequest(line []byte) (request, bool) {
	req := request{method: jsonValue(line, jsonMethodKeys)}
	if !isMethod(req.method) {
		return request{}, false
	}
	if req.target = jsonValue(line, jsonTargetKeys); len(req.target) == 0 {
		return request{}, false
	}
	req.ip, _ = parseAddr(jsonValue(line, jsonAddrKeys))
	req.status = leadingInt(jsonValue(line, jsonStatusKeys))
	return req, true
}

// jsonValue returns the raw string or number after the first key that is present.
func jsonValue(line []byte, keys [][]byte) []byte {
	for _, key := range keys {
		i := bytes.Index(line, key)
		if i < 0 {
			continue
		}
		value := bytes.TrimLeft(line[i+len(key):], " ")
		if len(value) == 0 || value[0] != '"' {
			return value
		}
		value = value[1:]
		for j := 0; j < len(value); j++ {
			switch value[j] {
			case '\\':
				j++
			case '"':
				return value[:j]
			}
		}
		return value
	}
	return nil
}

func isMethod(b []byte) bool {
	switch string(b) {
	case "GET", "POST", "HEAD", "PUT", "DELETE", "PATCH", "OPTIONS", "PROPFIND":
		return true
	}
	return false
}

// decodeTarget lowercases target and undoes up to two levels of percent-encoding,
// which scanners use to slip past filters. dst must have maxTargetLen capacity.
func decodeTarget(dst, target []byte) []byte {
	dst = append(dst, target[:min(len(target), maxTargetLen)]...)
	for range 2 {
		n := 0
		decoded := false
		for i := 0; i < len(dst); i++ {
			c := dst[i]
			if c == '%' && i+2 < len(dst) {
				hi, lo := unhex(dst[i+1]), unhex(dst[i+2])
				if hi >= 0 && lo >= 0 {
					c = byte(hi<<4 | lo)
					i += 2
					decoded = true
				}
			}
			if c == '+' {
				c = ' '
			} else if c >= 'A' && c <= 'Z' {
				c += 'a' - 'A'
			}
			dst[n] = c
			n++
		}
		dst = dst[:n]
		if !decoded {
			break
		}
	}
	return dst
}

func unhex(c byte) int {
	switch {
	case c >= '0' && c <= '9':
		return int(c - '0')
	case c >= 'a' && c <= 'f':
		return int(c-'a') + 10
	case c >= 'A' && c <= 'F':
		return int(c-'A') + 10
	}
	return -1
}

// parseAddr parses an address with an optional port and surrounding punctuation.
func parseAddr(b []byte) (netip.Addr, bool) {
	b = bytes.Trim(b, `"',<>`)
	// Longest is a bracketed IPv6 address with a port. This also skips the
	// error allocation in netip for most text that is not an address.
	if len(b) < 2 || len(b) > 60 || (unhex(b[0]) < 0 && b[0] != ':' && b[0] != '[') {
		return netip.Addr{}, false
	}
	if bytes.IndexByte(b, '.') < 0 && bytes.IndexByte(b, ':') < 0 {
		return netip.Addr{}, false
	}
	s := string(b)
	if ip, err := netip.ParseAddr(s); err == nil {
		return ip.Unmap().WithZone(""), true
	}
	if ap, err := netip.ParseAddrPort(s); err == nil {
		return ap.Addr().Unmap().WithZone(""), true
	}
	return netip.Addr{}, false
}

func firstField(b []byte) []byte {
	b = bytes.TrimLeft(b, " ")
	if i := bytes.IndexByte(b, ' '); i >= 0 {
		return b[:i]
	}
	return b
}

func leadingInt(b []byte) (n int) {
	for _, c := range b[:min(len(b), 3)] {
		if c < '0' || c > '9' {
			break
		}
		n = n*10 + int(c-'0')
	}
	return n
}

func containsAny(b []byte, needles [][]byte) bool {
	for _, needle := range needles {
		if bytes.Contains(b, needle) {
			return true
		}
	}
	return false
}
