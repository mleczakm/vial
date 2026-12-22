// Package security defines the security findings that agents report to the hub.
package security

// Rule identifies what a finding detected. Values are part of the wire format.
type Rule string

const (
	// RuleSSHBruteForce is many failed SSH logins.
	RuleSSHBruteForce Rule = "ssh_bruteforce"
	// RuleSSHLoginAfterFailures is a successful password login from an address that had just failed repeatedly.
	RuleSSHLoginAfterFailures Rule = "ssh_login_after_failures"
	// RuleSudoFailures is repeated failed sudo or su authentication.
	RuleSudoFailures Rule = "sudo_failures"
	// RuleWebLoginBruteForce is many rejected web login requests.
	RuleWebLoginBruteForce Rule = "web_login_bruteforce"
	// RuleWebScan is probing for sensitive or vulnerable paths.
	RuleWebScan Rule = "web_scan"
	// RuleWebInjection is requests carrying injection or traversal payloads.
	RuleWebInjection Rule = "web_injection"
	// RuleMiner is cryptocurrency miner output in a container's logs.
	RuleMiner Rule = "miner"
	// RuleSynFlood is an unusual number of half-open TCP connections.
	RuleSynFlood Rule = "syn_flood"
)

// HostSource is the Finding.Source used for the host itself rather than a container.
const HostSource = ""

// Finding is one active detection. It never contains log text: logs may hold
// secrets, and their content is controlled by whoever sends the requests.
type Finding struct {
	Rule     Rule     `cbor:"0,keyasint"`
	Source   string   `cbor:"1,keyasint,omitempty"` // container name, or HostSource
	Critical bool     `cbor:"2,keyasint,omitempty"` // likely compromise rather than an attempt
	Count    uint32   `cbor:"3,keyasint"`           // matching events in the detection window
	IPs      []string `cbor:"4,keyasint,omitempty"` // most active addresses, highest first
}

// Report is the agent's current set of findings. A nil report means the agent
// has not scanned; an empty one means it scanned and found nothing.
type Report struct {
	Findings           []Finding   `cbor:"0,keyasint,omitempty"`
	Incomplete         bool        `cbor:"1,keyasint,omitempty"` // one or more sources could not be fully scanned
	HostLogStatus      string      `cbor:"2,keyasint,omitempty"` // available, unavailable, or incomplete
	UnavailableSources []string    `cbor:"3,keyasint,omitempty"` // failed or skipped containers (bounded)
	ScannedAt          int64       `cbor:"4,keyasint,omitempty"` // Unix seconds
	RecentGaps         []SourceGap `cbor:"5,keyasint,omitempty"`
	DockerStatus       string      `cbor:"6,keyasint,omitempty"` // available, unavailable, or unconfigured
}

// MaxReportedSources limits each source list in the agent report and the hub API.
const MaxReportedSources = 64

// SourceGap records a recovery that could have skipped log entries.
type SourceGap struct {
	Source string `json:"source" cbor:"0,keyasint"`
	Time   int64  `json:"time" cbor:"1,keyasint"`
	Reason string `json:"reason" cbor:"2,keyasint"`
}

// SourceStatus is the bounded, non-sensitive coverage summary exposed by the hub.
type SourceStatus struct {
	ScannedAt          int64       `json:"scannedAt"`
	ReceivedAt         int64       `json:"receivedAt"`
	Incomplete         bool        `json:"incomplete"`
	HostLogStatus      string      `json:"hostLogStatus"`
	UnavailableSources []string    `json:"unavailableSources"`
	RecentGaps         []SourceGap `json:"recentGaps"`
	DockerStatus       string      `json:"dockerStatus"`
}
