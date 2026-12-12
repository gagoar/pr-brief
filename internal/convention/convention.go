// Package convention holds every fixed rule of pr-brief. Nothing here is
// configurable: a change to a rule is a plugin release.
package convention

const (
	// Diagram limits (Input -> Functions -> Output).
	MaxNodes    = 9
	MaxDiagrams = 3
	MaxEdges    = 14
	MaxLabel    = 28
	MaxContext  = 2

	// Review guide limits.
	MinReadRows = 1
	MaxReadRows = 7

	// A function with at least this risk score gets the `!` prefix and a red border.
	RiskClassThreshold = 2

	// A PR with this many code files or fewer gets no diagram.
	SmallPRFiles = 3

	// Brief: one paragraph, at most this many sentences.
	MaxBriefSentences = 5

	// An ASCII diagram line is at most this wide, so it does not scroll on a phone.
	MaxASCIIWidth = 78

	// The longest PR description each host accepts, in characters. GitHub answers longer
	// ones with HTTP 422. Azure DevOps stops at 4,000, so a description written for one
	// host can fail on the other. The check picks the limit for the host the PR lives on.
	MaxBodyCharsGitHub      = 65536
	MaxBodyCharsAzureDevOps = 4000
)

// Markers that delimit the generated description.
const (
	BeginPrefix  = "<!-- pr-brief:begin"
	End          = "<!-- pr-brief:end -->"
	PreviousOpen = "<!-- pr-brief:previous"
	PreviousEnd  = "pr-brief:previous:end -->"
	FoldOpen     = "<!-- pr-brief:fold"
	FoldEnd      = "<!-- pr-brief:fold:end -->"
	SkipPrefix   = "> pr-brief skipped:"
	NoDiagram    = "<!-- pr-brief:no-diagram:"
	ToolPrefix   = "<!-- pr-brief:tool v"
)

// Diagram formats. auto picks from the host: Azure DevOps gets ascii, because its Mermaid
// support depends on the tenant version; every other host gets mermaid.
const (
	FormatAuto    = "auto"
	FormatMermaid = "mermaid"
	FormatASCII   = "ascii"
	DefaultFormat = FormatAuto
	// ASCIIFence is the code-fence language of an ASCII flow diagram.
	ASCIIFence = "text"
)

var Formats = []string{FormatAuto, FormatMermaid, FormatASCII}

// Section headings, in required order.
var Sections = []string{"## Brief", "## Change map", "## Review guide"}

// Prose styles.
const (
	StyleSTEIceberg = "ste+iceberg"
	StyleSTE        = "ste"
	StyleIceberg    = "iceberg"
	DefaultStyle    = StyleSTEIceberg
)

var Styles = []string{StyleSTEIceberg, StyleSTE, StyleIceberg}

// Previous-description handling for improve.
const (
	PreviousDrop    = "drop"
	PreviousComment = "comment"
	PreviousFold    = "fold"
	DefaultPrevious = PreviousFold
)

var PreviousModes = []string{PreviousFold, PreviousComment, PreviousDrop}

// IcebergFlags is the fixed flag set passed to iceberg:edit.
var IcebergFlags = []string{"--no-em-dash", "--no-weakeners", "--strip-ai-commentary"}

// ConfigVersion is the only accepted "version" in config files.
const ConfigVersion = 1
