1. **Identify Vulnerability:** The `SysctlTuner.Apply` method uses `os.WriteFile` directly on `/etc/sysctl.d/99-vmware-performance.conf`, which is susceptible to TOCTOU symlink attacks if a malicious user pre-creates a symlink at this path.
2. **Implement Fix:** Update `internal/tuner/sysctl.go` to remove the file first (`os.Remove`), then use `os.OpenFile` with `os.O_WRONLY|os.O_CREATE|os.O_EXCL` flags to securely write the configuration. Add an error check for the `Close()` method to ensure data integrity.
3. **Verify:** Run `go vet` and `go test` on the modified package to ensure there are no syntax or logic errors, and the build succeeds.
4. **Pre-commit checks:** Get pre-commit instructions and execute them.
5. **Submit:** Submit the changes using the provided git branch and commit message format.
