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
	Findings []Finding `cbor:"0,keyasint,omitempty"`
}
