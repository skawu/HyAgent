package main

import (
	"fmt"
	"os"
	"strings"
	"time"
)

// diagnosticsEnvVar names a file. When it is set, the bridge appends one bounded stage line per step of the
// native interactions so a real host run can be diagnosed from evidence instead of inferred from UI state.
//
// It is off by default, it never records the session bearer, credentials or fact payloads, and it records only
// the stage name, a bounded detail and the outcome of the step. This is a controlled diagnostic capability, not
// throwaway debug code: it is the only way to tell "the renderer never called us" apart from "we called the
// dialog and it returned nothing" on a real desktop.
const diagnosticsEnvVar = "HYAGENT_WORKBENCH_DIAGNOSTICS"

// stageDetailLimit bounds every recorded detail so a diagnostic line can never grow into a data dump.
const stageDetailLimit = 240

// stage records one step. The path is read per call so the capability can be enabled without a restart of the
// diagnosing process, and a failure to record is deliberately silent: diagnostics must never change behaviour.
func stage(name string, detail string) {
	path := strings.TrimSpace(os.Getenv(diagnosticsEnvVar))
	if path == "" {
		return
	}
	if len(detail) > stageDetailLimit {
		detail = detail[:stageDetailLimit] + "…"
	}
	line := fmt.Sprintf("%s\t%s\t%s\n", time.Now().UTC().Format("2006-01-02T15:04:05.000Z"), name, detail)
	if file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600); err != nil {
		return
	} else {
		_, _ = file.WriteString(line)
		_ = file.Close()
	}
}
