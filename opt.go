package command

import gloo "github.com/gloo-foo/framework"

// Option is one setting of [Uniq].
type Option = gloo.Option[Settings]

// uniqDuplicatesOnlyFlag enables -d: emit only groups that repeat.
type uniqDuplicatesOnlyFlag bool

const (
	UniqDuplicatesOnly   uniqDuplicatesOnlyFlag = true
	UniqNoDuplicatesOnly uniqDuplicatesOnlyFlag = false
)

// uniqUniqueOnlyFlag enables -u: emit only groups that do not repeat.
type uniqUniqueOnlyFlag bool

const (
	UniqUniqueOnly   uniqUniqueOnlyFlag = true
	UniqNoUniqueOnly uniqUniqueOnlyFlag = false
)

// uniqCountFlag enables -c: prefix each emitted line with its occurrence count.
type uniqCountFlag bool

const (
	UniqCount   uniqCountFlag = true
	UniqNoCount uniqCountFlag = false
)

// uniqIgnoreCaseFlag enables -i: compare lines case-insensitively.
type uniqIgnoreCaseFlag bool

const (
	UniqIgnoreCase   uniqIgnoreCaseFlag = true
	UniqNoIgnoreCase uniqIgnoreCaseFlag = false
)

// Settings is what the options of one [Uniq] call select.
type Settings struct {
	duplicatesOnlyEnabled uniqDuplicatesOnlyFlag
	uniqueOnlyEnabled     uniqUniqueOnlyFlag
	countEnabled          uniqCountFlag
	ignoreCaseEnabled     uniqIgnoreCaseFlag
}

// Configure returns the settings with v in effect.
func (v uniqDuplicatesOnlyFlag) Configure(s Settings) Settings { s.duplicatesOnlyEnabled = v; return s }

// Configure returns the settings with v in effect.
func (v uniqUniqueOnlyFlag) Configure(s Settings) Settings { s.uniqueOnlyEnabled = v; return s }

// Configure returns the settings with v in effect.
func (v uniqCountFlag) Configure(s Settings) Settings { s.countEnabled = v; return s }

// Configure returns the settings with v in effect.
func (v uniqIgnoreCaseFlag) Configure(s Settings) Settings { s.ignoreCaseEnabled = v; return s }
