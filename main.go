package main

import (
	"learngo-pockets/logger/pocketlog"
	"os"
)

var log pocketlog.Logger

func main() {

	log = *pocketlog.New(pocketlog.LevelDebug, pocketlog.WithOutput(os.Stdout))
	me := "me"
	log.Debugf("The suspese is killing: %s", me)
	log.Infof("This is an info")
	log.Errorf("This is an error")
}
