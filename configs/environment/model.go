package environment

type Configs struct {
	App   AppConf
	Api   ApiConf
	Utils UtilsConf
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

type UtilsConf struct {
	SkipUrls string
}
