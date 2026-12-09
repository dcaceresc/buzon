package view

import (
	"os"
	"strconv"
	"strings"
	"sync/atomic"
)

const herdrKittyQueryID = 2147483647

var herdrKitty atomic.Bool

func inHerdrPane() bool {
	return strings.EqualFold(os.Getenv("TERM_PROGRAM"), "herdr") && !inTmux() && !zellijSupported()
}

// HerdrKittyQuery tests whether the pane accepts Kitty images. Herdr owns
// the pane terminal, so TERM and its color depth do not tell us this.
func HerdrKittyQuery() string {
	if !inHerdrPane() {
		return ""
	}
	// A single RGBA pixel in direct mode. Query does not store or display it.
	return "\x1b_Gi=" + strconv.Itoa(herdrKittyQueryID) + ",a=q,t=d,f=32,s=1,v=1;AAAAAA==\x1b\\"
}

func ConfirmHerdrKitty(id int, reply string) bool {
	return inHerdrPane() && id == herdrKittyQueryID && reply == "OK" && !herdrKitty.Swap(true)
}
