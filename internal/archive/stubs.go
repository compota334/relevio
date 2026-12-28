package archive

import "errors"

type copyState struct{ t *transport }
type stampRow [10]string

var calendarPool []string
var errStub = errors.New("not ported yet")

func (a *archive) copyIsSet() bool              { return a.config("remote_kind") != "" }
func (a *archive) stamping() bool               { return a.config("stamping") == "on" }
func (a *archive) stampAfterRun()               {}
func (a *archive) pushAfterRun()                {}
func (a *archive) showCopy() error              { return errStub }
func (a *archive) showStamps() error            { a.say("stamps: off. Turn on with: stamp setup"); return nil }
func (a *archive) cmdRemote([]string) error     { return errStub }
func (a *archive) cmdPush([]string) error       { return errStub }
func (a *archive) cmdVerify([]string) error     { return errStub }
func (a *archive) cmdPull([]string) error       { return errStub }
func (a *archive) cmdStamp([]string) error      { return errStub }
func (a *archive) cmdProof([]string) error      { return errStub }
func (a *archive) cmdProofCheck([]string) error { return errStub }
