package environment

type Configs struct {
	App AppConf
	Api ApiConf
}

type AppConf struct {
	Host     string
	Port     int
	LogLevel int
}

type ApiConf struct {
	Prefix  string
	Version string
}
