// irtt-private supplies the HMAC to the upstream v0.9.0 library in memory.
// Its OS argument list and environment contain no HMAC.
package main

import (
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/heistp/irtt"
)

func run(args []string) error {
	if len(args) < 4 || (args[1] != "client" && args[1] != "server") {
		return fmt.Errorf("usage: irtt-private client|server KEY_FILE [irtt options]")
	}
	for _, arg := range args[3:] {
		if strings.Contains(strings.ToLower(arg), "hmac") {
			return fmt.Errorf("supply HMAC through the key file")
		}
	}
	file, err := os.Open(args[2])
	if err != nil {
		return fmt.Errorf("cannot open key file")
	}
	defer file.Close()
	info, err := file.Stat()
	// The probe service reads the key through its dedicated Unix group. Other
	// users must have no access, while root:service-group 0440 is valid.
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0007 != 0 {
		return fmt.Errorf("key file must be a private regular file")
	}
	bytes, err := io.ReadAll(io.LimitReader(file, 256))
	key := strings.TrimSpace(string(bytes))
	if err != nil || len(key) != 66 || !strings.HasPrefix(key, "0x") {
		return fmt.Errorf("expected 32-byte hex key prefixed with 0x")
	}
	if _, err = hex.DecodeString(key[2:]); err != nil {
		return fmt.Errorf("invalid hex encoding in key file")
	}
	// A fresh slice, never an exec call or a mutation of OS argv.
	libArgs := []string{"irtt", args[1], "--hmac=" + key}
	irtt.RunCLI(append(libArgs, args[3:]...))
	return nil
}

func main() {
	if err := run(os.Args); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
}
