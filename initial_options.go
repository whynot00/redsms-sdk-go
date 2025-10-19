package redsms

type InitialOption func(*smsConfig)

func WithTimeStamp(ts string) InitialOption {
	return func(sc *smsConfig) { sc.TS = ts }
}

func WithDebugMode() InitialOption {
	return func(sc *smsConfig) { sc.Debug = true }
}
