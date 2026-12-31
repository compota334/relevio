package archive

import (
	"io"

	"github.com/compota334/relevio/internal/base"
)

// Facts is how the archive is, for whoever tells the user in plain words.
type Facts struct {
	On    bool
	Off   bool // it was set up, and somebody turned it off
	Kept  int  // conversations
	Away  bool // there is a copy off this computer
	Wrong string
}

// Know reads them without changing anything. What is wrong is said, never guessed.
func Know() Facts {
	a, err := newArchive(io.Discard, io.Discard)
	if err == nil {
		err = a.checkHome()
	}
	if err != nil {
		return Facts{Wrong: cut(safeMessage(err.Error()), 200)}
	}
	if !a.isSetUp() {
		return Facts{}
	}
	f := Facts{On: !a.isOff(), Off: a.isOff()}
	rows, err := a.readIndex()
	if err != nil {
		f.Wrong = cut(safeMessage(base.Failf("its list could not be read: %v", err).Error()), 200)
	}
	for _, r := range rows {
		if r[colState] != "superseded" {
			f.Kept++
		}
	}
	f.Away = a.copyIsSet()
	return f
}
