package errorx

type wrapError struct {
	err error
	msg string
}

func (e *wrapError) Error() string {
	return e.msg
}

func (e *wrapError) Unwrap() error {
	return e.err
}

func Wrap(err error, msg string) error {
	return &wrapError{err: err, msg: msg}
}

func NotFoundWrap(err error, msg string) error {
	return NotFound(Wrap(err, msg))
}

func InvalidParameterWrap(err error, msg string) error {
	return InvalidParameter(Wrap(err, msg))
}

func ConflictWrap(err error, msg string) error {
	return Conflict(Wrap(err, msg))
}

func UnavailableWrap(err error, msg string) error {
	return Unavailable(Wrap(err, msg))
}

func ForbiddenWrap(err error, msg string) error {
	return Forbidden(Wrap(err, msg))
}

func NotModifiedWrap(err error, msg string) error {
	return NotModified(Wrap(err, msg))
}

func NotImplementedWrap(err error, msg string) error {
	return NotImplemented(Wrap(err, msg))
}

func UnknownWrap(err error, msg string) error {
	return Unknown(Wrap(err, msg))
}

func SystemWrap(err error, msg string) error {
	return System(Wrap(err, msg))
}
