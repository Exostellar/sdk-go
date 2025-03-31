package core_request

type InstallationFileFilter struct {
	Url              string
	Version          string
	RequiredVersion  string
	Md5hash          string
	ReleaseDate      string
	Environment      string
	EulaLink         string
	ReleaseNotesLink string
	Channel          string
	Size             string
}
