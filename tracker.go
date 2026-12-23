package progress

// Strategy selects the progress tracking strategy used to render status updates.
type Strategy int

const (
	// Standard is the default tracker, and is suitable for tracking mostly unique status updates.
	Standard Strategy = iota

	// Unique is suitable for tracking repetitive status updates.
	Unique

	// Fraction renders status updates as a proper fraction (x/y).
	Fraction

	// Percent renders only the percentage of completed work.
	Percent
)

// statusTracker tracks the current work completion progress status.
type statusTracker interface {
	init()                // initializes tracker-specific UI layout configuration and metadata
	store(uint64, string) // stores the current status string
	load() string         // returns the current status string
	layout() layout       // returns the UI layout configuration and metadata for a tracker
	setLayout(*layout)    // sets the UI layout configuration and metadata for a tracker (in prepareTerminal())
	addTotal(uint64)      // increases the total work budget when new tasks are discovered
}

func getTracker(strat Strategy, totalUnits uint64) statusTracker {
	var tracker statusTracker

	switch strat {
	case Unique:  tracker = &uniqueTracker{}
	case Percent: tracker = &percentTracker{}
	case Fraction:
		switch totalUnits {
		case 0:
			tracker = &standardTracker{} // silently fall back to a sensible progress tracking strategy
		default:
			ft := &fractionTracker{}
			ft.total.Store(totalUnits)
			tracker = ft
		}
	default: tracker = &standardTracker{}
	}

	tracker.init()

	return tracker
}
