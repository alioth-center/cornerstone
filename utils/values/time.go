package values

import "time"

func Seconds(seconds int) time.Duration {
	return time.Duration(seconds) * time.Second
}

func Minutes(seconds int) time.Duration {
	return time.Duration(seconds) * time.Minute
}

func Hours(seconds int) time.Duration {
	return time.Duration(seconds) * time.Hour
}
