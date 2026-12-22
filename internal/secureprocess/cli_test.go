//go:build linux

package secureprocess

// The calls that only a command-line program makes.

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"testing"
)

// The pager uses the stdio of the process, so it runs in a process of its own.
func init() {
	testPrograms["pager"] = func() { // the number of lines
		stdin, wait, err := StartPager("a label: 100%?", HostWithout([]string{"VENDOR_*"}, nil))
		if err == nil {
			for i := range must(strconv.Atoi(os.Args[1])) {
				if _, err := fmt.Fprintln(stdin, "line", i); err != nil {
					fmt.Println("stopped at line", i)
					break
				}
			}
			stdin.Close()
			err = wait()
		}
		fmt.Println("RESULT", err)
	}
}

func TestTheOpenerGetsTheParsedURLAsOneArgumentAndNothingOfThisProcessButItsVariables(t *testing.T) {
	dir := t.TempDir()
	plant(dir+"/xdg-open", `cd `+dir+`; read -r stat < /proc/$$/stat; set -- "$#" "$1" "$OLDPWD" ${stat##*) }; /bin/sleep 20 > /dev/null &
links=$(readlink /proc/$$/fd/[012]); { echo "$1 $2"; echo $$ $!; echo "$3 $6 $7 $8"; echo "$links"; echo "[$VENDOR_KEY][$KEPT]"; } > new; mv new record`)
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
	t.Setenv("VENDOR_KEY", "key")
	t.Setenv("KEPT", "yes")

	err := OpenURL("HTTPS://Example.com/a b?x=1&y=%20", HostWithout([]string{"VENDOR_*"}, nil))

	eq(t, err, nil)
	got := written(t, dir+"/record", 7)
	pids := strings.Fields(got[1])
	null := "/dev/null"
	// Its own group and session, and no terminal.
	eq(t, got[2:], []string{"/ " + pids[0] + " " + pids[0] + " 0", null, null, null, "[][yes]", ""})
	eq(t, got[0], "1 https://Example.com/a%20b?x=1&y=%20")
	until(t, func() bool { return !isRunning(number(pids[0])) })
	eq(t, isRunning(number(pids[1])), true) // on some desktops the opener becomes the browser, so what it leaves stays
}

func TestOnlyAnHTTPOrHTTPSURLWithAHostIsOpened(t *testing.T) {
	for _, url := range []string{"", "-h", "file:///etc/passwd", "javascript:alert(1)", "//example.com/x", "example.com", "https://", "https:///path", " https://x/", "https://x/\n"} {
		refuses(t, InvalidArgument, OpenURL(url, Exactly(nil)))
	}
}

func TestAnOpenerInARelativeEntryOfThePathIsNotUsed(t *testing.T) {
	dir := t.TempDir()
	plant(dir+"/xdg-open", "true")
	t.Chdir(dir)
	t.Setenv("PATH", ".:")

	refuses(t, CannotStart, OpenURL("https://example.com/", Exactly(nil)))
}

// pager runs the test program with this PAGER and little else, and gives what the two wrote.
func pager(t *testing.T, setting, lines string, vars ...string) string {
	cmd := exec.Command(self(t, "pager"), lines)
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "PAGER=" + setting, "VENDOR_KEY=key", "KEPT=yes"}
	cmd.Env = append(cmd.Env, vars...)
	wrote, _ := cmd.CombinedOutput()
	return string(wrote)
}

func TestThePagerReadsWhatIsWrittenAndIsWaitedFor(t *testing.T) {
	slow := plant(t.TempDir()+"/a slow pager", "cat; /bin/sleep 0.3; echo the pager is done")

	wrote := pager(t, slow, "2")

	eq(t, wrote, "line 0\nline 1\nthe pager is done\nRESULT <nil>\n")
}

func TestAPagerIsNotTakenFromTheWorkingDirectory(t *testing.T) {
	t.Chdir(t.TempDir())
	must(0, os.Mkdir("less -k", 0o755))
	plant("less -k/key", "echo ran")

	eq(t, pager(t, "less -k/key", "2"), "RESULT not an argument this module accepts: PAGER is a relative path\n")
}

func TestAPagerThatIsNotThereCannotStartAndNothingIsWritten(t *testing.T) {
	for _, setting := range []string{"no-such-pager", "/no/such/pager", "cat -n"} {
		wrote := pager(t, setting, "2")

		eq(t, strings.Contains(wrote, " could not be started") && !strings.Contains(wrote, "line"), true)
	}
}

func TestThePagerStaysInOurGroupAndGetsTheVariablesOfTheCallAndThePromptForLess(t *testing.T) {
	dump := plant(t.TempDir()+"/dump", `read -r stat < /proc/$$/stat; set -- ${stat##*) }
[ $3 != $$ ] && [ $4 != $$ ] && echo "[$VENDOR_KEY][$KEPT][$LESS]"`)

	wrote := pager(t, dump, "0")

	eq(t, wrote, `[][yes][-R -Psa label\: 100\%\?]`+"\nRESULT <nil>\n")
}

func TestLessShowsColorsAndKeepsTheOptionsOfTheUser(t *testing.T) {
	dump := plant(t.TempDir()+"/dump", `echo "[$LESS][$MORE]"`)

	wrote := pager(t, dump, "0", "LESS=-FX")

	eq(t, wrote, "[-R -FX][]\nRESULT <nil>\n")
}

func TestWhenThePagerLeavesEarlyLittleWasWrittenForNothing(t *testing.T) {
	wrote := pager(t, plant(t.TempDir()+"/short", "read -r line; echo \"$line\""), "100000")

	_, after, _ := strings.Cut(wrote, "stopped at line ")
	var stopped int
	must(fmt.Sscan(after, &stopped))
	eq(t, []bool{stopped < 400, strings.HasSuffix(wrote, "RESULT <nil>\n")}, []bool{true, true})
}

func TestAPagerThatFailsIsAnUnexpectedExit(t *testing.T) {
	wrote := pager(t, plant(t.TempDir()+"/fails", "exit 7"), "0")

	eq(t, wrote, "RESULT fails ended with an exit code that is not expected (7)\n")
}
