package i18n

const (
	DefaultLanguage = "ja"
	English         = "en"
)

type Language struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

var languages = []Language{
	{ID: DefaultLanguage, Name: "Japanese"},
	{ID: English, Name: "English"},
}

func Languages() []Language {
	return append([]Language(nil), languages...)
}

func ValidLanguage(id string) string {
	if id == English {
		return English
	}
	return DefaultLanguage
}

func IsEnglish(id string) bool {
	return ValidLanguage(id) == English
}
