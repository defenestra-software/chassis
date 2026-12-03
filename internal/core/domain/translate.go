package domain

var (
	translate       = func(msgid string) string { return msgid }
	translatePlural = func(singular, plural string, n int) string {
		if n == 1 {
			return singular
		}
		return plural
	}
)

// SetTranslator is for the app only: the daemon has no locale and stays English.
func SetTranslator(t func(msgid string) string, tn func(singular, plural string, n int) string) {
	translate = t
	translatePlural = tn
}

func T(msgid string) string { return translate(msgid) }

func TN(singular, plural string, n int) string { return translatePlural(singular, plural, n) }
