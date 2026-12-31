package archive

import "io"

// Facts is how the archive is, for whoever tells the user in plain words.
type Facts struct {
	On    bool
	Off   bool   // it was set up, and somebody turned it off
	Kept  int    // conversations
	Away  bool   // there is a copy off this computer, and it got there
	Wrong string // the user has to know this before anything else
}

// Know reads them without changing anything.
func Know() Facts {
	a, err := newArchive(io.Discard, io.Discard)
	if err != nil {
		return Facts{Wrong: "could not be checked: " + cut(safeMessage(err.Error()), 200)}
	}
	f := Facts{On: a.isSetUp() && !a.isOff(), Off: a.isSetUp() && a.isOff(), Wrong: a.ailing().plain}
	if !f.On {
		return f
	}
	rows, err := a.readIndex()
	if err != nil && f.Wrong == "" {
		f.Wrong = "its list could not be read: " + cut(safeMessage(err.Error()), 200)
	}
	for _, r := range rows {
		if r.current() {
			f.Kept++
		}
	}
	f.Away = a.copyIsSet() && a.stepField("remote", "state") == "ok"
	return f
}
