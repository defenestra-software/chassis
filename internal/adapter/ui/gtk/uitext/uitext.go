package uitext

import (
	"errors"
	"fmt"

	kit "gitlab.com/defenestra-software/go-adw-kit"

	"defenestra.io/chassis/internal/core/domain"
)

func Err(err error) string {
	var ue *domain.UserError
	if errors.As(err, &ue) {
		return Msg(ue.Format, ue.Args)
	}
	return err.Error()
}

func Msg(format string, args []string) string {
	if format == "" {
		return ""
	}
	anyArgs := make([]any, len(args))
	for i, a := range args {
		anyArgs[i] = a
	}
	return fmt.Sprintf(kit.T(format), anyArgs...)
}
