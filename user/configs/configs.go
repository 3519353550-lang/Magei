package configs

type NaCos struct {
	Host      string
	Port      int
	Namespace string
	Group     string
	DataId    string
	Username  string
	Password  string
}
type Configs struct {
	Mysql struct {
		Host     string
		Port     int
		User     string
		Password string
		Database string
	}
	Redis struct {
		Host     string
		Port     int
		Password string
		Database int
	}
	SendSms struct {
		Account  string
		Password string
	}
	QiNiuYun struct {
		AccessKey string
		SecretKey string
		Bucket    string
		Url       string
	}
}
