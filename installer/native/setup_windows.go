//go:build windows && !uninstaller

package main

import (
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
)

//go:embed payload.zip
var zipData []byte

func install(p paths, payload map[string][]byte) (err error) {
	var txs []*transaction
	defer func() {
		if err != nil {
			for i := len(txs) - 1; i >= 0; i-- {
				if e := txs[i].rollback(); e != nil {
					err = fmt.Errorf("%w; recovery files retained in %s: %v", err, txs[i].stage, e)
				}
			}
		}
	}()
	tx, e := startTransaction(p.root)
	if e != nil {
		return e
	}
	txs = append(txs, tx)
	if err = stagePayload(tx, p.root, payload); err != nil {
		return err
	}
	// Generate a shell link using the installed executable, then copy the
	// link transactionally into each destination (including redirected folders).
	for _, link := range []string{p.start, p.desk} {
		dir := filepath.Dir(link)
		if err = plainDir(dir); err != nil {
			return err
		}
		stage, e := os.MkdirTemp(dir, ".runnerforge-setup-")
		if e != nil {
			return e
		}
		lt := &transaction{stage: stage}
		txs = append(txs, lt)
		generated := filepath.Join(stage, "generated.lnk")
		if err = makeShortcut(generated, filepath.Join(p.root, "RunnerForge.exe")); err != nil {
			return err
		}
		data, e := os.ReadFile(generated)
		if e != nil {
			return e
		}
		if err = lt.put(link, data); err != nil {
			return err
		}
	}
	if err = register(p); err != nil {
		return err
	}
	// All required operations committed. A leftover empty staging directory
	// does not invalidate the installed application or lead to a rollback.
	for _, t := range txs {
		if e := t.finish(); e != nil {
			notify(setupTitle, "Installed successfully, but a setup backup directory could not be cleaned:\n"+t.stage, mbOK|mbIconInfo)
		}
	}
	return nil
}
func main() {
	p, e := installationPaths()
	if e != nil {
		fail(e)
	}
	loc, e := registrationLocation()
	if e != nil {
		fail(e)
	}
	if loc != "" && !samePath(loc, p.root) {
		fail(fmt.Errorf("RunnerForge is installed in another folder:\n%s\nPlease uninstall that installation first.", loc))
	}
	payload, e := decodePayload(zipData, setupHashes)
	if e != nil {
		fail(e)
	}
	msg := "Install RunnerForge " + version + " for this Windows user?\n\nFolder: " + p.root + "\n\nThe setup creates Start menu and desktop shortcuts and registers RunnerForge in Installed apps. Existing character saves are preserved.\n\nClose any running instance of RunnerForge before continuing."
	if notify(setupTitle, msg, mbYesNo|mbIconQuestion|mbDefaultNo) != idYes {
		return
	}
	if e = install(p, payload); e != nil {
		fail(e)
	}
	notify(setupTitle, "RunnerForge "+version+" has been installed.\n\nStart it from the desktop or the Start menu.", mbOK|mbIconInfo)
}
