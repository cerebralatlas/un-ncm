// un-ncm is a command-line tool to decrypt NetEase Cloud Music (NCM) encrypted files.
//
// Usage:
//
//	un-ncm [file.ncm ...]
//
// For more information, run:
//
//	un-ncm --help
package main

import "un-ncm/cmd"

func main() {
	cmd.Execute()
}
