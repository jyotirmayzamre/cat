package main

import (
	"fmt"
	"os"

	"golang.org/x/sys/unix"
)

const BUFSIZE = 4096

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Error: No file passed")
		os.Exit(1)
	}

	filename := os.Args[1]
	buf := make([]byte, BUFSIZE)
	// perm only matters for O_CREATE. otherwise ignored
	fd, err := unix.Open(filename, unix.O_RDONLY, 0)

	defer func() {
		err = unix.Close(fd)
		if err != nil {
			fmt.Println(err)
		}
	}()

	if err != nil {
		switch err {
		case unix.ENOENT:
			fmt.Println("Error: File doesn't exist")
		case unix.EACCES:
			fmt.Println("Error: Permission denied")
		default:
			fmt.Println("Error: Couldn not open file")
		}
		os.Exit(1)
	}

	// main loop
	for {
		n, err := unix.Read(fd, buf)

		if err != nil {
			if err == unix.EINTR {
				continue
			} else {
				fmt.Println(err)
			}
		}

		if n == 0 {
			break
		}

		unix.Write(unix.Stdout, buf)
	}

	unix.Write(unix.Stdout, []byte("\n"))
}
