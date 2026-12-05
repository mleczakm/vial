// Package beszel provides core application constants and version information
// which are used throughout the application.
package beszel

import "github.com/blang/semver"

const (
	// Version is the current version of the application.
	Version     = "0.22.2"
	// AppName is the protocol identifier shared with Beszel (SSH version banner,
	// legacy data directory). Vial keeps it so Vial and Beszel hubs/agents interoperate.
	AppName = "beszel"
	// DisplayName is the user-facing product name. Vial is a fork of Beszel.
	DisplayName = "Vial"
	// HubBinary and AgentBinary are the names of the Vial executables.
	HubBinary   = "vial"
	AgentBinary = "vial-agent"
	// HubDataDir is the hub's default data directory; LegacyHubDataDir is
	// Beszel's, used when it already holds a database (1:1 migration).
	HubDataDir       = "vial_data"
	LegacyHubDataDir = "beszel_data"
	// ReleaseOwner and ReleaseRepo identify the GitHub repository that
	// publishes releases used by `update` (Vial, a Beszel fork).
	ReleaseOwner = "mleczakm"
	ReleaseRepo  = "vial"
)

// MinVersionCbor is the minimum supported version for CBOR compatibility.
var MinVersionCbor = semver.MustParse("0.12.0")

// MinVersionAgentResponse is the minimum supported version for AgentResponse compatibility.
var MinVersionAgentResponse = semver.MustParse("0.13.0")

// MinVersionZfsData is the minimum agent version that supports ZFS detail requests.
var MinVersionZfsData = semver.MustParse("0.18.9")

// MinVersionNetworkMonitors is the minimum agent version that supports network monitor sync.
var MinVersionNetworkMonitors = semver.MustParse("0.20.0")

// MinVersionMonitorIPVersion is the minimum agent version that honors a monitor's IP version.
var MinVersionMonitorIPVersion = semver.MustParse("0.22.0")
