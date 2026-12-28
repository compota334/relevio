package archive

import "errors"

type stampRow [10]string

var calendarPool []string
var errStub = errors.New("not ported yet")

func (a *archive) stampDir() string             { return a.home + "/stamps" }
func (a *archive) stamping() bool               { return a.config("stamping") == "on" }
func (a *archive) stampAfterRun()               {}
func (a *archive) showStamps() error            { a.say("stamps: off. Turn on with: stamp setup"); return nil }
func (a *archive) cmdStamp([]string) error      { return errStub }
func (a *archive) cmdProof([]string) error      { return errStub }
func (a *archive) cmdProofCheck([]string) error { return errStub }
