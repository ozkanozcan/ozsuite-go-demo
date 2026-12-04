package seeders

import (
	"context"

	"github.com/ozkanozcan/ozsuite-laravel-go-demo/handlers/access/policy"
)

// access seeds the roles, permissions and abilities of the Access page for the
// users the users seeder created.
func access(ctx context.Context) error { return policy.Seed(ctx) }
