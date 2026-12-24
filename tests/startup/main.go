// Command startup measures how long fish takes until its first prompt can be used, on a terminal that
// answers like Alacritty.
//
//	startup ROOT [TIMES]
//
// ROOT is an unpacked system, or a part of one, with a home folder /home/deniz that belongs to the
// person 1000. It is entered with chroot, so this needs root.
package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"syscall"
	"time"
	"unsafe"
)

// answers are what Alacritty says to the questions fish asks when it starts.
var answers = [][2]string{
	{"\x1b]11;?", "\x1b]11;rgb:1e1e/2020/2424\x1b\\"},
	{"\x1b[>0q", "\x1bP>|alacritty 0.17.0\x1b\\"},
	{"\x1b[?u", "\x1b[?0u"},
	{"\x1b[6n", "\x1b[1;1R"},
	{"\x1b[0c", "\x1b[?6c"},
	{"\x1b[c", "\x1b[?6c"},
}

func main() {
	times := 30
	if len(os.Args) == 3 {
		times, _ = strconv.Atoi(os.Args[2])
	}
	if len(os.Args) < 2 || len(os.Args) > 3 || times < 1 {
		fmt.Fprintln(os.Stderr, "usage: startup ROOT [TIMES]")
		os.Exit(64)
	}
	took := make([]time.Duration, 0, times)
	for i := range times + 1 {
		t, err := start(os.Args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, "startup:", err)
			os.Exit(1)
		}
		if i > 0 { // the first one reads everything from the disk
			took = append(took, t.Round(100*time.Microsecond))
		}
	}
	slices.Sort(took)
	fmt.Printf("%d starts: best %v, median %v, 9 of 10 within %v\n", times, took[0], took[times/2], took[times*9/10])
}

func start(root string) (time.Duration, error) {
	terminal, shell, err := pty()
	if err != nil {
		return 0, err
	}
	defer terminal.Close()
	c := exec.Command("/usr/bin/fish")
	c.Dir, c.Stdin, c.Stdout, c.Stderr = "/home/deniz", shell, shell, shell
	c.Env = []string{"HOME=/home/deniz", "USER=deniz", "PATH=/usr/bin", "TERM=alacritty", "COLORTERM=truecolor", "LANG=tr_TR.UTF-8",
		"XDG_DATA_DIRS=/home/deniz/.local/share/flatpak/exports/share:/var/lib/flatpak/exports/share:/usr/local/share:/usr/share"}
	c.SysProcAttr = &syscall.SysProcAttr{Chroot: root, Credential: &syscall.Credential{Uid: 1000, Gid: 1000}, Setsid: true, Setctty: true}
	begin := time.Now()
	err = c.Start()
	shell.Close()
	if err != nil {
		return 0, err
	}
	defer func() { c.Process.Kill(); c.Wait() }()
	late := time.AfterFunc(10*time.Second, func() { c.Process.Kill() })
	defer late.Stop()

	var seen []byte
	b := make([]byte, 1<<16)
	for {
		n, err := terminal.Read(b)
		if err != nil {
			return 0, errors.New("fish ended without a prompt: " + strconv.Quote(string(seen)))
		}
		for _, a := range answers {
			for range bytes.Count(b[:n], []byte(a[0])) {
				terminal.WriteString(a[1])
			}
		}
		if seen = append(seen, b[:n]...); bytes.Contains(seen, []byte("○")) {
			return time.Since(begin), nil
		}
	}
}

// pty opens both ends of a pseudo terminal of 28 lines.
func pty() (terminal, shell *os.File, err error) {
	if terminal, err = os.OpenFile("/dev/ptmx", os.O_RDWR|syscall.O_NOCTTY, 0); err != nil {
		return nil, nil, err
	}
	var number, unlock uint32
	size := [4]uint16{28, 100}
	for request, value := range map[uintptr]unsafe.Pointer{syscall.TIOCGPTN: unsafe.Pointer(&number), syscall.TIOCSPTLCK: unsafe.Pointer(&unlock), syscall.TIOCSWINSZ: unsafe.Pointer(&size)} {
		if _, _, e := syscall.Syscall(syscall.SYS_IOCTL, terminal.Fd(), request, uintptr(value)); e != 0 {
			terminal.Close()
			return nil, nil, e
		}
	}
	if shell, err = os.OpenFile(fmt.Sprintf("/dev/pts/%d", number), os.O_RDWR|syscall.O_NOCTTY, 0); err != nil {
		terminal.Close()
	}
	return terminal, shell, err
}
