//go:build !solution

package fileleak

<<<<<<< HEAD
import (
	"os"
	"path/filepath"
	"strconv"
)

=======
>>>>>>> 929cfc5e1664bafdf20a58da7f3a9f4a3a7079e3
type testingT interface {
	Errorf(msg string, args ...interface{})
	Cleanup(func())
}

func VerifyNone(t testingT) {
<<<<<<< HEAD
	base, err := scanFDs()
	if err != nil {
		t.Errorf("fileleak: failed to scan fds at start: %v", err)
		return
	}

	t.Cleanup(func() {
		now, err := scanFDs()
		if err != nil {
			t.Errorf("fileleak: failed to scan fds at finish: %v", err)
			return
		}

		for fd, target := range now {
			if baseTarget, ok := base[fd]; !ok || baseTarget != target {
				t.Errorf("fileleak: leaked fd %d -> %s", fd, target)
			}
		}
	})
}

func scanFDs() (map[int]string, error) {
	const dir = "/proc/self/fd"

	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	out := make(map[int]string, len(entries))
	for _, e := range entries {
		fd, err := strconv.Atoi(e.Name())
		if err != nil {
			continue
		}

		link := filepath.Join(dir, e.Name())

		target, err := os.Readlink(link)
		if err != nil {
			target = "unknown"
		}

		out[fd] = target
	}

	return out, nil
=======
	panic("implement me")
>>>>>>> 929cfc5e1664bafdf20a58da7f3a9f4a3a7079e3
}
