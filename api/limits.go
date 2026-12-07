package api

import (
	"errors"
	"fmt"
)

// LimitConfig holds the default and maximum number of results returned by a
// paginated endpoint.
type LimitConfig struct {
	// Default is used when the request does not specify a positive limit.
	Default uint64
	// Max is the upper bound on any requested limit.
	Max uint64
}

// Validate checks that both Default and Max are positive, since a resolved
// limit of zero is treated as unbounded by most database queries.
func (l LimitConfig) Validate() error {
	if l.Default == 0 {
		return errors.New("default limit must be greater than zero")
	}
	if l.Max == 0 {
		return errors.New("max limit must be greater than zero")
	}
	return nil
}

// Resolve returns the effective limit for a request. The default is used when
// no positive limit is given, and the result never exceeds Max.
func (l LimitConfig) Resolve(requested *uint64) uint64 {
	limit := l.Default
	if requested != nil && *requested > 0 {
		limit = *requested
	}
	return min(limit, l.Max)
}

// Limits contains the result limit configuration for each resource type.
type Limits struct {
	Blocks       LimitConfig
	Transactions LimitConfig
	Accounts     LimitConfig
	Assets       LimitConfig
	Balances     LimitConfig
	Applications LimitConfig
	Boxes        LimitConfig
}

// Validate checks that every resource has a valid LimitConfig.
func (l Limits) Validate() error {
	checks := []struct {
		name string
		cfg  LimitConfig
	}{
		{"blocks", l.Blocks},
		{"transactions", l.Transactions},
		{"accounts", l.Accounts},
		{"assets", l.Assets},
		{"balances", l.Balances},
		{"applications", l.Applications},
		{"boxes", l.Boxes},
	}
	for _, c := range checks {
		if err := c.cfg.Validate(); err != nil {
			return fmt.Errorf("%s: %w", c.name, err)
		}
	}
	return nil
}
