package errorx

type ErrNotFound interface {
	NotFound()
}

type ErrInvalidParameter interface {
	InvalidParameter()
}

type ErrConflict interface {
	Conflict()
}

type ErrUnauthorized interface {
	Unauthorized()
}

type ErrUnavailable interface {
	Unavailable()
}

type ErrForbidden interface {
	Forbidden()
}

type ErrSystem interface {
	System()
}

type ErrNotModified interface {
	NotModified()
}

type ErrNotImplemented interface {
	NotImplemented()
}

type ErrUnknown interface {
	Unknown()
}
