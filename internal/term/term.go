// Credit to https://github.com/rwxrob/term which much of this is taken from

package term

import (
	"bufio"
	"fmt"
	"github.com/danielmichaels/zet-cmd/internal/esc"
	"log"
	"os"
	"os/exec"
)

var (
	Reset  string
	Red    string
	Green  string
	Yellow string
	Blue   string
	U      string
)

var interactive = DetectInteractive()

func init() {
	if interactive {
		Reset = esc.Reset
		Red = esc.Red
		Green = esc.Green
		Yellow = esc.Yellow
		Blue = esc.Blue
		U = esc.Under
	}
}

// Prompt prints the given message if the terminal is interactive and
// reads the string by calling Read. The argument signature is identical
// as that passed to fmt.Printf().
func Prompt(form string, args ...any) string {
	if interactive {
		fmt.Printf(form, args...)
	}
	return Read()
}

// DetectInteractive returns true if the output is to an interactive
// terminal (not piped in any way).
func DetectInteractive() bool {
	return isTerminal(os.Stdout)
}

func CanPrompt() bool {
	return isTerminal(os.Stdin) && isTerminal(os.Stdout)
}

func isTerminal(f *os.File) bool {
	fi, err := f.Stat()
	return err == nil && fi.Mode()&os.ModeCharDevice != 0
}

// Read reads a single line of input and chomps the \r?\n.
func Read() string {
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	return scanner.Text()
}

// Exec checks for existence of first argument as an executable on the
// system and then runs it without exiting in a way that is supported
// across all architectures that Go supports. The stdin, stdout, and stderr are
// connected directly to that of the calling program. Sometimes this is
// insufficient and the UNIX-specific SysExec is preferred. For example,
// when handing over control to a terminal editor such as Vim.
func Exec(args ...string) error {
	if len(args) == 0 {
		return fmt.Errorf("missing name of executable")
	}
	path, err := exec.LookPath(args[0])
	if err != nil {
		return err
	}
	cmd := exec.Command(path, args[1:]...)
	cmd.Stdout = os.Stdout
	cmd.Stdin = os.Stdin
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// Out returns the standard output of the executed command as
// a string. Errors are logged but not returned.
func Out(args ...string) string {
	if len(args) == 0 {
		log.Println("missing name of executable")
		return ""
	}
	path, err := exec.LookPath(args[0])
	if err != nil {
		log.Println(err)
		return ""
	}
	out, err := exec.Command(path, args[1:]...).Output()
	if err != nil {
		log.Println(err)
	}
	return string(out)
}
