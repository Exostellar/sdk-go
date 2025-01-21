package auth

type Auth struct {
	KeyAuth
	BasicAuth
}

type KeyAuth struct {
	Key string `yaml:"licenseKey,omitempty" json:"license_key,omitempty"`
}

type BasicAuth struct {
	Username string `yaml:"username,omitempty" json:"username,omitempty"`
	Password string `yaml:"password,omitempty" json:"password,omitempty"`
}

func FromKey(licenseKey string) Auth {
	return Auth{
		KeyAuth{
			Key: licenseKey,
		},
		BasicAuth{},
	}
}

func FromUsername(username, password string) Auth {
	return Auth{
		KeyAuth{},
		BasicAuth{
			Username: username,
			Password: password,
		},
	}
}
