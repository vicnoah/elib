package xflake

// Flaker ...
type Flaker interface {
	NextID() (uint64, error)
}

// Geter ...
type Geter interface {
	Get() (uint64, error)
}

// Option is auth option.
type Option func(*options)

// Parser is a auth parser
type options struct {
	flake Flaker
}

// Get 获得下一个id
func (o *options) Get() (uint64, error) {
	return o.flake.NextID()
}

// WithFlake ...
func WithFlake(flake Flaker) Option {
	return func(o *options) {
		o.flake = flake
	}
}

// New ...
func New(opts ...Option) Geter {
	o := &options{
		flake: NewSonyflake(),
	}
	for _, opt := range opts {
		opt(o)
	}

	return o
}
