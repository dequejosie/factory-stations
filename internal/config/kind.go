package config

type Role int

const (
	RunsByItself Role = iota
	WaitsForPerson
	Finishes
)

type KindInfo struct {
	Role        Role
	NeedsSkills bool
	NeedsRun    bool
	// NeedsAgentCommand, NeedsTimeout: an agent loops without end if nothing stops it, and costs money while it does.
	NeedsAgentCommand bool
	NeedsTimeout      bool
	// NeedsCheckBeforeDone: the stage's own report of success is a claim, so another stage must check it before a ticket finishes.
	NeedsCheckBeforeDone bool
}

// kindTable is the one place that says what each kind means. Everything else asks it through Info.
var kindTable = []struct {
	kind Kind
	info KindInfo
}{
	{KindAgent, KindInfo{Role: RunsByItself, NeedsSkills: true, NeedsAgentCommand: true, NeedsTimeout: true, NeedsCheckBeforeDone: true}},
	{KindScript, KindInfo{Role: RunsByItself, NeedsRun: true}},
	{KindHuman, KindInfo{Role: WaitsForPerson}},
	{KindDone, KindInfo{Role: Finishes}},
}

func (k Kind) Info() (KindInfo, bool) {
	for _, entry := range kindTable {
		if entry.kind == k {
			return entry.info, true
		}
	}
	return KindInfo{}, false
}

func Kinds() []Kind {
	kinds := make([]Kind, 0, len(kindTable))
	for _, entry := range kindTable {
		kinds = append(kinds, entry.kind)
	}
	return kinds
}

// Role is false for an unknown kind, which Validate reports on its own.
func (s Stage) Role() (Role, bool) {
	info, known := s.Kind.Info()
	return info.Role, known
}
