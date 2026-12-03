package process

import (
	"os/exec"
	"runtime"
	"strings"
)

// inheritedEnv follows os/exec working-directory rules while retaining hidden
// Windows drive entries and the platform's environment key semantics.
func inheritedEnv(dir string) map[string]string {
	env := make(map[string]string)
	for _, entry := range (&exec.Cmd{Dir: dir}).Environ() {
		key, value, ok := splitEnvEntry(entry)
		if ok {
			env[normalizeEnvKey(key)] = value
		}
	}
	return env
}

// normalizeEnvKey matches case-insensitive Windows environment variable names.
func normalizeEnvKey(key string) string {
	return envKeyForOS(key, runtime.GOOS)
}

// envKeyForOS keeps platform key rules testable without altering process globals.
func envKeyForOS(key, goos string) string {
	if goos == "windows" {
		return strings.ToUpper(key)
	}
	return key
}

// splitEnvEntry preserves Windows drive-current-directory entries such as =C:=C:\work.
func splitEnvEntry(entry string) (string, string, bool) {
	start := 0
	if strings.HasPrefix(entry, "=") {
		start = 1
	}
	index := strings.IndexByte(entry[start:], '=')
	if index < 0 {
		return "", "", false
	}
	index += start
	return entry[:index], entry[index+1:], true
}
