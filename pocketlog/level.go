package pocketlog

// level represents an availble logging level
type Level byte

const (
	//lowest level of log for debugging purposes
	LevelDebug Level = iota
	//used for valuable info
	LevelInfo
	//for tracing errors
	LevelError
)
