package archive

import (
	"os"
	"os/exec"
	"path"
	"runtime"

	"github.com/compota334/relevio/internal/base"
)

// syncJob is what an archiving run is about.
type syncJob struct {
	scope      string // session, repo, folder, all or start
	session    string
	transcript string
	target     string // a repository, or a project folder's name
	stable     bool
}

// cmdSync is what the hooks run in the background, where --background is how it
// knows that it is.
func (a *archive) cmdSync(args []string) error {
	var job syncJob
	for i := 0; i < len(args); i++ {
		value := func() string {
			if i++; i < len(args) {
				return args[i]
			}
			return ""
		}
		switch args[i] {
		case "--session":
			job.scope, job.session = "session", value()
		case "--transcript":
			job.transcript = base.Slash(value())
		case "--wait-stable":
			job.stable = true
		case "--repo":
			job.scope, job.target = "repo", value()
		case "--folder":
			job.scope, job.target = "folder", value()
		case "--all":
			job.scope = "all"
		case "--from-start":
			job.scope = "start"
		case "--project":
			job.target = value()
		case "--background":
			lowPriority()
		default:
			return base.Failf("unknown sync argument '%s'", base.Safe(args[i]))
		}
	}
	return a.sync(job)
}

// background starts this same program again, with nothing tied to who started it.
func background(args []string) error {
	return launch(append([]string{"sync", "--background"}, args...))
}

func launch(args []string) error {
	program, err := os.Executable()
	if err != nil {
		return err
	}
	cmd := exec.Command(program, append([]string{"archive"}, args...)...)
	detach(cmd)
	if err := cmd.Start(); err != nil {
		return base.Failf("the archiving run could not be started: %v", err)
	}
	return cmd.Process.Release()
}

func (a *archive) sync(job syncJob) error {
	folder := path.Base(path.Dir(job.transcript))
	inProjects := job.transcript != "" && samePath(path.Dir(path.Dir(job.transcript)), a.projects)
	if job.scope == "start" {
		// A session start takes its repository or, outside git, the project folder
		// its transcript sits in.
		if _, err := base.Git(job.target, "rev-parse", "--show-toplevel"); err == nil {
			job.scope = "repo"
		} else if inProjects {
			job.scope, job.target = "folder", folder
		} else {
			return nil
		}
	}
	var work func() error
	switch job.scope {
	case "":
		return base.Failf("sync needs --session, --repo, --folder, --all or --from-start.")
	case "session":
		if !sessionID().MatchString(job.session) {
			return base.Failf("'%s' is not a session id.", base.Safe(job.session))
		}
		// Anywhere else is an early sign that Claude Code changed its layout.
		if !inProjects || path.Base(job.transcript) != job.session+".jsonl" {
			if err := a.checkWritable(); err != nil {
				return err
			}
			if !a.isSetUp() {
				return nil
			}
			a.run = runState{scope: "session", failed: 1}
			err := a.writeStatus("fail", "transcript not where relevio expects it: "+base.Safe(job.transcript))
			a.run.scope = ""
			return err
		}
		// Before the lock is taken: the next session may be starting now, and its
		// sweep does not wait for this one.
		settled := !job.stable || !a.knobs.stableWait || a.isOff() || !a.isSetUp() || a.settle(folder, job.session)
		work = func() error {
			if !settled {
				a.run.deferred++
				a.log("%s: still changing after 30 s, deferred", job.session)
				return nil
			}
			s := session{id: job.session}
			if now, err := a.snapshot(folder, job.session); err == nil {
				s.bytes, s.mtime = now.bytes, now.mtime
			}
			a.records.Lock()
			defer a.records.Unlock()
			return a.archiveSession(folder, s)
		}
	case "repo":
		work = func() error {
			names, err := a.repoFolders(job.target)
			if err != nil {
				return err
			}
			return a.archiveFolders(names)
		}
	case "folder":
		if !isFolder(job.target) {
			return base.Failf("'%s' is not a project folder name.", base.Safe(job.target))
		}
		work = func() error { return a.archiveFolders([]string{job.target}) }
	case "all":
		work = func() error { return a.archiveFolders(a.folders()) }
	}
	if ok, err := a.beginRun(job.scope, job.scope == "session" || job.scope == "all"); !ok || err != nil {
		return err
	}
	if err := work(); err != nil {
		return err
	}
	if err := a.endRun(); err != nil {
		return err
	}
	a.stampAfterRun()
	a.pushAfterRun()
	return nil
}

// needRoom counts the conversations on this machine, and refuses to archive them
// all when the disk could not hold them.
func (a *archive) needRoom() (total int, bytes int64, err error) {
	for _, name := range a.folders() {
		for _, s := range a.transcripts(name) {
			total++
			bytes += s.bytes
		}
	}
	// A bundle is about a quarter of its transcript (gzip, measured 4x), plus 30%.
	need := (bytes*13/40 + 1023) / 1024
	free := a.knobs.freeKB
	if free < 0 {
		n, err := base.FreeBytes(a.home)
		if err != nil {
			return 0, 0, base.Failf("the free space on the disk holding %s cannot be read: %v", a.home, err)
		}
		free = n / 1024
	}
	if free < need {
		return 0, 0, base.Failf("not enough free space for the archive: about %d KB needed, %d KB free on the disk holding %s.", need, free, a.home)
	}
	return total, bytes, nil
}

// cmdBackfill archives everything on the machine, in the foreground.
func (a *archive) cmdBackfill([]string) error {
	if err := a.checkWritable(); err != nil {
		return err
	}
	if a.isOff() {
		return base.Failf("archiving is off: run 'on' first.")
	}
	if !a.isSetUp() {
		return base.Failf("the archive is not set up: run setup in your own terminal first.")
	}
	if err := a.needWhole(); err != nil {
		return err
	}
	total, bytes, err := a.needRoom()
	if err != nil {
		return err
	}
	a.say("Archiving %d conversation(s), %s of transcripts, into %s.", total, humanBytes(bytes), a.home)
	ok, err := a.beginRun("all", true)
	if err != nil {
		return err
	}
	if !ok {
		return base.Failf("another archiving run held the lock for %.0fs; try again in a minute.", a.knobs.lockWait.Seconds())
	}
	a.run.total = total
	// The user is waiting for this one, so it takes the machine, less one processor
	// for whatever else they are doing. The background runs go one by one.
	a.workers = runtime.NumCPU() - 1
	if err := a.archiveFolders(a.folders()); err != nil {
		return err
	}
	done := a.run
	if err := a.endRun(); err != nil {
		return err
	}
	a.say("Done: %s.", done.counts())
	a.stampAfterRun()
	if a.copyIsSet() {
		a.say("Sending to the off-machine copy...")
		a.pushAfterRun()
		a.say("  copy: %s %s", a.stepField("remote", "state"), safeMessage(a.stepField("remote", "message")))
	}
	if done.deferred > 0 {
		a.say("Deferred sessions were still being written; the next session start archives them.")
	}
	if done.failed > 0 {
		a.say("Some sessions failed: details in %s/log.", a.home)
		return exit(1)
	}
	return nil
}
