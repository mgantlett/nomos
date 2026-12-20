package hookcmd

import "testing"

func TestExtractGitDashCTarget_WindowsDrivePaths(t *testing.T) {
	if got := extractGitDashCTarget(`git -C C:\Users\runneradmin\AppData\Local\Temp\repo push vault main`); got != "C:/Users/runneradmin/AppData/Local/Temp/repo" {
		t.Fatalf("unquoted Windows path mismatch: %q", got)
	}
	if got := extractGitDashCTarget(`"C:\Program Files\Git\cmd\git.exe" -C "C:\Program Files\My Repo" push vault main`); got != "C:/Program Files/My Repo" {
		t.Fatalf("quoted Windows path with git.exe mismatch: %q", got)
	}
	if got := extractGitDashCTarget(`git -C /tmp/posix-repo push vault main`); got != "/tmp/posix-repo" {
		t.Fatalf("POSIX path mismatch: %q", got)
	}
}
